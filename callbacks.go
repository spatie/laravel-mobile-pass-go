package mobilepass

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json/v2"
	"encoding/pem"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

const googleProtocol = "ECv2SigningOnly"

type googleRootKey struct {
	KeyValue        string `json:"keyValue"`
	ProtocolVersion string `json:"protocolVersion"`
	KeyExpiration   string `json:"keyExpiration"`
}
type signedGoogleCallback struct {
	ProtocolVersion        string `json:"protocolVersion"`
	Signature              string `json:"signature"`
	SignedMessage          string `json:"signedMessage"`
	IntermediateSigningKey struct {
		SignedKey  string   `json:"signedKey"`
		Signatures []string `json:"signatures"`
	} `json:"intermediateSigningKey"`
}

// VerifyGoogleCallback authenticates both signatures before returning callback claims.
func VerifyGoogleCallback(ctx context.Context, data []byte) (Payload, error) {
	var message signedGoogleCallback
	if err := json.Unmarshal(data, &message); err != nil {
		return nil, ErrUnauthorized
	}
	issuer := From(ctx).Config.Google.IssuerID
	if message.ProtocolVersion != googleProtocol || issuer == "" {
		return nil, ErrUnauthorized
	}
	roots, err := googleRootKeys(ctx)
	if err != nil {
		return nil, err
	}
	intermediate := message.IntermediateSigningKey
	verified := false
	for _, root := range roots {
		if root.ProtocolVersion != googleProtocol {
			continue
		}
		expires, err := strconv.ParseInt(root.KeyExpiration, 10, 64)
		if root.KeyExpiration != "" && (err != nil || expires <= date.Now(ctx).UnixMilli()) {
			continue
		}
		for _, signature := range intermediate.Signatures {
			if verifyECDSA(root.KeyValue, signature, googleSignedString("GooglePayPasses", googleProtocol, intermediate.SignedKey)) {
				verified = true
			}
		}
	}
	if !verified {
		return nil, ErrUnauthorized
	}
	var key struct {
		KeyValue      string `json:"keyValue"`
		KeyExpiration string `json:"keyExpiration"`
	}
	if err := json.Unmarshal([]byte(intermediate.SignedKey), &key); err != nil {
		return nil, ErrUnauthorized
	}
	expires, err := strconv.ParseInt(key.KeyExpiration, 10, 64)
	if err != nil || expires <= date.Now(ctx).UnixMilli() {
		return nil, ErrUnauthorized
	}
	if !verifyECDSA(key.KeyValue, message.Signature, googleSignedString("GooglePayPasses", issuer, googleProtocol, message.SignedMessage)) {
		return nil, ErrUnauthorized
	}
	var claims Payload
	if err := json.Unmarshal([]byte(message.SignedMessage), &claims); err != nil || claims == nil {
		return nil, ErrUnauthorized
	}
	return claims, nil
}

func googleSignedString(parts ...string) []byte {
	var output bytes.Buffer
	for _, part := range parts {
		binary.Write(&output, binary.LittleEndian, uint32(len(part)))
		output.WriteString(part)
	}
	return output.Bytes()
}
func verifyECDSA(publicKey, signature string, message []byte) bool {
	var der []byte
	if block, _ := pem.Decode([]byte(publicKey)); block != nil {
		der = block.Bytes
	} else {
		var err error
		der, err = base64.StdEncoding.DecodeString(publicKey)
		if err != nil {
			return false
		}
	}
	key, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return false
	}
	ec, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false
	}
	digest := sha256.Sum256(message)
	return ecdsa.VerifyASN1(ec, digest[:], sig)
}

func googleRootKeys(ctx context.Context) ([]googleRootKey, error) {
	s := From(ctx)
	s.rootMu.Lock()
	defer s.rootMu.Unlock()
	now := date.Now(ctx)
	if len(s.rootKeys) > 0 && now.Before(s.rootExpires) {
		return s.rootKeys, nil
	}
	response, err := httpclient.Timeout(5*time.Second).Get(ctx, "https://pay.google.com/gp/m/issuer/keys")
	if err != nil {
		return nil, err
	}
	if err = response.EnsureSuccessful(); err != nil {
		return nil, err
	}
	data, err := response.JSON[struct {
		Keys []googleRootKey `json:"keys"`
	}]()
	if err != nil {
		return nil, err
	}
	expiration := now.Add(30 * time.Minute)
	for _, key := range data.Keys {
		millis, err := strconv.ParseInt(key.KeyExpiration, 10, 64)
		if err == nil && millis > now.UnixMilli() {
			candidate := time.UnixMilli(millis).Add(-time.Minute)
			if candidate.Before(expiration) {
				expiration = candidate
			}
		}
	}
	s.rootKeys, s.rootExpires = data.Keys, expiration
	return data.Keys, nil
}
