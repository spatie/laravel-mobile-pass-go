---
title: Pass personalization
weight: 7
---

Apple Wallet lets you collect customer information from the pass itself. A loyalty card can ask for an email address, a rewards pass for a postal code or phone number. This is called pass personalization.

Personalization is Apple-only and NFC-only. The package rejects personalization without an NFC payload when the builder compiles the pass.

## Setting up personalization

Tell the builder what description to show, which fields to ask for, and optionally a terms-and-conditions message:

```go
terms := "We'll use your email to send loyalty updates. You can unsubscribe anytime."
builder.Set(mobilepass.Payload{
    "nfc": mobilepass.Payload{
        "message": "Tap to earn points",
        "encryptionPublicKey": "your-public-key",
    },
}).Personalize("Complete your profile to unlock rewards", []string{
    "PKPersonalizationFieldName",
    "PKPersonalizationFieldEmailAddress",
}, &terms)
```

Other fields are `PKPersonalizationFieldPostalCode` and `PKPersonalizationFieldPhoneNumber`. Pass `nil` instead of `&terms` when no terms are needed. NFC and personalization can be configured in either order before saving.

## Personalization logo

Provide `personalizationLogo` like any other image:

```go
builder.Image("personalizationLogo", mobilepass.Image{
    X1: "resources/pass-images/personalization-logo@1x.png",
    X2: "resources/pass-images/personalization-logo@2x.png",
    X3: "resources/pass-images/personalization-logo@3x.png",
})
```

Only `X1` is required. `X2` and `X3` are optional.

## Handling the personalization endpoint

The package registers `/passkit/v1/passes/{passTypeId}/{passSerial}/personalize` automatically. It authenticates the pass, signs the submitted token, stores the information and marks enrollment complete. Later bundles omit `personalization.json` and the default personalization logo. A notification failure is logged and doesn't discard the successful enrollment.

## Listening for personalization

Listen for `PassPersonalized` to create an account, sync a CRM or send a welcome email:

```go
func CreateUserAccount(ctx context.Context, e mobilepass.PassPersonalized) error {
    name, _ := e.SubmittedInfo["fullName"].(string)
    email, _ := e.SubmittedInfo["emailAddress"].(string)
    return syncMember(ctx, e.Pass.ID, name, email)
}
```

`syncMember` is your application code. The submitted map passes through Apple's `requiredPersonalizationInfo` unchanged. Check the actual keys your requested fields produce. Wallet can retry enrollment, so keep your listener idempotent. Register it with `laravel.Listen(CreateUserAccount)` as described in [Events](../advanced-usage/events).

## Why you handle account creation

Apple's spec places account creation on your server. The package delivers the information and fires an event. Your listener decides whether to create an account, sync another system or update an existing user.
