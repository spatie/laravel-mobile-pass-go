// Package mobilepass creates and maintains Apple Wallet and Google Wallet passes in Laravel Go.
package mobilepass

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

type Platform string
type PassType string
type Payload = map[string]any

const (
	Apple        Platform = "apple"
	Google       Platform = "google"
	BoardingPass PassType = "boardingPass"
	EventTicket  PassType = "eventTicket"
	Coupon       PassType = "coupon"
	StoreCard    PassType = "storeCard"
	Generic      PassType = "generic"
)

var (
	ErrInvalidPass  = errors.New("mobilepass: invalid pass")
	ErrPlatform     = errors.New("mobilepass: platform does not support this operation")
	ErrUnauthorized = errors.New("mobilepass: unauthorized")
)

type AppleConfig struct {
	OrganizationName, TypeIdentifier, TeamIdentifier  string
	Certificate, CertificatePath, CertificatePassword string
	// WWDRCertificatePath contains Apple's intermediate certificate in PEM format.
	WWDRCertificatePath                           string
	PushBaseURL, WebServiceHost, WebServiceSecret string
	PerPassTokens, AcceptSharedSecret             bool
}

type GoogleConfig struct {
	IssuerID, Key, KeyPath, APIBaseURL string
	Origins                            []string
}

type Actions struct {
	RegisterDevice       func(context.Context, *MobilePass, string, string) (bool, error)
	UnregisterDevice     func(context.Context, *MobilePass, string) error
	NotifyApple          func(context.Context, *MobilePass) error
	NotifyGoogle         func(context.Context, *MobilePass) error
	Personalize          func(context.Context, *MobilePass, string, Payload) ([]byte, error)
	HandleGoogleCallback func(context.Context, Payload) error
}

type Config struct {
	Apple                      AppleConfig
	Google                     GoogleConfig
	Models                     Models
	Actions                    Actions
	RoutePrefix                string
	QueueConnection, QueueName string
	// Builder callbacks run before validation, both for new and stored passes.
	Builders map[string]func(context.Context, *MobilePass) error
	// Job replaces the update job. Register its concrete type in JobTypes too.
	Job      func(string) any
	JobTypes []any
}

type Package struct{ configure []func(*Config) }
type Service struct {
	Config       Config
	tokenMu      sync.Mutex
	accessToken  string
	tokenExpires time.Time
	rootMu       sync.Mutex
	rootKeys     []googleRootKey
	rootExpires  time.Time
}

func New(configure ...func(*Config)) *Package { return &Package{configure: configure} }

func (p *Package) Register(app *laravel.Registrar) error {
	e := app.Env()
	c := Config{
		Apple: AppleConfig{
			OrganizationName:    e.String("MOBILE_PASS_APPLE_ORGANIZATION_NAME", ""),
			TypeIdentifier:      e.String("MOBILE_PASS_APPLE_TYPE_IDENTIFIER", ""),
			TeamIdentifier:      e.String("MOBILE_PASS_APPLE_TEAM_IDENTIFIER", ""),
			Certificate:         e.String("MOBILE_PASS_APPLE_CERTIFICATE", ""),
			CertificatePath:     e.String("MOBILE_PASS_APPLE_CERTIFICATE_PATH", ""),
			CertificatePassword: e.String("MOBILE_PASS_APPLE_CERTIFICATE_PASSWORD", ""),
			WWDRCertificatePath: e.String("MOBILE_PASS_APPLE_WWDR_CERTIFICATE_PATH", ""),
			PushBaseURL:         "https://api.push.apple.com/3/device",
			WebServiceHost:      e.String("MOBILE_PASS_APPLE_WEBSERVICE_HOST", ""),
			WebServiceSecret:    e.String("MOBILE_PASS_APPLE_WEBSERVICE_SECRET", ""),
			PerPassTokens:       e.Bool("MOBILE_PASS_APPLE_WEBSERVICE_PER_PASS_TOKENS", false),
			AcceptSharedSecret:  e.Bool("MOBILE_PASS_APPLE_WEBSERVICE_ACCEPT_SHARED_SECRET", true),
		},
		Google: GoogleConfig{
			IssuerID:   e.String("MOBILE_PASS_GOOGLE_ISSUER_ID", ""),
			Key:        e.String("MOBILE_PASS_GOOGLE_KEY", ""),
			KeyPath:    e.String("MOBILE_PASS_GOOGLE_KEY_PATH", ""),
			APIBaseURL: e.String("MOBILE_PASS_GOOGLE_API_BASE_URL", "https://walletobjects.googleapis.com/walletobjects/v1"),
			Origins:    []string{e.String("APP_URL", "")},
		},
		Models: DefaultModels(), RoutePrefix: "/passkit/v1",
		QueueConnection: e.String("MOBILE_PASS_QUEUE_CONNECTION", ""),
		QueueName:       e.String("MOBILE_PASS_QUEUE_NAME", "default"),
		Builders:        map[string]func(context.Context, *MobilePass) error{},
		Job:             func(id string) any { return PushPassUpdate{PassID: id} },
		JobTypes:        []any{PushPassUpdate{}},
		Actions: Actions{RegisterDevice: RegisterDevice, UnregisterDevice: UnregisterDevice,
			NotifyApple: NotifyApple, NotifyGoogle: NotifyGoogle, Personalize: Personalize,
			HandleGoogleCallback: HandleGoogleCallback},
	}
	for _, configure := range p.configure {
		configure(&c)
	}
	if !strings.HasPrefix(c.RoutePrefix, "/") || !strings.HasSuffix(c.RoutePrefix, "/v1") {
		return fmt.Errorf("mobilepass: route prefix must start with / and end with /v1")
	}
	if c.Apple.WebServiceHost == "" && strings.HasPrefix(e.String("APP_URL", ""), "https://") {
		c.Apple.WebServiceHost = e.String("APP_URL", "")
	}
	if c.Apple.WebServiceHost != "" && !strings.HasPrefix(c.Apple.WebServiceHost, "https://") {
		return fmt.Errorf("mobilepass: Apple web service host must use HTTPS")
	}
	if c.Apple.PerPassTokens && e.String("APP_KEY", "") == "" {
		return fmt.Errorf("mobilepass: per-pass tokens require APP_KEY")
	}
	service := &Service{Config: c}
	app.Services(service)
	app.Migrations(Migrations...)
	app.Jobs(c.JobTypes...)
	c.Models.Passes.ListenUpdates(app, pushUpdate)
	app.Bare(func(r *routing.Router, _ *config.Config) { service.routes(r) })
	return nil
}

func From(ctx context.Context) *Service { return laravel.ServicesOf[*Service](ctx) }

var _ laravel.Package = (*Package)(nil)
