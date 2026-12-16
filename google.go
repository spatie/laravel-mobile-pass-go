package mobilepass

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

type WalletError struct {
	Platform Platform
	Status   int
	Endpoint string
	Body     string
}

func (e *WalletError) Error() string {
	return fmt.Sprintf("mobilepass: %s wallet returned HTTP %d for %s", e.Platform, e.Status, e.Endpoint)
}

type googleCredentials struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
}

func credentials(ctx context.Context) (googleCredentials, error) {
	c := From(ctx).Config.Google
	var result googleCredentials
	if (c.Key == "") == (c.KeyPath == "") {
		return result, fmt.Errorf("mobilepass: configure exactly one Google key or key path")
	}
	data := []byte(c.Key)
	if c.KeyPath != "" {
		var err error
		data, err = os.ReadFile(c.KeyPath)
		if err != nil {
			return result, err
		}
	} else if !strings.HasPrefix(strings.TrimSpace(c.Key), "{") {
		var err error
		data, err = base64.StdEncoding.DecodeString(c.Key)
		if err != nil {
			return result, err
		}
	}
	err := json.Unmarshal(data, &result)
	if err != nil {
		return result, err
	}
	if result.ClientEmail == "" || result.PrivateKey == "" {
		return result, fmt.Errorf("mobilepass: Google service account needs client_email and private_key")
	}
	return result, nil
}

func signGoogle(ctx context.Context, claims Payload) (string, error) {
	account, err := credentials(ctx)
	if err != nil {
		return "", err
	}
	block, _ := pem.Decode([]byte(account.PrivateKey))
	if block == nil {
		return "", fmt.Errorf("mobilepass: Google private key must be PEM")
	}
	var key *rsa.PrivateKey
	if block.Type == "RSA PRIVATE KEY" {
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	} else {
		var parsed any
		parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
		if err == nil {
			var ok bool
			key, ok = parsed.(*rsa.PrivateKey)
			if !ok {
				return "", fmt.Errorf("mobilepass: Google private key must be RSA")
			}
		}
	}
	if err != nil {
		return "", err
	}
	claims["iss"], claims["iat"] = account.ClientEmail, date.Now(ctx).Unix()
	data, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + base64.RawURLEncoding.EncodeToString(data)
	digest := sha256.Sum256([]byte(unsigned))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func googleAccessToken(ctx context.Context) (string, error) {
	s := From(ctx)
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	if s.accessToken != "" && date.Now(ctx).Before(s.tokenExpires) {
		return s.accessToken, nil
	}
	assertion, err := signGoogle(ctx, Payload{"scope": "https://www.googleapis.com/auth/wallet_object.issuer", "aud": "https://oauth2.googleapis.com/token", "exp": date.Now(ctx).Add(time.Hour).Unix()})
	if err != nil {
		return "", err
	}
	response, err := httpclient.Form(url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {assertion}}).Post(ctx, "https://oauth2.googleapis.com/token")
	if err != nil {
		return "", err
	}
	if err = response.EnsureSuccessful(); err != nil {
		return "", err
	}
	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	token, err = response.JSON[struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}]()
	if err != nil {
		return "", err
	}
	if token.AccessToken == "" {
		return "", fmt.Errorf("mobilepass: OAuth response has no access_token")
	}
	s.accessToken = token.AccessToken
	s.tokenExpires = date.Now(ctx).Add(time.Duration(max(0, token.ExpiresIn-30)) * time.Second)
	return token.AccessToken, nil
}

// GoogleRequest supports Class and Object resources, with insert-or-patch on conflict.
func GoogleRequest(ctx context.Context, method, resource, id string, payload Payload) (Payload, error) {
	token, err := googleAccessToken(ctx)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(From(ctx).Config.Google.APIBaseURL, "/") + "/" + url.PathEscape(resource)
	if method != "POST" && id != "" {
		endpoint += "/" + url.PathEscape(id)
	}
	if method == "GET" && id == "" {
		endpoint += "?issuerId=" + url.QueryEscape(From(ctx).Config.Google.IssuerID)
	}
	client := httpclient.Token(token).Retry(3, 200*time.Millisecond).RetryWhen(func(err error, _ int) bool {
		status, ok := err.(*httpclient.StatusError)
		return !ok || status.Response.Status >= 500
	})
	if payload != nil {
		client = client.JSON(payload)
	}
	response, err := client.Send(ctx, method, endpoint)
	if err != nil {
		var status *httpclient.StatusError
		if !errors.As(err, &status) {
			return nil, err
		}
		response = status.Response
	}
	if response.Status == 409 && method == "POST" {
		return GoogleRequest(ctx, "PATCH", resource, id, payload)
	}
	if !response.Successful() {
		return nil, &WalletError{Google, response.Status, endpoint, string(response.Body)}
	}
	if len(response.Body) == 0 {
		return Payload{}, nil
	}
	return response.JSON[Payload]()
}

type GoogleClass struct {
	Type    PassType
	Suffix  string
	Content Payload
}

func NewGoogleClass(kind PassType, suffix string) *GoogleClass {
	return &GoogleClass{Type: kind, Suffix: suffix, Content: Payload{}}
}
func (c *GoogleClass) Set(payload Payload) *GoogleClass {
	for k, v := range payload {
		c.Content[k] = v
	}
	return c
}
func (c *GoogleClass) Save(ctx context.Context) error {
	resource := googleResource(c.Type)
	if resource == "" || c.Suffix == "" || From(ctx).Config.Google.IssuerID == "" {
		return fmt.Errorf("%w: class needs a type, suffix and issuer", ErrInvalidPass)
	}
	id := qualified(From(ctx).Config.Google.IssuerID, c.Suffix)
	c.Content["id"], c.Content["reviewStatus"] = id, "UNDER_REVIEW"
	for _, key := range map[PassType][]string{EventTicket: {"eventName"}, Coupon: {"title", "provider", "redemptionChannel"}, StoreCard: {"programName"}}[c.Type] {
		if c.Content[key] == nil || c.Content[key] == "" {
			return fmt.Errorf("%w: %s is required", ErrInvalidPass, key)
		}
	}
	_, err := GoogleRequest(ctx, "POST", resource+"Class", id, c.Content)
	return err
}
func (c *GoogleClass) Retire(ctx context.Context) error {
	_, err := GoogleRequest(ctx, "PATCH", googleResource(c.Type)+"Class", qualified(From(ctx).Config.Google.IssuerID, c.Suffix), Payload{"reviewStatus": "REJECTED"})
	return err
}
func FindGoogleClass(ctx context.Context, kind PassType, suffix string) (*GoogleClass, error) {
	payload, err := GoogleRequest(ctx, "GET", googleResource(kind)+"Class", qualified(From(ctx).Config.Google.IssuerID, suffix), nil)
	return &GoogleClass{kind, suffix, payload}, err
}
func GoogleClasses(ctx context.Context, kind PassType) ([]GoogleClass, error) {
	payload, err := GoogleRequest(ctx, "GET", googleResource(kind)+"Class", "", nil)
	if err != nil {
		return nil, err
	}
	resources, err := jsonFields(payload["resources"])
	if err != nil {
		return nil, err
	}
	classes := make([]GoogleClass, 0, len(resources))
	for _, resource := range resources {
		id, _ := resource["id"].(string)
		_, suffix, _ := strings.Cut(id, ".")
		classes = append(classes, GoogleClass{kind, suffix, resource})
	}
	return classes, nil
}
