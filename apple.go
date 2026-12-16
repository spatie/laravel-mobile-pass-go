package mobilepass

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/v2"
	"encoding/pem"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/digitorus/pkcs7"
	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
	"go.laravel.com/urls"
	"go.laravel.com/web"
	"software.sslmate.com/src/go-pkcs12"
)

const PassMIME = "application/vnd.apple.pkpass"

func authenticationToken(serial, secret, key string) string {
	mac := hmac.New(sha256.New, []byte(secret+key))
	mac.Write([]byte(serial))
	return hex.EncodeToString(mac.Sum(nil))
}

func appleCertificate(ctx context.Context) (any, *x509.Certificate, []*x509.Certificate, error) {
	c := From(ctx).Config.Apple
	if (c.Certificate == "") == (c.CertificatePath == "") {
		return nil, nil, nil, fmt.Errorf("mobilepass: configure exactly one Apple certificate or certificate path")
	}
	var data []byte
	var err error
	if c.Certificate != "" {
		data, err = base64.StdEncoding.DecodeString(c.Certificate)
	} else {
		data, err = os.ReadFile(c.CertificatePath)
	}
	if err != nil {
		return nil, nil, nil, fmt.Errorf("mobilepass: read Apple certificate: %w", err)
	}
	key, cert, chain, err := pkcs12.DecodeChain(data, c.CertificatePassword)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("mobilepass: decode Apple certificate: %w", err)
	}
	if c.WWDRCertificatePath != "" {
		data, err = os.ReadFile(c.WWDRCertificatePath)
		if err != nil {
			return nil, nil, nil, err
		}
		block, _ := pem.Decode(data)
		if block == nil {
			return nil, nil, nil, fmt.Errorf("mobilepass: WWDR certificate must be PEM")
		}
		intermediate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, nil, nil, err
		}
		chain = append(chain, intermediate)
	}
	return key, cert, chain, nil
}

func signApple(ctx context.Context, content []byte) ([]byte, error) {
	key, cert, chain, err := appleCertificate(ctx)
	if err != nil {
		return nil, err
	}
	signed, err := pkcs7.NewSignedData(content)
	if err != nil {
		return nil, err
	}
	signed.SetDigestAlgorithm(pkcs7.OIDDigestAlgorithmSHA256)
	if err = signed.AddSigner(cert, key, pkcs7.SignerInfoConfig{}); err != nil {
		return nil, err
	}
	for _, cert := range chain {
		signed.AddCertificate(cert)
	}
	signed.Detach()
	return signed.Finish()
}

func (p *MobilePass) Generate(ctx context.Context) ([]byte, error) {
	return p.generate(ctx, nil)
}

func (p *MobilePass) generate(ctx context.Context, enrollment *Personalization) ([]byte, error) {
	if p.Platform != Apple {
		return nil, ErrPlatform
	}
	b := Hydrate(*p)
	b.personalization = enrollment
	if _, err := b.Data(ctx); err != nil {
		return nil, err
	}
	*p = b.Pass
	content, err := json.Marshal(p.Content.V)
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{"pass.json": content}
	var personalization Personalization
	if enrollment != nil {
		personalization = *enrollment
	} else if p.ID != "" {
		personalization, err = From(ctx).Config.Models.Personalizations.First(ctx, map[string]any{"mobile_pass_id": p.ID})
		if err != nil && !isMissing(err) {
			return nil, err
		}
	}
	personalized := personalization.PersonalizedAt != nil
	if (enrollment != nil || personalization.ID != "") && !personalized {
		data := Payload{"description": personalization.Description, "requiredPersonalizationFields": personalization.RequiredFields.V}
		if personalization.TermsAndConditions != nil {
			data["termsAndConditions"] = *personalization.TermsAndConditions
		}
		files["personalization.json"], err = json.Marshal(data)
		if err != nil {
			return nil, err
		}
	}
	for name, image := range p.Images.V {
		if name == "personalizationLogo" && personalized {
			continue
		}
		if err := imageFiles(ctx, files, "", name, image); err != nil {
			return nil, err
		}
	}
	for language, locale := range p.Locales.V {
		if !safeName(language) {
			return nil, fmt.Errorf("%w: invalid locale", ErrInvalidPass)
		}
		prefix := language + ".lproj/"
		keys := slices.Sorted(maps.Keys(locale.Strings))
		var text strings.Builder
		quote := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n", "\r", "\\r")
		for _, key := range keys {
			fmt.Fprintf(&text, "\"%s\" = \"%s\";\n", quote.Replace(key), quote.Replace(locale.Strings[key]))
		}
		if text.Len() > 0 {
			files[prefix+"pass.strings"] = []byte(text.String())
		}
		for name, image := range locale.Images {
			if err := imageFiles(ctx, files, prefix, name, image); err != nil {
				return nil, err
			}
		}
	}
	manifest := map[string]string{}
	for name, content := range files {
		sum := sha1.Sum(content)
		manifest[name] = hex.EncodeToString(sum[:])
	}
	files["manifest.json"], err = json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	files["signature"], err = signApple(ctx, files["manifest.json"])
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		entry, err := archive.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = entry.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func safeName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00")
}

func imageFiles(ctx context.Context, files map[string][]byte, prefix, name string, image Image) error {
	if !safeName(name) {
		return fmt.Errorf("%w: invalid image name", ErrInvalidPass)
	}
	for i, source := range []string{image.X1, image.X2, image.X3} {
		if source == "" {
			continue
		}
		var data []byte
		var err error
		if image.Remote {
			response, e := httpclient.Get(ctx, source)
			if e != nil {
				return e
			}
			if err = response.EnsureSuccessful(); err != nil {
				return err
			}
			data = response.Body
		} else {
			data, err = os.ReadFile(source)
		}
		if err != nil {
			return fmt.Errorf("mobilepass: read image: %w", err)
		}
		suffix := ""
		if i > 0 {
			suffix = fmt.Sprintf("@%dx", i+1)
		}
		files[prefix+name+suffix+".png"] = data
	}
	return nil
}

// ReadPKPass reads the payload without claiming to authenticate its signer.
func ReadPKPass(data []byte) (Payload, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, file := range archive.File {
		if file.Name != "pass.json" {
			continue
		}
		if file.UncompressedSize64 > 10<<20 {
			return nil, fmt.Errorf("%w: pass.json exceeds 10 MB", ErrInvalidPass)
		}
		reader, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		body, err := io.ReadAll(io.LimitReader(reader, 10<<20+1))
		if err != nil {
			return nil, err
		}
		var payload Payload
		err = json.Unmarshal(body, &payload)
		return payload, err
	}
	return nil, fmt.Errorf("%w: pass.json is missing", ErrInvalidPass)
}

func (p *MobilePass) AddToWalletURL(ctx context.Context) (string, error) {
	if p.Platform == Google {
		resource := googleResource(p.Type) + "Objects"
		token, err := signGoogle(ctx, Payload{"aud": "google", "typ": "savetowallet", "origins": From(ctx).Config.Google.Origins, "payload": Payload{resource: []Payload{{"id": p.PassSerial}}}})
		return "https://pay.google.com/gp/v/save/" + token, err
	}
	return urls.SignedRoute(ctx, "mobile-pass.apple.download", "mobilePass", p.ID)
}

func (p *MobilePass) Response(r *web.Request) *web.Response {
	if p.Platform == Google {
		link, err := p.AddToWalletURL(r)
		if err != nil {
			return web.Fail(err)
		}
		return web.Redirect(link)
	}
	data, err := p.Generate(r)
	if err != nil {
		return web.Fail(err)
	}
	name := "pass"
	if p.DownloadName != nil {
		name = *p.DownloadName
	}
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	return (&web.Response{Body: data, Status: 200, Header: http.Header{}}).
		WithHeader("Content-Type", PassMIME).
		WithHeader("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": strings.TrimSuffix(name, ".pkpass") + ".pkpass"}))
}

func (p *MobilePass) Attachment(ctx context.Context) (mail.Attachment, error) {
	data, err := p.Generate(ctx)
	name := "pass"
	if p.DownloadName != nil {
		name = *p.DownloadName
	}
	return mail.AttachData(data, strings.TrimSuffix(name, ".pkpass")+".pkpass").WithMime(PassMIME), err
}

func applePushClient(ctx context.Context) (*httpclient.Client, error) {
	key, cert, chain, err := appleCertificate(ctx)
	if err != nil {
		return nil, err
	}
	certificates := [][]byte{cert.Raw}
	for _, cert := range chain {
		certificates = append(certificates, cert.Raw)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ForceAttemptHTTP2 = true
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: certificates, PrivateKey: key}}}
	return httpclient.Transport(transport), nil
}
