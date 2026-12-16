package mobilepass

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type Image struct {
	X1     string `json:"x1"`
	X2     string `json:"x2,omitempty"`
	X3     string `json:"x3,omitempty"`
	Remote bool   `json:"remote,omitempty"`
}
type Locale struct {
	Strings map[string]string `json:"strings"`
	Images  map[string]Image  `json:"images"`
}

type Builder struct {
	Pass            MobilePass
	personalization *Personalization
	err             error
}

func NewApple(kind PassType) *Builder {
	return &Builder{Pass: MobilePass{Platform: Apple, Type: kind, BuilderName: string(kind),
		Content: db.JSON[Payload]{V: Payload{string(kind): Payload{}}},
		Images:  db.JSON[map[string]Image]{V: map[string]Image{}},
		Locales: db.JSON[map[string]Locale]{V: map[string]Locale{}},
	}}
}

func NewGoogle(kind PassType, classSuffix string) *Builder {
	return &Builder{Pass: MobilePass{Platform: Google, Type: kind, BuilderName: string(kind),
		Content: db.JSON[Payload]{V: Payload{"googleClassType": googleResource(kind) + "Class", "googleClassId": classSuffix,
			"googleObjectPayload": Payload{"state": "ACTIVE"}}},
		Images:  db.JSON[map[string]Image]{V: map[string]Image{}},
		Locales: db.JSON[map[string]Locale]{V: map[string]Locale{}},
	}}
}

func Hydrate(pass MobilePass) *Builder { return &Builder{Pass: pass} }

// Set accepts the platform's native payload keys, including nested semantics.
func (b *Builder) Set(values Payload) *Builder {
	target := b.Pass.Content.V
	if b.Pass.Platform == Google {
		target = objectPayload(&b.Pass)
	}
	maps.Copy(target, values)
	return b
}
func (b *Builder) Serial(serial string) *Builder { b.Pass.PassSerial = serial; return b }
func (b *Builder) Named(name string) *Builder    { b.Pass.DownloadName = &name; return b }
func (b *Builder) Using(name string) *Builder    { b.Pass.BuilderName = name; return b }

// Field adds or replaces a field in primaryFields unless a zone is supplied.
func (b *Builder) Field(key string, value any, options Payload, zone ...string) *Builder {
	if b.Pass.Platform != Apple {
		b.err = ErrPlatform
		return b
	}
	z := "primaryFields"
	if len(zone) > 0 {
		z = zone[0]
	}
	block, ok := b.Pass.Content.V[string(b.Pass.Type)].(map[string]any)
	if !ok {
		b.err = fmt.Errorf("%w: Apple field block must be an object", ErrInvalidPass)
		return b
	}
	fields, err := jsonFields(block[z])
	if err != nil {
		b.err = fmt.Errorf("%w: %s must be a field array", ErrInvalidPass, z)
		return b
	}
	f := maps.Clone(options)
	if f == nil {
		f = Payload{}
	}
	f["key"], f["value"] = key, value
	if _, ok := f["label"]; !ok {
		f["label"] = cases.Title(language.Und).String(strings.ReplaceAll(key, "_", " "))
	}
	for i, v := range fields {
		if v["key"] == key {
			fields[i] = f
			block[z] = fields
			return b
		}
	}
	block[z] = append(fields, f)
	return b
}

func (b *Builder) Barcode(format, message string, altText ...string) *Builder {
	code := Payload{"format": format, "message": message, "messageEncoding": "iso-8859-1"}
	if b.Pass.Platform == Google {
		code = Payload{"type": format, "value": message}
		if len(altText) > 0 {
			code["alternateText"] = altText[0]
		}
		return b.Set(Payload{"barcode": code})
	}
	if len(altText) > 0 {
		code["altText"] = altText[0]
	}
	codes, err := jsonFields(b.Pass.Content.V["barcodes"])
	if err != nil {
		b.err = fmt.Errorf("%w: barcodes must be an array", ErrInvalidPass)
		return b
	}
	b.Pass.Content.V["barcodes"] = append(codes, code)
	b.Pass.Content.V["barcode"] = code
	return b
}

func WifiURI(ssid, password string, hidden bool) string {
	escape := strings.NewReplacer("\\", "\\\\", ";", "\\;", ",", "\\,", ":", "\\:", "\"", "\\\"")
	kind := "WPA"
	if password == "" {
		kind = "nopass"
	}
	return fmt.Sprintf("WIFI:T:%s;S:%s;P:%s;H:%t;;", kind, escape.Replace(ssid), escape.Replace(password), hidden)
}

func (b *Builder) Image(name string, image Image) *Builder { b.Pass.Images.V[name] = image; return b }
func (b *Builder) Locale(language string, locale Locale) *Builder {
	b.Pass.Locales.V[language] = locale
	return b
}
func (b *Builder) Personalize(description string, fields []string, terms *string) *Builder {
	b.personalization = &Personalization{Description: description, RequiredFields: db.JSON[[]string]{V: fields}, TermsAndConditions: terms}
	return b
}

func (b *Builder) Data(ctx context.Context) (Payload, error) {
	if b.err != nil {
		return nil, b.err
	}
	c := From(ctx).Config
	p := &b.Pass
	if p.PassSerial == "" {
		p.PassSerial = uuid.NewString()
	}
	if customize := c.Builders[p.BuilderName]; customize != nil {
		if err := customize(ctx, p); err != nil {
			return nil, err
		}
	} else if p.BuilderName != string(p.Type) {
		return nil, fmt.Errorf("%w: builder %q is not registered", ErrInvalidPass, p.BuilderName)
	}
	if p.Platform == Google {
		if b.personalization != nil {
			return nil, ErrPlatform
		}
		if googleResource(p.Type) == "" {
			return nil, fmt.Errorf("%w: unknown Google pass type", ErrInvalidPass)
		}
		if c.Google.IssuerID == "" {
			return nil, fmt.Errorf("%w: Google issuer ID is required", ErrInvalidPass)
		}
		class, _ := p.Content.V["googleClassId"].(string)
		if class == "" {
			return nil, fmt.Errorf("%w: Google class is required", ErrInvalidPass)
		}
		class = qualified(c.Google.IssuerID, class)
		p.PassSerial = qualified(c.Google.IssuerID, p.PassSerial)
		p.Content.V["googleClassId"], p.Content.V["googleObjectId"] = class, p.PassSerial
		payload := objectPayload(p)
		payload["id"], payload["classId"] = p.PassSerial, class
		return payload, nil
	}
	if p.Platform != Apple {
		return nil, ErrPlatform
	}
	d := p.Content.V
	d["formatVersion"], d["serialNumber"] = 1, p.PassSerial
	for k, v := range map[string]string{"organizationName": c.Apple.OrganizationName, "teamIdentifier": c.Apple.TeamIdentifier, "passTypeIdentifier": c.Apple.TypeIdentifier} {
		if d[k] == nil || d[k] == "" {
			d[k] = v
		}
	}
	if _, exists := d["authenticationToken"]; !exists && c.Apple.WebServiceSecret != "" && c.Apple.WebServiceHost != "" {
		token := c.Apple.WebServiceSecret
		if c.Apple.PerPassTokens {
			token = authenticationToken(p.PassSerial, c.Apple.WebServiceSecret, config.From(ctx).App.Key)
		}
		d["authenticationToken"] = token
		d["webServiceURL"] = strings.TrimRight(c.Apple.WebServiceHost, "/") + strings.TrimSuffix(c.RoutePrefix, "/v1")
	}
	for _, key := range []string{"description", "organizationName", "teamIdentifier", "passTypeIdentifier", "serialNumber"} {
		v, ok := d[key].(string)
		if !ok || v == "" {
			return nil, fmt.Errorf("%w: %s is required", ErrInvalidPass, key)
		}
	}
	if token, ok := d["authenticationToken"].(string); ok && len(token) < 16 {
		return nil, fmt.Errorf("%w: authentication token needs 16 characters", ErrInvalidPass)
	}
	switch p.Type {
	case Generic, EventTicket, Coupon, StoreCard:
	case BoardingPass:
		block, _ := d[string(p.Type)].(map[string]any)
		switch block["transitType"] {
		case "PKTransitTypeAir", "PKTransitTypeTrain", "PKTransitTypeBus", "PKTransitTypeBoat", "PKTransitTypeGeneric":
		default:
			return nil, fmt.Errorf("%w: transitType is required", ErrInvalidPass)
		}
	default:
		return nil, fmt.Errorf("%w: unknown Apple pass type", ErrInvalidPass)
	}
	if b.personalization != nil && d["nfc"] == nil {
		return nil, fmt.Errorf("%w: personalization requires NFC", ErrInvalidPass)
	}
	if d["relevantDate"] == nil {
		dates, err := jsonFields(d["relevantDates"])
		if err != nil {
			return nil, err
		}
		if len(dates) > 0 {
			if value := dates[0]["date"]; value != nil {
				d["relevantDate"] = value
			} else {
				d["relevantDate"] = dates[0]["startDate"]
			}
		}
	}
	return d, nil
}

func (b *Builder) Save(ctx context.Context) (MobilePass, error) {
	payload, err := b.Data(ctx)
	if err != nil {
		return MobilePass{}, err
	}
	if b.Pass.Platform == Google {
		_, err = GoogleRequest(ctx, "POST", googleResource(b.Pass.Type)+"Object", b.Pass.PassSerial, payload)
		if err != nil {
			return MobilePass{}, err
		}
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := b.Pass.Save(ctx); err != nil {
			return err
		}
		if b.personalization == nil {
			return nil
		}
		store := From(ctx).Config.Models.Personalizations
		row, err := store.First(ctx, db.Values{"mobile_pass_id": b.Pass.ID})
		create := isMissing(err)
		if err != nil && !create {
			return err
		}
		if create {
			row = *b.personalization
			row.ID = uuid.NewString()
			row.MobilePassID = b.Pass.ID
		} else {
			row.Description = b.personalization.Description
			row.RequiredFields = b.personalization.RequiredFields
			row.TermsAndConditions = b.personalization.TermsAndConditions
		}
		if create {
			return store.Create(ctx, &row)
		}
		return store.Save(ctx, &row)
	})
	return b.Pass, err
}

func (b *Builder) Generate(ctx context.Context) ([]byte, error) {
	if b.err != nil {
		return nil, b.err
	}
	return b.Pass.generate(ctx, b.personalization)
}

func googleResource(kind PassType) string {
	switch kind {
	case BoardingPass:
		return "flight"
	case EventTicket:
		return "eventTicket"
	case Coupon:
		return "offer"
	case StoreCard:
		return "loyalty"
	case Generic:
		return "generic"
	}
	return ""
}
func qualified(issuer, id string) string {
	if strings.HasPrefix(id, issuer+".") {
		return id
	}
	return issuer + "." + id
}
func objectPayload(p *MobilePass) Payload {
	v, _ := p.Content.V["googleObjectPayload"].(map[string]any)
	return v
}
func jsonFields(value any) ([]Payload, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var fields []Payload
	err = json.Unmarshal(data, &fields)
	return fields, err
}

// Localized creates Google's localized-string payload, with optional translations.
func Localized(value, language string, translations ...map[string]string) Payload {
	d := Payload{"defaultValue": Payload{"value": value, "language": language}}
	var translated []Payload
	for _, set := range translations {
		for language, value := range set {
			translated = append(translated, Payload{"value": value, "language": language})
		}
	}
	if len(translated) > 0 {
		d["translatedValues"] = translated
	}
	return d
}
func GoogleImage(url string) Payload { return Payload{"sourceUri": Payload{"uri": url}} }

// RelevantInterval also emits the legacy relevantDate when compiled by Data.
func RelevantInterval(start, end time.Time) Payload {
	return Payload{"startDate": start.Format(time.RFC3339), "endDate": end.Format(time.RFC3339)}
}
