---
title: Testing your passes
weight: 7
---

Testing happens on two layers. In your suite, fake the platform APIs and assert payloads and workflows. For manual testing, see the pass render in a real wallet app.

## In your test suite

`mobilepass_test.go` demonstrates SQLite persistence, signature verification, callback authentication, custom models and queued jobs. Use `laraveltest.New` with `mobilepass.New()` in its package list and `laraveltest.RefreshDatabase`.

### Apple

Fake APNs before updates. Use a throwaway signing certificate for bundle tests:

```go
http := httpclienttest.New(client).PreventStrayRequests().
    Respond("https://api.push.apple.com/*", httpclienttest.JSON(mobilepass.Payload{}))

err := pass.UpdateField(client.Context(), "seat", "13A")
if err != nil {
    t.Fatal(err)
}
http.AssertSent(func(r *httpclienttest.Request) bool {
    return strings.HasPrefix(r.URL, "https://api.push.apple.com/")
})
```

APNs is only called when a device is registered. For generation, parse with `ReadPKPass`, inspect ZIP entries and independently verify manifest hashes and CMS signatures as the package tests do.

### Google

Fake OAuth as well as Wallet requests. The package still signs assertions locally with your test service-account key:

```go
http := httpclienttest.New(client).PreventStrayRequests().
    Respond("https://oauth2.googleapis.com/token", httpclienttest.JSON(mobilepass.Payload{
        "access_token": "test-token", "expires_in": 3600,
    })).
    Respond("https://walletobjects.googleapis.com/*", httpclienttest.JSON(mobilepass.Payload{}))
```

For save/remove callbacks, generate P-256 root and intermediate keys, fake Google's root-key endpoint and sign both ECv2SigningOnly layers. Post through the real callback route. The package test also rejects wrong-recipient and forged signatures.

## Manually verifying a pass renders

No mocked test replaces seeing a pass on a device.

### Apple (with an iPhone)

Build a pass with your real certificate and open its `AddToWalletURL` result in Safari. Add it to Wallet, confirm the device registration reaches your app, then update a field and check that the new value arrives.

### Google (without an Android device)

Google Wallet has no full end-user web interface. You can use an Android Studio emulator with a Google Play system image, save in desktop Chrome and view on an Android device signed into the same account, or use a remote real-device service.

[wallet-lab-tools.web.app](https://wallet-lab-tools.web.app/) can approximate visuals from a save JWT. It doesn't replace a real Wallet render. Treat save JWTs as sensitive links.

Use `FindGoogleClass` for a schema-level round trip before testing on a device. This catches API rejections even when no phone is available.

## Integration testing against a real issuer

Use a separate staging issuer. The Wallet REST API has no dry-run mode, so real insert/get tests change that issuer's state. Don't point automated tests at production credentials.

The package's own suite never calls live wallet services. Run it with `go test -race ./...`.

## Queueing in tests

Fake the queue if you enabled asynchronous pushes:

```go
queued := queuetest.New(client)
err := pass.UpdateField(client.Context(), "seat", "13A")
if err != nil {
    t.Fatal(err)
}
queued.AssertPushed(func(j queuetest.Job[mobilepass.PushPassUpdate]) bool {
    return j.Job.PassID == pass.ID
})
```

Use `client.Attempt` to execute a job against faked wallet APIs and inspect its result. Keep `PreventStrayRequests` enabled so a missing fake can't contact Apple or Google.
