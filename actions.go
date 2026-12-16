package mobilepass

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
)

type MobilePassAdded struct{ Pass MobilePass }
type MobilePassRemoved struct{ Pass MobilePass }
type PassPersonalized struct {
	Pass          MobilePass
	SubmittedInfo Payload
}
type AppleMobilePassLogsReceived struct{ Logs []string }

func RegisterDevice(ctx context.Context, pass *MobilePass, deviceID, pushToken string) (bool, error) {
	models := From(ctx).Config.Models
	created := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		device, err := models.Devices.First(ctx, db.Values{"id": deviceID})
		if isMissing(err) {
			device = Device{ID: deviceID, PushToken: pushToken}
			err = models.Devices.Create(ctx, &device)
		} else if err == nil {
			device.PushToken = pushToken
			err = models.Devices.Save(ctx, &device)
		}
		if err != nil {
			return err
		}
		_, err = models.Registrations.First(ctx, db.Values{"device_id": deviceID, "mobile_pass_id": pass.ID})
		if err == nil {
			return nil
		}
		if !isMissing(err) {
			return err
		}
		typeID, _ := pass.Content.V["passTypeIdentifier"].(string)
		row := Registration{ID: uuid.NewString(), DeviceID: deviceID, MobilePassID: pass.ID, PassTypeID: typeID}
		if err = models.Registrations.Create(ctx, &row); err != nil {
			return err
		}
		created = true
		return event.Dispatch(ctx, MobilePassAdded{*pass})
	})
	return created, err
}

func UnregisterDevice(ctx context.Context, pass *MobilePass, deviceID string) error {
	store := From(ctx).Config.Models.Registrations
	where := db.Values{"device_id": deviceID, "mobile_pass_id": pass.ID}
	_, err := store.First(ctx, where)
	if isMissing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = store.Delete(ctx, where); err != nil {
		return err
	}
	return event.Dispatch(ctx, MobilePassRemoved{*pass})
}

func NotifyApple(ctx context.Context, pass *MobilePass) error {
	models := From(ctx).Config.Models
	registrations, err := models.Registrations.All(ctx, db.Values{"mobile_pass_id": pass.ID})
	if err != nil || len(registrations) == 0 {
		return err
	}
	client, err := applePushClient(ctx)
	if err != nil {
		return err
	}
	for _, registration := range registrations {
		device, err := models.Devices.First(ctx, db.Values{"id": registration.DeviceID})
		if err != nil {
			return err
		}
		endpoint := strings.TrimRight(From(ctx).Config.Apple.PushBaseURL, "/") + "/" + url.PathEscape(device.PushToken)
		response, err := client.Header("apns-topic", registration.PassTypeID).JSON(Payload{}).Post(ctx, endpoint)
		if err != nil {
			return err
		}
		if response.Status == 410 {
			if err = models.Registrations.Delete(ctx, db.Values{"id": registration.ID}); err != nil {
				return err
			}
			continue
		}
		if !response.Successful() {
			return &WalletError{Apple, response.Status, endpoint, string(response.Body)}
		}
	}
	return nil
}
func NotifyGoogle(ctx context.Context, pass *MobilePass) error {
	_, err := GoogleRequest(ctx, "PATCH", googleResource(pass.Type)+"Object", pass.PassSerial, objectPayload(pass))
	return err
}

func Personalize(ctx context.Context, pass *MobilePass, token string, info Payload) ([]byte, error) {
	store := From(ctx).Config.Models.Personalizations
	row, err := store.First(ctx, db.Values{"mobile_pass_id": pass.ID})
	if err != nil {
		return nil, err
	}
	signature, err := signApple(ctx, []byte(token))
	if err != nil {
		return nil, err
	}
	row.PersonalizationToken = &token
	row.SubmittedInfo = db.JSON[Payload]{V: info}
	now := date.Now(ctx)
	row.PersonalizedAt = &now
	if err = store.Save(ctx, &row); err != nil {
		return nil, err
	}
	if err = pass.Save(ctx); err != nil {
		slog.ErrorContext(ctx, "mobilepass: personalization update notification failed", "error", err)
	}
	if err = event.Dispatch(ctx, PassPersonalized{*pass, info}); err != nil {
		return nil, err
	}
	return signature, nil
}

func HandleGoogleCallback(ctx context.Context, claims Payload) error {
	id, ok := claims["objectId"].(string)
	if !ok {
		return nil
	}
	eventType := ""
	switch claims["eventType"] {
	case "save":
		eventType = "save"
	case "del":
		eventType = "remove"
	default:
		return nil
	}
	models := From(ctx).Config.Models
	pass, err := models.Passes.First(ctx, db.Values{"platform": Google, "pass_serial": id})
	if isMissing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	row := GoogleEvent{ID: uuid.Must(uuid.NewV7()).String(), MobilePassID: pass.ID, EventType: eventType, ReceivedAt: date.Now(ctx), RawPayload: db.JSON[Payload]{V: claims}}
	if err = models.GoogleEvents.Create(ctx, &row); err != nil {
		return fmt.Errorf("mobilepass: record Google callback: %w", err)
	}
	if eventType == "save" {
		return event.Dispatch(ctx, MobilePassAdded{pass})
	}
	return event.Dispatch(ctx, MobilePassRemoved{pass})
}
