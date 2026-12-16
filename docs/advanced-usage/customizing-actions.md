---
title: Customizing actions
weight: 2
---

The core behaviour is split across action functions, registered in typed config. Swap any of them independently. To run code before notifying Apple, wrap the default function:

```go
mobilepass.New(func(c *mobilepass.Config) {
    c.Actions.NotifyApple = func(ctx context.Context, pass *mobilepass.MobilePass) error {
        slog.InfoContext(ctx, "Updating wallet pass", "pass_id", pass.ID)
        return mobilepass.NotifyApple(ctx, pass)
    }
})
```

Call the exported default rather than the configured callback to avoid recursion. Callback configuration belongs to one application, so separate apps don't share replacements.

## Available actions

### register_device

`Actions.RegisterDevice` defaults to `RegisterDevice`. It creates a device registration, refreshes the push token, and fires `MobilePassAdded` once per new device/pass pair. It returns whether the registration was new and an error.

### unregister_device

`Actions.UnregisterDevice` defaults to `UnregisterDevice`. It deletes a matching registration and fires `MobilePassRemoved`. Unregistering a missing registration succeeds without another event.

### notify_apple_of_pass_update

`Actions.NotifyApple` defaults to `NotifyApple`. It sends HTTP/2 APNs pushes using the pass certificate for mutual TLS. Devices then fetch the latest bundle. A 410 response removes the stale registration. Other rejected responses return `WalletError`.

### notify_google_of_pass_update

`Actions.NotifyGoogle` defaults to `NotifyGoogle`. It PATCHes the Object's current payload to Google. Google then distributes it to users' devices.

### personalize

`Actions.Personalize` defaults to `Personalize`. It signs the token, stores enrollment data and fires `PassPersonalized`. Replace it to validate submissions or change persistence.

### handle_google_callback

`Actions.HandleGoogleCallback` defaults to `HandleGoogleCallback`. The route verifies ECv2SigningOnly before invoking it. It resolves `objectId`, stores a `GoogleEvent`, then fires `MobilePassAdded` for `save` or `MobilePassRemoved` for `del`. Unknown passes and event types are ignored.

`VerifyGoogleCallback` is available for other trusted entry points. Calling `HandleGoogleCallback` directly does not verify signatures. Never pass it unverified external input.

## Which action to override

For side effects, listen to [events](events). They don't couple your code to action internals. Override an action when you need a different persistence shape, transport, validation or rejection policy.

For reusable pass defaults, register a named builder callback:

```go
c.Builders["conference_badge"] = func(ctx context.Context, p *mobilepass.MobilePass) error {
    p.Content.V["organizationName"] = "Spatie Conference"
    return nil
}
```

Select it with `builder.Using("conference_badge")`. Its name persists on the model. The callback runs before validation for new passes and later generation, so keep it deterministic and preserve user-specific fields.
