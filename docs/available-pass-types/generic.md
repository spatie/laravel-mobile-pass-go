---
title: Generic
weight: 6
---

When none of the other pass types fit, generic is your escape hatch. It's useful for conference badges, access passes, identification cards, and anything else that doesn't look like a ticket, coupon, or loyalty card.

## Apple

```go
builder := mobilepass.NewApple(mobilepass.Generic).
    Serial("BADGE-042").
    Set(mobilepass.Payload{
        "organizationName": "Spatie Conference",
        "description": "Conference attendee badge",
    }).
    Field("name", "Ringo Starr", nil).
    Field("track", "All-access", nil, "secondaryFields")
```

Generic passes also support Apple's poster layout through a separate `posterGeneric` block. There is no toggle. Adding that block opts in. Keep filling regular fields as well for older devices, and set an artwork image for the full-bleed background:

```go
builder.Image("artwork", mobilepass.Image{X1: "public/images/artwork.png"}).
    Set(mobilepass.Payload{
        "posterGeneric": mobilepass.Payload{
            "headerFields": []mobilepass.Payload{{"key": "event", "label": "Event", "value": "Spatie Conference 2026"}},
            "primaryFields": []mobilepass.Payload{{"key": "track", "label": "Track", "value": "All-access"}},
        },
    })
pass, err := builder.Save(ctx)
```

Poster zones are `headerFields`, `primaryFields`, `footerFields` and `backFields`. Wallet only renders the first footer field. `UpdateField` keeps matching keys in both classic and poster zones in sync.

## Google

Declare the Class once per use case, then create an Object per person. Generic card title, header, subheader and logo belong on the Object:

```go
err := mobilepass.NewGoogleClass(mobilepass.Generic, "spatie-conference-badge").
    Set(mobilepass.Payload{"issuerName": "Spatie Conference"}).Save(ctx)
if err != nil {
    return err
}
pass, err := mobilepass.NewGoogle(mobilepass.Generic, "spatie-conference-badge").
    Set(mobilepass.Payload{
        "cardTitle": mobilepass.Localized("Spatie Conference 2026", "en-US"),
        "header": mobilepass.Localized("Ringo Starr", "en-US"),
        "subheader": mobilepass.Localized("Speaker", "en-US"),
        "logo": mobilepass.GoogleImage("https://cdn.example.com/conf-logo.png"),
    }).Save(ctx)
```
