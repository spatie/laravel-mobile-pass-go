---
title: Generating your first pass
weight: 1
---

Say you're selling event tickets. After checkout, you want the user to tap a button and drop the ticket straight into their iPhone wallet. With this package, that takes a builder call and a response.

If you want to see finished passes first, the original PHP package's [live demo](https://mobile-pass-demo.spatie.be) generates every supported pass type, installs them on your iPhone, and lets you push live updates.

## Before you start

Grab credentials for the platforms you want to support. Each walkthrough lists the environment variables you need to set:

- [Getting credentials from Apple](../getting-credentials-from-apple)
- [Getting credentials from Google](../getting-credentials-from-google)

Examples use `ctx` in jobs and actions, and `r` in HTTP handlers. Both carry your Laravel application's scope. Import `github.com/spatie/laravel-mobile-pass-go` as `mobilepass`.

## Building a pass

Here's an Apple Wallet event ticket:

```go
pass, err := mobilepass.NewApple(mobilepass.EventTicket).
    Serial("BTL-SHEA-0042").
    Set(mobilepass.Payload{
        "organizationName": "Fab Four Promotions",
        "description": "The Beatles at Shea Stadium",
    }).
    Field("event", "Beatles Live at Shea", nil).
    Field("attendee", "John Lennon", mobilepass.Payload{"label": "Name"}).
    Field("seat", "Floor A, Row 12", nil).
    Save(r)
if err != nil {
    return web.Fail(err)
}
return pass.Response(r)
```

Those first arguments (`event`, `attendee`, `seat`) are identifiers you pick. Apple doesn't care what they say, they just have to be unique within the pass so you can refer back to them later when you update that field. The label defaults to the identifier, title-cased. Pass `label` when you want something different.

There are a few other zones a field can land in. `Field` drops it in the primary zone. Pass a zone as the fourth argument for finer control, such as `"secondaryFields"`. See [Field zones](../apple-wallet/field-zones).

Calling `Save` gives you back a `MobilePass` model. Nothing is written to disk. The whole pass lives as a row in `mobile_passes`. `Response(r)` serves the signed `.pkpass` file.

The user taps through, sees the pass preview in Apple Wallet, and taps Add. Apple then calls back to your app to register the device against the pass. The package saves the registration in `apple_mobile_pass_registrations`. That link is what lets you [push updates later](updating-a-pass).

## What about Google?

Android users live in Google Wallet, and the same package covers that. Google requires a Class, a shared template for a batch of passes, before you can issue individual tickets. Declare it [once per event](../google-wallet/pass-classes).

Once the Class exists, building a ticket for one attendee looks like this:

```go
pass, err := mobilepass.NewGoogle(mobilepass.EventTicket, "beatles-shea-1965").
    Serial("ticket-12345").
    Set(mobilepass.Payload{
        "ticketHolderName": "John Lennon",
        "seatInfo": mobilepass.Payload{
            "section": mobilepass.Localized("Floor A", "en-US"),
            "row": mobilepass.Localized("12", "en-US"),
            "seat": mobilepass.Localized("24", "en-US"),
        },
    }).
    Barcode("QR_CODE", "TICKET-12345").
    Save(r)
if err != nil {
    return web.Fail(err)
}
return pass.Response(r)
```

`Save` creates the Object on Google's servers and inserts a row in the same `mobile_passes` table. `Response` redirects to the Google Wallet save URL. The response follows the platform the pass was built for, not the user's browser.

## Associating a pass with a model

Saving stores the pass but doesn't automatically associate it with a user. To link it to an existing model, use a stable model type and its ID:

```go
err := pass.Associate(ctx, "users", strconv.FormatInt(user.ID, 10))
```

You can now retrieve it through `ForModel[mobilepass.MobilePass]("users", userID)`. See [Retrieving mobile passes](retrieving-mobile-passes) for platform and pass-type filters.
