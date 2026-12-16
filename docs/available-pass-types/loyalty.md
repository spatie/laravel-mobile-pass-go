---
title: Loyalty card
weight: 5
---

Loyalty cards cover membership programs, frequent-buyer cards, and stamp cards. Apple calls this a store card, Google calls it a loyalty pass.

## Apple

```go
pass, err := mobilepass.NewApple(mobilepass.StoreCard).
    Serial("CARD-USER-7842").
    Set(mobilepass.Payload{
        "organizationName": "Spatie Rewards",
        "description": "Spatie Rewards member card",
    }).
    Field("balance", "1,250", mobilepass.Payload{"label": "Points"}).
    Field("member", "Ringo Starr", nil, "secondaryFields").
    Field("tier", "Gold", nil, "secondaryFields").Save(ctx)
```

## Google

Declare the Class once per program, then create an Object per member:

```go
err := mobilepass.NewGoogleClass(mobilepass.StoreCard, "spatie-rewards").
    Set(mobilepass.Payload{
        "issuerName": "Spatie",
        "programName": "Spatie Rewards",
        "programLogo": mobilepass.GoogleImage("https://cdn.example.com/spatie-logo.png"),
        "accountNameLabel": "Member",
        "accountIdLabel": "Member ID",
        "hexBackgroundColor": "#1d72b8",
    }).Save(ctx)
if err != nil {
    return err
}
pass, err := mobilepass.NewGoogle(mobilepass.StoreCard, "spatie-rewards").
    Set(mobilepass.Payload{
        "accountId": "USER-7842",
        "accountName": "Ringo Starr",
        "loyaltyPoints": mobilepass.Payload{
            "label": "Points",
            "balance": mobilepass.Payload{"string": "1,250"},
        },
    }).Save(ctx)
```

### Hero images

A hero image is the banner across the front of the card. Set a default `heroImage` on the Class and override it per member on the Object. When an Object has none, Google falls back to the Class's image. Use `GoogleImage("https://...")` for either payload.

The background color belongs on the Class. Google doesn't support a per-member background color on loyalty Objects.

### Labels and a second value on the card face

`loyaltyPoints.label` sets the caption above the balance. Set `secondaryLoyaltyPoints` to render a second label/value pair next to it. `accountName` appears in the details section below the card instead.

```go
builder.Set(mobilepass.Payload{
    "secondaryLoyaltyPoints": mobilepass.Payload{
        "label": "Tier",
        "balance": mobilepass.Payload{"string": "Gold"},
    },
})
```
