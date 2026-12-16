package mobilepass_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/digitorus/pkcs7"
	mp "github.com/spatie/laravel-mobile-pass-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/event"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"software.sslmate.com/src/go-pkcs12"
)

func newApp(t testing.TB, configure ...func(*mp.Config)) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{mp.New(append([]func(*mp.Config){func(c *mp.Config) {
			c.Apple.OrganizationName = "Spatie"
			c.Apple.TypeIdentifier = "pass.be.spatie.test"
			c.Apple.TeamIdentifier = "TEAM123"
			c.Apple.WebServiceHost = "https://example.com"
			c.Apple.WebServiceSecret = "test-shared-secret-at-least-16"
			c.Google.IssuerID = "123456789"
		}}, configure...)...)},
		Migrations: []db.Migration{{Name: "2026_12_16_000010_custom_columns", Run: func(ctx context.Context) error {
			for _, table := range []string{"mobile_passes", "apple_mobile_pass_devices", "apple_mobile_pass_registrations", "apple_mobile_pass_personalizations", "mobile_pass_google_events"} {
				if err := schema.Alter(ctx, table, func(t *schema.Blueprint) { t.String("custom_marker").Nullable() }); err != nil {
					return err
				}
			}
			return nil
		}}},
		Routes: laravel.Routes{Bare: func(r *routing.Router, _ *config.Config) {
			r.Get("/ticket/{id}", func(r *web.Request) *web.Response {
				p, err := mp.Find(r, r.PathValue("id"))
				if err != nil {
					return web.Fail(err)
				}
				return p.Response(r)
			})
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:", "APP_URL": "https://example.com"}), laraveltest.RefreshDatabase)
}

func apple(t testing.TB, client *laraveltest.Client, serial string) mp.MobilePass {
	t.Helper()
	p, err := mp.NewApple(mp.EventTicket).Serial(serial).Set(mp.Payload{"description": "Beatles Live at Shea"}).Field("seat", "22", mp.Payload{"label": "Seat"}, "secondaryFields").Save(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func certificate(t testing.TB, c *mp.Config) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "Test pass signer"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	p12, err := pkcs12.Modern.Encode(key, cert, nil, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	c.Apple.Certificate = base64.StdEncoding.EncodeToString(p12)
	c.Apple.CertificatePassword = "test-password"
}

func googleKey(t testing.TB, c *mp.Config) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	account, err := json.Marshal(mp.Payload{"client_email": "wallet@example.com", "private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))})
	if err != nil {
		t.Fatal(err)
	}
	c.Google.Key = string(account)
	return key
}

func archive(t testing.TB, data []byte) map[string][]byte {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{}
	for _, file := range r.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[file.Name] = body
	}
	return files
}

func TestApplePassRoundTripSignsManifestAndServesSignedDownload(t *testing.T) {
	client := newApp(t, func(c *mp.Config) { certificate(t, c) })
	http := httpclienttest.New(client).PreventStrayRequests().Respond("https://cdn.example.com/*", httpclienttest.Text("png contents"))
	pass, err := mp.NewApple(mp.Generic).Serial("CUSTOM-42").Named("badge.pkpass").
		Set(mp.Payload{"description": "Conference badge", "sharingProhibited": false, "nfc": mp.Payload{"message": "badge", "encryptionPublicKey": "example"}}).
		Image("icon", mp.Image{X1: "https://cdn.example.com/icon.png", Remote: true}).
		Locale("nl", mp.Locale{Strings: map[string]string{"Name": "Naam"}}).
		Field("name", "Ringo", nil).
		Barcode("PKBarcodeFormatQR", "BADGE-42").Barcode("PKBarcodeFormatAztec", "SECOND").Save(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := mp.Find(client.Context(), pass.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := loaded.Generate(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	files := archive(t, data)
	if string(files["nl.lproj/pass.strings"]) != "\"Name\" = \"Naam\";\n" {
		t.Fatalf("locale: %q", files["nl.lproj/pass.strings"])
	}
	if string(files["icon.png"]) != "png contents" {
		t.Fatal("remote image not embedded")
	}
	var manifest map[string]string
	if err = json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	for name, expected := range manifest {
		sum := sha1.Sum(files[name])
		if hex.EncodeToString(sum[:]) != expected {
			t.Fatalf("bad manifest hash for %s", name)
		}
	}
	signed, err := pkcs7.Parse(files["signature"])
	if err != nil {
		t.Fatal(err)
	}
	signed.Content = files["manifest.json"]
	if err = signed.Verify(); err != nil {
		t.Fatalf("invalid CMS signature: %v", err)
	}
	payload, err := mp.ReadPKPass(data)
	if err != nil {
		t.Fatal(err)
	}
	if payload["serialNumber"] != "CUSTOM-42" || payload["sharingProhibited"] != false {
		t.Fatalf("payload: %v", payload)
	}
	barcodes, ok := payload["barcodes"].([]any)
	if !ok || len(barcodes) != 2 || barcodes[0].(map[string]any)["format"] != "PKBarcodeFormatQR" || barcodes[1].(map[string]any)["format"] != "PKBarcodeFormatAztec" {
		t.Fatalf("barcode preference order: %v", payload["barcodes"])
	}
	link, err := pass.AddToWalletURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get(link).AssertOK().AssertHeader("Content-Type", mp.PassMIME).AssertHeader("Content-Disposition", `attachment; filename=badge.pkpass`)
	client.Get(strings.Split(link, "?")[0]).AssertStatus(403)
	client.Get("/ticket/" + pass.ID).AssertOK()
	http.AssertSentCount(3)
	temporary, err := urls.TemporarySignedRoute(client.Context(), "mobile-pass.apple.download", time.Hour, "mobilePass", pass.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(2 * time.Hour)
	client.Get(temporary).AssertStatus(403)
}

func TestAppleRoutePrefix(t *testing.T) {
	for _, prefix := range []string{"wallet/v1", "/wallet", "/wallet/v1/"} {
		_, err := laravel.Migrations(laravel.Options{
			Env: config.NewEnv(nil),
			Packages: []laravel.Package{mp.New(func(c *mp.Config) {
				c.RoutePrefix = prefix
			})},
		})
		if err == nil || !strings.Contains(err.Error(), "route prefix") {
			t.Errorf("expected route prefix error for %q, got %v", prefix, err)
		}
	}
	client := newApp(t, func(c *mp.Config) { c.RoutePrefix = "/wallet/v1" })
	pass := apple(t, client, "CUSTOM-ROUTE")
	if pass.Content.V["webServiceURL"] != "https://example.com/wallet" {
		t.Fatalf("incorrect Apple web service URL: %v", pass.Content.V["webServiceURL"])
	}
	endpoint := strings.TrimPrefix(pass.Content.V["webServiceURL"].(string), "https://example.com") + "/v1/devices/device/registrations/pass.be.spatie.test/CUSTOM-ROUTE"
	client.WithHeader("Authorization", "ApplePass "+pass.Content.V["authenticationToken"].(string)).
		PostJSON(endpoint, mp.Payload{"pushToken": "custom-route-push"}).AssertStatus(201)
}

func TestAppleDeviceLifecycleUpdatesAndExpiry(t *testing.T) {
	client := newApp(t, func(c *mp.Config) { certificate(t, c); c.Apple.PerPassTokens = true })
	http := httpclienttest.New(client).PreventStrayRequests().Respond("https://api.push.apple.com/*", httpclienttest.JSON(mp.Payload{}))
	pass := apple(t, client, "SERIAL-NOT-ID")
	second := apple(t, client, "OTHER-PASS")
	endpoint := "/passkit/v1/devices/DEVICE-42/registrations/pass.be.spatie.test/" + pass.PassSerial
	client.PostJSON(endpoint, mp.Payload{"pushToken": "push-1"}).AssertStatus(401)
	client.WithHeader("Authorization", "ApplePass "+second.Content.V["authenticationToken"].(string)).PostJSON(endpoint, mp.Payload{"pushToken": "push-1"}).AssertStatus(401)
	authorized := client.WithHeader("Authorization", "ApplePass "+pass.Content.V["authenticationToken"].(string))
	authorized.PostJSON(endpoint, mp.Payload{}).AssertStatus(422)
	authorized.PostJSON(endpoint, mp.Payload{"pushToken": "push-1"}).AssertStatus(201)
	authorized.PostJSON(endpoint, mp.Payload{"pushToken": "push-2"}).AssertOK()
	client.AssertDatabaseCount("apple_mobile_pass_registrations", 1)
	client.AssertDatabaseHas("apple_mobile_pass_devices", db.Values{"id": "DEVICE-42", "push_token": "push-2"})
	inWallet, err := pass.IsCurrentlyInWallet(client.Context())
	if err != nil || !inWallet {
		t.Fatalf("in wallet: %t %v", inWallet, err)
	}
	client.Get("/passkit/v1/devices/DEVICE-42/registrations/pass.be.spatie.test").AssertOK().AssertJSONPath("serialNumbers.0", "SERIAL-NOT-ID")
	client.Get("/passkit/v1/devices/DEVICE-42/registrations/pass.be.spatie.test?passesUpdatedSince=" + pass.UpdatedAt.Add(time.Hour).UTC().Format(time.RFC3339)).AssertStatus(204)
	client.Travel(2 * time.Second)
	if err = pass.UpdateField(client.Context(), "seat", "24", mp.Payload{"changeMessage": "Seat changed to %@"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := mp.Find(client.Context(), pass.ID)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(loaded.Content.V)
	if !bytes.Contains(encoded, []byte(`"value":"24"`)) {
		t.Fatalf("field update not persisted: %s", encoded)
	}
	http.AssertSent(func(r *httpclienttest.Request) bool {
		return strings.HasSuffix(r.URL, "/push-2") && r.Header.Get("apns-topic") == "pass.be.spatie.test"
	})
	authorized.WithHeader("If-Modified-Since", pass.UpdatedAt.UTC().Format(nethttp.TimeFormat)).Get("/passkit/v1/passes/pass.be.spatie.test/" + pass.PassSerial).AssertStatus(304)
	if err = pass.Expire(client.Context()); err != nil {
		t.Fatal(err)
	}
	if pass.ExpiredAt == nil || pass.Content.V["voided"] != true {
		t.Fatal("pass did not expire")
	}
	authorized.Delete(endpoint).AssertOK()
	client.AssertDatabaseCount("apple_mobile_pass_registrations", 0)
}

func TestAppleGonePushRemovesRegistrationAndServerFailureIsReturned(t *testing.T) {
	for _, status := range []int{410, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			client := newApp(t, func(c *mp.Config) { certificate(t, c) })
			httpclienttest.New(client).PreventStrayRequests().Respond("https://api.push.apple.com/*", httpclienttest.Status(status))
			pass := apple(t, client, "ticket")
			if _, err := mp.RegisterDevice(client.Context(), &pass, "device", "push"); err != nil {
				t.Fatal(err)
			}
			err := pass.Notify(client.Context())
			if status == 410 {
				if err != nil {
					t.Fatal(err)
				}
				client.AssertDatabaseCount("apple_mobile_pass_registrations", 0)
			} else {
				var wallet *mp.WalletError
				if !errors.As(err, &wallet) || wallet.Status != 503 {
					t.Fatalf("wanted wallet error, got %v", err)
				}
			}
		})
	}
}

func TestGoogleObjectConflictUpdateExpiryAndSignedSaveURL(t *testing.T) {
	var key *rsa.PrivateKey
	client := newApp(t, func(c *mp.Config) { key = googleKey(t, c) })
	http := httpclienttest.New(client).PreventStrayRequests().
		Respond("https://oauth2.googleapis.com/token", httpclienttest.JSON(mp.Payload{"access_token": "fake-token", "expires_in": 3600})).
		Respond("https://walletobjects.googleapis.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
			if r.Method == "POST" {
				return httpclienttest.Status(409)
			}
			return httpclienttest.JSON(mp.Payload{"id": "123456789.john"})
		}))
	class := mp.NewGoogleClass(mp.EventTicket, "shea").Set(mp.Payload{"eventName": mp.Localized("Beatles Live at Shea", "en-US")})
	if err := class.Save(client.Context()); err != nil {
		t.Fatal(err)
	}
	pass, err := mp.NewGoogle(mp.EventTicket, "shea").Serial("john").Set(mp.Payload{"ticketHolderName": "John Lennon", "seatInfo": mp.Payload{"seat": mp.Localized("22", "en-US")}}).Barcode("QR_CODE", "TICKET-42").Save(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if pass.PassSerial != "123456789.john" {
		t.Fatalf("serial %s", pass.PassSerial)
	}
	link, err := pass.AddToWalletURL(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(strings.TrimPrefix(link, "https://pay.google.com/gp/v/save/"), ".")
	if len(parts) != 3 {
		t.Fatalf("invalid JWT %s", link)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err = rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], signature); err != nil {
		t.Fatal(err)
	}
	claimsBytes, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims mp.Payload
	if err = json.Unmarshal(claimsBytes, &claims); err != nil {
		t.Fatal(err)
	}
	if claims["typ"] != "savetowallet" || !bytes.Contains(claimsBytes, []byte(`"eventTicketObjects":[{"id":"123456789.john"}]`)) {
		t.Fatalf("JWT claims %s", claimsBytes)
	}
	if err = pass.Expire(client.Context()); err != nil {
		t.Fatal(err)
	}
	http.AssertSent(func(r *httpclienttest.Request) bool {
		return r.Method == "PATCH" && strings.HasSuffix(r.URL, "eventTicketObject/123456789.john") && bytes.Contains(r.Body, []byte(`"state":"EXPIRED"`))
	})
	client.Get("/ticket/" + pass.ID).AssertStatus(302)
	if _, err = pass.Generate(client.Context()); !errors.Is(err, mp.ErrPlatform) {
		t.Fatalf("Google downloadable: %v", err)
	}
	if err = pass.UpdateField(client.Context(), "seat", "23"); !errors.Is(err, mp.ErrPlatform) {
		t.Fatalf("Google fields: %v", err)
	}
}

func TestEveryPassTypeUsesItsPlatformPayloadAndGoogleResource(t *testing.T) {
	for _, tc := range []struct {
		kind     mp.PassType
		resource string
	}{
		{mp.BoardingPass, "flight"}, {mp.EventTicket, "eventTicket"},
		{mp.Coupon, "offer"}, {mp.StoreCard, "loyalty"}, {mp.Generic, "generic"},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			client := newApp(t, func(c *mp.Config) { googleKey(t, c) })
			http := httpclienttest.New(client).PreventStrayRequests().
				Respond("https://oauth2.googleapis.com/token", httpclienttest.JSON(mp.Payload{"access_token": "fake-token", "expires_in": 3600})).
				Respond("https://walletobjects.googleapis.com/walletobjects/v1/"+tc.resource+"Object", httpclienttest.JSON(mp.Payload{}))
			appleBuilder := mp.NewApple(tc.kind).Set(mp.Payload{"description": "Example pass"})
			if tc.kind == mp.BoardingPass {
				appleBuilder.Set(mp.Payload{"boardingPass": mp.Payload{"transitType": "PKTransitTypeTrain"}})
			}
			applePass, err := appleBuilder.Save(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := applePass.Content.V[string(tc.kind)].(map[string]any); !ok {
				t.Fatalf("missing Apple type block: %v", applePass.Content.V)
			}
			googlePass, err := mp.NewGoogle(tc.kind, "class").Serial("object").Save(client.Context())
			if err != nil {
				t.Fatal(err)
			}
			if googlePass.Content.V["googleClassType"] != tc.resource+"Class" || googlePass.PassSerial != "123456789.object" {
				t.Fatalf("Google type metadata: %+v", googlePass)
			}
			http.AssertSentCount(2)
		})
	}
}

func TestGoogleRejectsInvalidPayloadWithoutPersistingPass(t *testing.T) {
	client := newApp(t, func(c *mp.Config) { googleKey(t, c) })
	http := httpclienttest.New(client).PreventStrayRequests().
		Respond("https://oauth2.googleapis.com/token", httpclienttest.JSON(mp.Payload{"access_token": "fake-token", "expires_in": 3600})).
		Respond("https://walletobjects.googleapis.com/*", httpclienttest.Text(`{"error":"bad payload"}`).WithStatus(400))
	_, err := mp.NewGoogle(mp.Generic, "badges").Serial("rejected").Save(client.Context())
	var rejected *mp.WalletError
	if !errors.As(err, &rejected) || rejected.Status != 400 || rejected.Platform != mp.Google || rejected.Body != `{"error":"bad payload"}` {
		t.Fatalf("expected detailed WalletError, got %v", err)
	}
	client.AssertDatabaseCount("mobile_passes", 0)
	http.AssertSentCount(2)
}

func TestGoogleCallbackAuthenticatesRootIntermediateAndRecipient(t *testing.T) {
	root, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	intermediate, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	public := func(key *ecdsa.PrivateKey) string {
		der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(der)
	}
	sign := func(key *ecdsa.PrivateKey, parts ...string) string {
		var message bytes.Buffer
		for _, part := range parts {
			binary.Write(&message, binary.LittleEndian, uint32(len(part)))
			message.WriteString(part)
		}
		digest := sha256.Sum256(message.Bytes())
		signature, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
		if err != nil {
			t.Fatal(err)
		}
		return base64.StdEncoding.EncodeToString(signature)
	}
	client := newApp(t)
	http := httpclienttest.New(client).PreventStrayRequests().Respond("https://pay.google.com/gp/m/issuer/keys", httpclienttest.JSON(mp.Payload{"keys": []mp.Payload{{"keyValue": public(root), "keyExpiration": fmt.Sprint(time.Now().Add(time.Hour).UnixMilli()), "protocolVersion": "ECv2SigningOnly"}}}))
	pass := mp.NewGoogle(mp.Generic, "badges").Pass
	pass.PassSerial = "123456789.callback"
	if err := pass.Save(client.Context()); err != nil {
		t.Fatal(err)
	}
	keyJSON, _ := json.Marshal(mp.Payload{"keyValue": public(intermediate), "keyExpiration": fmt.Sprint(time.Now().Add(time.Hour).UnixMilli())})
	message := `{"objectId":"123456789.callback","eventType":"save"}`
	payload := mp.Payload{"protocolVersion": "ECv2SigningOnly", "signedMessage": message,
		"intermediateSigningKey": mp.Payload{"signedKey": string(keyJSON), "signatures": []string{sign(root, "GooglePayPasses", "ECv2SigningOnly", string(keyJSON))}},
		"signature":              sign(intermediate, "GooglePayPasses", "123456789", "ECv2SigningOnly", message)}
	client.PostJSON("/passkit/v1/google/callbacks", payload).AssertOK()
	inWallet, err := pass.IsCurrentlyInWallet(client.Context())
	if err != nil || !inWallet {
		t.Fatalf("save event not recorded: %t %v", inWallet, err)
	}
	payload["signature"] = sign(intermediate, "GooglePayPasses", "other-issuer", "ECv2SigningOnly", message)
	client.PostJSON("/passkit/v1/google/callbacks", payload).AssertStatus(401)
	payload["signature"] = "forged"
	client.PostJSON("/passkit/v1/google/callbacks", payload).AssertStatus(401)
	client.AssertDatabaseCount("mobile_pass_google_events", 1)
	http.AssertSentCount(1)
	message = `{"objectId":"123456789.callback","eventType":"del"}`
	payload["signedMessage"] = message
	payload["signature"] = sign(intermediate, "GooglePayPasses", "123456789", "ECv2SigningOnly", message)
	client.PostJSON("/passkit/v1/google/callbacks", payload).AssertOK()
	inWallet, err = pass.IsCurrentlyInWallet(client.Context())
	if err != nil || inWallet {
		t.Fatalf("remove event not recorded: %t %v", inWallet, err)
	}
	expiredKey, _ := json.Marshal(mp.Payload{"keyValue": public(intermediate), "keyExpiration": fmt.Sprint(time.Now().Add(-time.Minute).UnixMilli())})
	payload["intermediateSigningKey"] = mp.Payload{"signedKey": string(expiredKey), "signatures": []string{sign(root, "GooglePayPasses", "ECv2SigningOnly", string(expiredKey))}}
	client.PostJSON("/passkit/v1/google/callbacks", payload).AssertStatus(401)
	client.AssertDatabaseCount("mobile_pass_google_events", 2)
}

func TestPersonalizationSignsTokenAndSurvivesNotificationFailure(t *testing.T) {
	client := newApp(t, func(c *mp.Config) {
		certificate(t, c)
		c.Actions.NotifyApple = func(context.Context, *mp.MobilePass) error { return errors.New("push failed") }
	})
	httpclienttest.New(client).PreventStrayRequests()
	pass, err := mp.NewApple(mp.StoreCard).Serial("personalized").Set(mp.Payload{"description": "Rewards", "nfc": mp.Payload{"message": "member", "encryptionPublicKey": "key"}}).Personalize("Join our program", []string{"PKPersonalizationFieldName"}, nil).Save(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	data, err := pass.Generate(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archive(t, data)["personalization.json"] == nil {
		t.Fatal("missing personalization file")
	}
	signature, err := mp.Personalize(client.Context(), &pass, "personalization-token", mp.Payload{"fullName": "Paul McCartney"})
	if err != nil {
		t.Fatal(err)
	}
	signed, err := pkcs7.Parse(signature)
	if err != nil {
		t.Fatal(err)
	}
	signed.Content = []byte("personalization-token")
	if err = signed.Verify(); err != nil {
		t.Fatal(err)
	}
	data, err = pass.Generate(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archive(t, data)["personalization.json"] != nil {
		t.Fatal("personalization file remained after enrollment")
	}
	client.AssertDatabaseHas("apple_mobile_pass_personalizations", db.Values{"mobile_pass_id": pass.ID, "personalization_token": "personalization-token"})
}

type CustomPass struct {
	mp.MobilePass
	CustomMarker *string `json:"custom_marker"`
}

func (p *CustomPass) Creating(context.Context) error {
	marker := "pass-hook"
	p.CustomMarker = &marker
	return nil
}

type CustomDevice struct {
	mp.Device
	CustomMarker *string `json:"custom_marker"`
}

func (p *CustomDevice) Creating(context.Context) error {
	marker := "device-hook"
	p.CustomMarker = &marker
	return nil
}

type CustomRegistration struct {
	mp.Registration
	CustomMarker *string `json:"custom_marker"`
}

func (p *CustomRegistration) Creating(context.Context) error {
	marker := "registration-hook"
	p.CustomMarker = &marker
	return nil
}

type CustomPersonalization struct {
	mp.Personalization
	CustomMarker *string `json:"custom_marker"`
}

func (p *CustomPersonalization) Creating(context.Context) error {
	marker := "personalization-hook"
	p.CustomMarker = &marker
	return nil
}

type CustomGoogleEvent struct {
	mp.GoogleEvent
	CustomMarker *string `json:"custom_marker"`
}

func (p *CustomGoogleEvent) Creating(context.Context) error {
	marker := "event-hook"
	p.CustomMarker = &marker
	return nil
}

type CustomUpdate struct{ PassID string }

func (j CustomUpdate) Handle(ctx context.Context) error {
	p, err := mp.Find(ctx, j.PassID)
	if err != nil {
		return err
	}
	p.Content.V["custom_job"] = true
	return mp.From(ctx).Config.Models.Passes.Save(event.Muted(ctx), &p)
}

func TestCustomModelsActionsBuildersAndQueuedJobsUseRealPersistence(t *testing.T) {
	client := newApp(t, func(c *mp.Config) {
		c.Models.Passes = mp.UseModel(func(p *CustomPass) *mp.MobilePass { return &p.MobilePass })
		c.Models.Devices = mp.UseModel(func(p *CustomDevice) *mp.Device { return &p.Device })
		c.Models.Registrations = mp.UseModel(func(p *CustomRegistration) *mp.Registration { return &p.Registration })
		c.Models.Personalizations = mp.UseModel(func(p *CustomPersonalization) *mp.Personalization { return &p.Personalization })
		c.Models.GoogleEvents = mp.UseModel(func(p *CustomGoogleEvent) *mp.GoogleEvent { return &p.GoogleEvent })
		c.QueueConnection = "sync"
		c.Job = func(id string) any { return CustomUpdate{PassID: id} }
		c.JobTypes = []any{CustomUpdate{}}
		c.Actions.RegisterDevice = func(ctx context.Context, p *mp.MobilePass, device, token string) (bool, error) {
			return mp.RegisterDevice(ctx, p, device, "custom-"+token)
		}
		c.Builders["custom"] = func(ctx context.Context, p *mp.MobilePass) error {
			p.Content.V["organizationName"] = "Custom organization"
			return nil
		}
	})
	httpclienttest.New(client).PreventStrayRequests()
	pass, err := mp.NewApple(mp.StoreCard).Using("custom").Set(mp.Payload{"description": "Custom", "nfc": mp.Payload{"message": "member"}}).Personalize("Join", []string{}, nil).Save(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	endpoint := "/passkit/v1/devices/custom-device/registrations/pass.be.spatie.test/" + pass.PassSerial
	client.WithHeader("Authorization", "ApplePass test-shared-secret-at-least-16").PostJSON(endpoint, mp.Payload{"pushToken": "push"}).AssertStatus(201)
	client.AssertDatabaseHas("apple_mobile_pass_devices", db.Values{"id": "custom-device", "push_token": "custom-push"})
	for table, marker := range map[string]string{"mobile_passes": "pass-hook", "apple_mobile_pass_devices": "device-hook", "apple_mobile_pass_registrations": "registration-hook", "apple_mobile_pass_personalizations": "personalization-hook"} {
		client.AssertDatabaseHas(table, db.Values{"custom_marker": marker})
	}
	if err = pass.Associate(client.Context(), "users", "42"); err != nil {
		t.Fatal(err)
	}
	if err = pass.Expire(client.Context()); err != nil {
		t.Fatal(err)
	}
	loaded, err := model.Find[CustomPass](client.Context(), pass.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.CustomMarker == nil || *loaded.CustomMarker != "pass-hook" || loaded.Content.V["custom_job"] != true {
		t.Fatalf("custom model or job lost data: %+v", loaded)
	}
	queued := queuetest.New(client)
	if err = pass.Save(client.Context()); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(j queuetest.Job[CustomUpdate]) bool { return j.Job.PassID == pass.ID })
	loaded.Content.V["description"] = "Changed through native model API"
	if err = model.Save(client.Context(), &loaded); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[CustomUpdate](2)
	rollback := errors.New("cancel change")
	err = db.Transaction(client.Context(), func(ctx context.Context) error {
		loaded.Content.V["description"] = "Should roll back"
		if err := model.Save(ctx, &loaded); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[CustomUpdate](2)
	associated, err := mp.ForModel[CustomPass]("users", "42").First(client.Context())
	if err != nil || associated.ID != pass.ID || associated.CustomMarker == nil {
		t.Fatalf("custom associated model: %+v %v", associated, err)
	}
	if associated.Content.V["description"] != "Changed through native model API" {
		t.Fatal("rolled-back model was persisted")
	}
	google := mp.NewGoogle(mp.Generic, "badges").Pass
	google.PassSerial = "123456789.custom-event"
	if err = google.Save(client.Context()); err != nil {
		t.Fatal(err)
	}
	if err = mp.HandleGoogleCallback(client.Context(), mp.Payload{"objectId": google.PassSerial, "eventType": "save"}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("mobile_pass_google_events", db.Values{"custom_marker": "event-hook"})
}

func TestBuilderValidationAndUnsavedPersonalization(t *testing.T) {
	client := newApp(t, func(c *mp.Config) { certificate(t, c) })
	httpclienttest.New(client).PreventStrayRequests()
	for name, builder := range map[string]*mp.Builder{
		"missing description":   mp.NewApple(mp.Generic),
		"boarding transit":      mp.NewApple(mp.BoardingPass).Set(mp.Payload{"description": "Flight"}),
		"NFC required":          mp.NewApple(mp.StoreCard).Set(mp.Payload{"description": "Rewards"}).Personalize("Join", []string{}, nil),
		"unregistered builder":  mp.NewApple(mp.Generic).Using("missing").Set(mp.Payload{"description": "Badge"}),
		"bad field block":       mp.NewApple(mp.Generic).Set(mp.Payload{"generic": "wrong"}).Field("name", "Ringo", nil),
		"Google class required": mp.NewGoogle(mp.Generic, ""),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := builder.Save(client.Context()); !errors.Is(err, mp.ErrInvalidPass) {
				t.Fatalf("expected invalid pass, got %v", err)
			}
		})
	}
	builder := mp.NewApple(mp.StoreCard).Set(mp.Payload{
		"description": "Rewards", "nfc": mp.Payload{"message": "member"},
	}).Personalize("Join", []string{"PKPersonalizationFieldEmailAddress"}, nil)
	data, err := builder.Generate(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if archive(t, data)["personalization.json"] == nil {
		t.Fatal("unsaved builder lost personalization")
	}
	client.AssertDatabaseCount("mobile_passes", 0)
	client.AssertDatabaseCount("apple_mobile_pass_personalizations", 0)
	if got := mp.WifiURI("Cafe;Guest", `a:b\c`, true); got != `WIFI:T:WPA;S:Cafe\;Guest;P:a\:b\\c;H:true;;` {
		t.Fatalf("Wi-Fi escaping: %s", got)
	}
}

func ExampleNewApple() {
	pass := mp.NewApple(mp.EventTicket).Serial("BTL-SHEA-0042").Set(mp.Payload{"description": "The Beatles at Shea Stadium"}).Field("attendee", "John Lennon", mp.Payload{"label": "Name"})
	fmt.Println(pass.Pass.Platform, pass.Pass.PassSerial)
	// Output: apple BTL-SHEA-0042
}
