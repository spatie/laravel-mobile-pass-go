---
title: Events
weight: 5
---

The package dispatches Laravel events during the pass lifecycle so your app can react without replacing action functions.

## MobilePassAdded

`mobilepass.MobilePassAdded` fires when a user adds a pass:

- Apple, once per new device/pass registration. Registering the same pair again doesn't re-fire it.
- Google, when a verified `save` callback arrives.

The event carries the model in `Pass`. Read `Pass.Platform` to branch on the platform.

```go
func TrackPassInstalls(ctx context.Context, e mobilepass.MobilePassAdded) error {
    slog.InfoContext(ctx, "Wallet pass installed", "pass_id", e.Pass.ID)
    return nil
}
```

## MobilePassRemoved

`mobilepass.MobilePassRemoved` fires when Apple deletes a registration or Google sends a verified `del` callback. It carries the same `Pass` field.

An Apple pass may still be installed on other devices. Don't treat one removal as proof that all devices have removed it. Use `IsCurrentlyInWallet` if that matters.

## AppleMobilePassLogsReceived

Apple posts error logs to `/passkit/v1/log`. `AppleMobilePassLogsReceived.Logs` contains the submitted string slice:

```go
func ForwardWalletLogs(ctx context.Context, e mobilepass.AppleMobilePassLogsReceived) error {
    for _, line := range e.Logs {
        slog.InfoContext(ctx, line)
    }
    return nil
}
```

Malformed JSON or a non-string log entry returns 400. A missing `logs` key dispatches an empty slice. Google has no equivalent log callback.

## PassPersonalized

`PassPersonalized` fires after successful [personalization](../apple-wallet/pass-personalization), carrying `Pass` and `SubmittedInfo`. Use it for account creation, CRM sync or onboarding. Wallet can retry, so listeners must be idempotent.

## Registering listeners

Register listeners explicitly in your application's `laravel.Options`:

```go
Listeners: []laravel.Listener{
    laravel.Listen(TrackPassInstalls),
    laravel.Listen(ForwardWalletLogs),
},
```

There is no directory-based auto-discovery. Laravel runs normal listeners after commit and skips them for rolled-back transactions.

## Checking whether a pass is currently in the wallet

```go
installed, err := pass.IsCurrentlyInWallet(ctx)
```

For Apple, at least one active registration means installed. For Google, the latest save/remove event determines the answer. These checks depend on device callbacks, which aren't guaranteed to arrive immediately.

## Querying the underlying history

Query the configured stores for embedded records:

```go
events, err := mobilepass.From(ctx).Config.Models.GoogleEvents.All(ctx,
    db.Values{"mobile_pass_id": pass.ID})
registrations, err := mobilepass.From(ctx).Config.Models.Registrations.All(ctx,
    db.Values{"mobile_pass_id": pass.ID})
```

Google rows store `save` or `remove`, a receive time and the raw verified payload. Apple registrations hold device IDs, pass type IDs and current device associations. Use `model.Query` with your custom type for more filters and eager loading.
