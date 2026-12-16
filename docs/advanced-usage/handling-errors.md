---
title: Handling errors
weight: 1
---

Operations return errors so you can recover from common failures without parsing their messages. Use Go's `errors.Is` and `errors.As`.

## Validation errors

Builders check their required identity fields and workflow constraints before issuing a pass. Invalid data wraps `ErrInvalidPass`:

```go
pass, err := mobilepass.NewApple(mobilepass.EventTicket).Save(ctx)
if errors.Is(err, mobilepass.ErrInvalidPass) {
    // Supply a description before retrying.
}
```

The package does not validate every optional field in Apple's or Google's schemas. Native payload keys must follow the platform's reference. Errors returned by fluent field or barcode composition surface at `Data`, `Save` or `Generate`.

## Configuration errors

Invalid HTTPS hosts, invalid route prefixes or missing application keys for per-pass tokens fail package registration. Route prefixes must start with `/` and end with `/v1`. Missing or conflicting signing credentials fail when used. Set exactly one of each inline credential and file path. Don't put private keys or passwords in logs.

## Platform mismatches

Calling an Apple-only operation on Google returns `ErrPlatform`. This includes `UpdateField`, pass generation and attachments. Google passes use the Object payload and a hosted save URL.

## Download errors

The Apple endpoint returns 403 for an invalid or expired signed URL and 404 for a Google pass. A signed URL grants access to the pass, so authorize before exposing one.

## Google Wallet request failures

`WalletError` exposes the platform, HTTP status, response body and endpoint:

```go
var wallet *mobilepass.WalletError
if errors.As(err, &wallet) {
    slog.ErrorContext(ctx, "Wallet rejected request", "platform", wallet.Platform, "status", wallet.Status)
}
```

`Body` contains the provider's response, which may contain sensitive data. Inspect it carefully before logging. Creation conflicts trigger PATCH. Server errors and transport failures are retried up to three attempts by the Wallet request client. Other rejections return immediately. OAuth failures use Laravel's HTTP-client errors.

## Apple Wallet request failures

APNs non-2xx responses also return `WalletError`, except 410, which removes the stale registration. Network and TLS failures return the underlying error. Queued updates follow the job's retry policy.

## Certificate signing failures

Pass generation wraps errors from PKCS12 decoding and CMS signing. Check the certificate source, password and WWDR chain. These are Go errors, not PHP/OpenSSL exceptions.

## Missing image files

Apple image files are read when generating the bundle. Missing files wrap the filesystem error, so `errors.Is(err, fs.ErrNotExist)` works. Remote-image failures come from Laravel's HTTP client. Google images must be public URLs and Google fetches them itself.
