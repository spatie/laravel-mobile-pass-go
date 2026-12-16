---
title: Event ticket
weight: 3
---

Event tickets cover concerts, festivals, sports events, conferences, and anything else where someone shows up at a specific time and place.

## Apple

```go
builder := mobilepass.NewApple(mobilepass.EventTicket).
    Serial("BTL-SHEA-0042").
    Set(mobilepass.Payload{
        "organizationName": "Fab Four Promotions",
        "description": "The Beatles at Shea Stadium",
    }).
    Field("event", "Beatles Live at Shea", nil).
    Field("section", "B12", nil, "secondaryFields").
    Field("seat", "Row 8, Seat 22", nil, "secondaryFields")
pass, err := builder.Save(ctx)
```

Opt into Apple's poster-style layout with `preferredStyleSchemes`, which renders `artwork` as a full-bleed background. Older devices fall back to the classic layout:

```go
builder.Image("artwork", mobilepass.Image{X1: "public/images/artwork.png"}).
    Set(mobilepass.Payload{
        "preferredStyleSchemes": []string{"posterEventTicket", "eventTicket"},
        "footerBackgroundColor": "rgb(100,44,0)",
        "suppressHeaderDarkening": true,
        "useAutomaticColors": true,
    })
```

Apple gates this layout behind an entitlement. Your pass needs NFC and approval for your team. Until then, Wallet keeps showing the classic layout. Check [Apple's Wallet documentation](https://developer.apple.com/documentation/walletpasses) for current requirements.

`footerBackgroundColor` colors the barcode footer. `suppressHeaderDarkening` turns off Wallet's header gradient. `useAutomaticColors` lets Wallet compute foreground and label colors from the artwork. These only affect poster layout.

Event tickets can also carry venue and event details through `semantics`:

```go
builder.Set(mobilepass.Payload{
    "relevantDate": "2026-08-19T18:00:00-04:00",
    "semantics": mobilepass.Payload{
        "venueName": "Amsterdam ArenA",
        "venueLocation": mobilepass.Payload{"latitude": 52.3143, "longitude": 4.9416},
        "eventName": "Beatles Live at Shea",
        "eventType": "PKEventTypeLivePerformance",
        "eventStartDate": "2026-08-19T18:00:00-04:00",
        "seats": []mobilepass.Payload{{"number": "22", "row": "8", "section": "B12"}},
    },
}).Image("venueMap", mobilepass.Image{X1: "public/images/venue-map.png"})
```

Venue tags include the name, room, region, phone number, entrance, gate and opening times. Event tags include admission level, attendee name, genre, duration, performer names, artist/album/playlist IDs, home and away team names, league and sport. Native payloads support the same tags as the PHP setters without a separate Go method per tag.

The event guide needs a relevant date to appear. Venue coordinates don't replace the separate relevance locations. See [Pass relevance](../apple-wallet/pass-relevance).

## Google

Declare the Class once per event, then create an Object per ticket:

```go
err := mobilepass.NewGoogleClass(mobilepass.EventTicket, "beatles-shea-1965").
    Set(mobilepass.Payload{
        "issuerName": "Fab Four Promotions",
        "eventName": mobilepass.Localized("Beatles Live at Shea", "en-US"),
        "venue": mobilepass.Payload{
            "name": mobilepass.Localized("Shea Stadium", "en-US"),
            "address": mobilepass.Localized("126th Street & Roosevelt Avenue, Flushing, NY", "en-US"),
        },
        "dateTime": mobilepass.Payload{"start": "2026-08-15T20:00:00-04:00"},
        "logo": mobilepass.GoogleImage("https://cdn.example.com/beatles-logo.png"),
    }).Save(ctx)
if err != nil {
    return err
}
pass, err := mobilepass.NewGoogle(mobilepass.EventTicket, "beatles-shea-1965").
    Set(mobilepass.Payload{
        "ticketHolderName": "John Lennon",
        "seatInfo": mobilepass.Payload{
            "section": mobilepass.Localized("B12", "en-US"),
            "row": mobilepass.Localized("8", "en-US"),
            "seat": mobilepass.Localized("22", "en-US"),
        },
    }).Barcode("QR_CODE", "BTL-SHEA-0042").Save(ctx)
```
