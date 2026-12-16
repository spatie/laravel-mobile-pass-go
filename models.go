package mobilepass

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

type MobilePass struct {
	ID           string                     `json:"id"`
	PassSerial   string                     `json:"pass_serial"`
	Type         PassType                   `json:"type"`
	Platform     Platform                   `json:"platform"`
	BuilderName  string                     `json:"builder_name"`
	Content      db.JSON[Payload]           `json:"content"`
	Images       db.JSON[map[string]Image]  `json:"images"`
	Locales      db.JSON[map[string]Locale] `json:"locales"`
	DownloadName *string                    `json:"download_name"`
	ModelType    *string                    `json:"model_type"`
	ModelID      *string                    `json:"model_id"`
	ExpiredAt    *time.Time                 `json:"expired_at"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`
}

func (MobilePass) TableName() string { return "mobile_passes" }

type Device struct {
	ID        string    `json:"id"`
	PushToken string    `json:"push_token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Device) TableName() string { return "apple_mobile_pass_devices" }

type Registration struct {
	ID           string    `json:"id"`
	DeviceID     string    `json:"device_id"`
	PassTypeID   string    `json:"pass_type_id"`
	MobilePassID string    `json:"mobile_pass_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Registration) TableName() string { return "apple_mobile_pass_registrations" }

type Personalization struct {
	ID                   string            `json:"id"`
	MobilePassID         string            `json:"mobile_pass_id"`
	Description          string            `json:"description"`
	RequiredFields       db.JSON[[]string] `json:"required_fields"`
	TermsAndConditions   *string           `json:"terms_and_conditions"`
	PersonalizationToken *string           `json:"personalization_token"`
	SubmittedInfo        db.JSON[Payload]  `json:"submitted_info"`
	PersonalizedAt       *time.Time        `json:"personalized_at"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}

func (Personalization) TableName() string { return "apple_mobile_pass_personalizations" }

type GoogleEvent struct {
	ID           string           `json:"id"`
	MobilePassID string           `json:"mobile_pass_id"`
	EventType    string           `json:"event_type"`
	ReceivedAt   time.Time        `json:"received_at"`
	RawPayload   db.JSON[Payload] `json:"raw_payload"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

func (GoogleEvent) TableName() string { return "mobile_pass_google_events" }

// Records lets each configured model keep its own table, hooks and extra columns.
type Records[R any] interface {
	First(context.Context, db.Values) (R, error)
	All(context.Context, db.Values) ([]R, error)
	Create(context.Context, *R) error
	Save(context.Context, *R) error
	Delete(context.Context, db.Values) error
	ListenUpdates(*laravel.Registrar, func(context.Context, *R) error)
}

type Models struct {
	Passes           Records[MobilePass]
	Devices          Records[Device]
	Registrations    Records[Registration]
	Personalizations Records[Personalization]
	GoogleEvents     Records[GoogleEvent]
}

func DefaultModels() Models {
	return Models{
		Passes:           UseModel(func(p *MobilePass) *MobilePass { return p }),
		Devices:          UseModel(func(p *Device) *Device { return p }),
		Registrations:    UseModel(func(p *Registration) *Registration { return p }),
		Personalizations: UseModel(func(p *Personalization) *Personalization { return p }),
		GoogleEvents:     UseModel(func(p *GoogleEvent) *GoogleEvent { return p }),
	}
}

type modelRecords[T, R any] struct{ base func(*T) *R }

// UseModel selects a Laravel model with the embedded package record returned by base.
func UseModel[T, R any](base func(*T) *R) Records[R] { return modelRecords[T, R]{base: base} }

func (s modelRecords[T, R]) query(where db.Values) *model.Builder[T] {
	q := model.Query[T]()
	for column, value := range where {
		q = q.WhereEq(column, value)
	}
	return q
}
func (s modelRecords[T, R]) First(ctx context.Context, where db.Values) (R, error) {
	v, err := s.query(where).First(ctx)
	return *s.base(&v), err
}
func (s modelRecords[T, R]) All(ctx context.Context, where db.Values) ([]R, error) {
	rows, err := s.query(where).Get(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]R, len(rows))
	for i := range rows {
		result[i] = *s.base(&rows[i])
	}
	return result, nil
}
func (s modelRecords[T, R]) Create(ctx context.Context, value *R) error {
	var row T
	*s.base(&row) = *value
	if err := model.Create(ctx, &row); err != nil {
		return err
	}
	*value = *s.base(&row)
	return nil
}
func (s modelRecords[T, R]) Save(ctx context.Context, value *R) error {
	// Read the complete custom model so package writes preserve its extra columns.
	var initial T
	*s.base(&initial) = *value
	row, err := model.Fresh(ctx, &initial)
	if err != nil {
		return err
	}
	*s.base(&row) = *value
	if err := model.Save(ctx, &row); err != nil {
		return err
	}
	*value = *s.base(&row)
	return nil
}
func (s modelRecords[T, R]) Delete(ctx context.Context, where db.Values) error {
	rows, err := s.query(where).Get(ctx)
	if err != nil {
		return err
	}
	for i := range rows {
		if err := model.Delete(ctx, &rows[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s modelRecords[T, R]) ListenUpdates(app *laravel.Registrar, notify func(context.Context, *R) error) {
	app.Listeners(laravel.Listen(func(ctx context.Context, e model.Updated[T]) error {
		return notify(ctx, s.base(&e.Model))
	}))
}

func Find(ctx context.Context, id string) (MobilePass, error) {
	return From(ctx).Config.Models.Passes.First(ctx, db.Values{"id": id})
}

func ForModel[T any](modelType, modelID string) *model.Builder[T] {
	return model.Query[T]().WhereEq("model_type", modelType).WhereEq("model_id", modelID)
}

func (p *MobilePass) Associate(ctx context.Context, modelType, modelID string) error {
	p.ModelType, p.ModelID = &modelType, &modelID
	return From(ctx).Config.Models.Passes.Save(ctx, p)
}

func (p *MobilePass) Save(ctx context.Context) error {
	c := From(ctx).Config
	if p.ID == "" {
		p.ID = uuid.NewString()
		if err := c.Models.Passes.Create(ctx, p); err != nil {
			p.ID = ""
			return err
		}
		return nil
	}
	return c.Models.Passes.Save(ctx, p)
}

func pushUpdate(ctx context.Context, p *MobilePass) error {
	c := From(ctx).Config
	if c.QueueConnection == "" {
		return p.Notify(ctx)
	}
	_, err := queue.OnConnection(c.QueueConnection).OnQueue(c.QueueName).Dispatch(ctx, c.Job(p.ID))
	return err
}

func (p *MobilePass) Notify(ctx context.Context) error {
	a := From(ctx).Config.Actions
	switch p.Platform {
	case Apple:
		return a.NotifyApple(ctx, p)
	case Google:
		return a.NotifyGoogle(ctx, p)
	default:
		return ErrPlatform
	}
}

func (p *MobilePass) Expire(ctx context.Context) error {
	now := date.Now(ctx)
	switch p.Platform {
	case Apple:
		p.Content.V["voided"] = true
		p.Content.V["expirationDate"] = now.Format(time.RFC3339)
	case Google:
		objectPayload(p)["state"] = "EXPIRED"
	default:
		return ErrPlatform
	}
	p.ExpiredAt = &now
	return p.Save(ctx)
}

func (p *MobilePass) UpdateField(ctx context.Context, key string, value any, options ...Payload) error {
	if p.Platform != Apple {
		return ErrPlatform
	}
	for _, block := range []string{string(p.Type), "posterGeneric"} {
		fields, _ := p.Content.V[block].(map[string]any)
		for _, zone := range []string{"headerFields", "primaryFields", "secondaryFields", "auxiliaryFields", "backFields", "footerFields"} {
			data, err := jsonFields(fields[zone])
			if err != nil {
				return err
			}
			for _, f := range data {
				if f["key"] == key {
					f["value"] = value
					for _, o := range options {
						for k, v := range o {
							f[k] = v
						}
					}
				}
			}
			if len(data) > 0 {
				fields[zone] = data
			}
		}
	}
	return p.Save(ctx)
}

func (p *MobilePass) IsCurrentlyInWallet(ctx context.Context) (bool, error) {
	c := From(ctx).Config.Models
	if p.Platform == Apple {
		rows, err := c.Registrations.All(ctx, db.Values{"mobile_pass_id": p.ID})
		return len(rows) > 0, err
	}
	rows, err := c.GoogleEvents.All(ctx, db.Values{"mobile_pass_id": p.ID})
	var latest GoogleEvent
	for _, row := range rows {
		if row.ReceivedAt.After(latest.ReceivedAt) || row.ReceivedAt.Equal(latest.ReceivedAt) && row.ID > latest.ID {
			latest = row
		}
	}
	return latest.EventType == "save", err
}

type PushPassUpdate struct {
	PassID string `json:"pass_id"`
}

func (j PushPassUpdate) Handle(ctx context.Context) error {
	p, err := Find(ctx, j.PassID)
	if err != nil {
		return fmt.Errorf("mobilepass: load update: %w", err)
	}
	return p.Notify(ctx)
}

func isMissing(err error) bool { var target *db.NotFoundError; return errors.As(err, &target) }
