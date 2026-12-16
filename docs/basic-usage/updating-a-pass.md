---
title: Updating a pass
weight: 5
---

A pass on someone's phone isn't frozen. Seat assignments shift, gates change, loyalty balances tick up, coupons get extended. Push those changes through the `MobilePass` model and the package handles the platform-specific mechanics for you.

You can watch this in the original PHP package's [demo](https://mobile-pass-demo.spatie.be). Install a pass on your iPhone, hit "simulate change", and Wallet pulls the new version.

## Apple

Use `UpdateField` on the model. It replaces the value for the given key and saves in one call:

```go
err := pass.UpdateField(ctx, "seat", "13A")
```

It updates every zone where the key appears, including classic and poster zones. The package notifies Apple through APNs, Apple pings the device, and the device fetches the new version from your server.

To display a notification when the value changes, pass Apple's native `changeMessage` format:

```go
err := pass.UpdateField(ctx, "seat", "13A", mobilepass.Payload{
    "changeMessage": "Your seat was changed to %@",
})
```

Apple replaces `%@` with the new field value. The message stays on the field for future changes until you overwrite it. Unlike the PHP convenience setter, the Go payload does not translate `:value`.

To change several fields and save once, use `Hydrate(pass)`, call `Field` for each zone, then `Save(ctx)`. `Field` replaces a matching key within that zone, so pass any options you want to keep.

## Google

Google passes don't use `UpdateField`. Change native keys in the Object payload and save:

```go
pass, err := mobilepass.Find(ctx, id)
if err != nil {
    return err
}
payload := pass.Content.V["googleObjectPayload"].(map[string]any)
payload["ticketHolderName"] = "John Winston Lennon"
return pass.Save(ctx)
```

The package patches the Object on Google's Wallet REST API. Google fans the update out to every device the pass lives on.

Ordinary `model.Save(ctx, &pass)` also pushes updates when its type matches the model configured in `Models.Passes`. The listener runs after commit, so rolled-back writes don't send wallet updates. Query-level bulk updates skip model events. Call `Notify(ctx)` yourself after those writes, or use individual model saves.

## Running update pushes asynchronously

By default, notifications run synchronously and return errors to the caller. Set a queue connection to dispatch `PushPassUpdate` instead:

```bash
MOBILE_PASS_QUEUE_CONNECTION=redis
MOBILE_PASS_QUEUE_NAME=wallet
```

The web request returns after dispatch, and your application's queue worker handles the push. Configure retries and failures using Laravel Go's queue settings.

To replace the job, set both its factory and concrete type:

```go
c.Job = func(id string) any { return jobs.UpdateWallet{PassID: id} }
c.JobTypes = []any{jobs.UpdateWallet{}}
```

The job should load the pass with `Find` and call `Notify`. If it changes the model itself, use `event.Muted(ctx)` for that write to avoid queuing another copy of itself.

## Customising the update action

For logging, audit trails or a different transport, replace `Actions.NotifyApple` or `Actions.NotifyGoogle`. See [Customizing actions](../advanced-usage/customizing-actions).
