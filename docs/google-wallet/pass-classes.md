---
title: Pass classes
weight: 1
---

Google Wallet splits a pass into two pieces: a Class and an Object. The Class is a shared template for an event, loyalty program or flight. The Object is one pass for one user, built on top of a Class.

Think of a Beatles concert. Declare the "Beatles at Shea Stadium on August 15" Class once. Every ticket sold is an Object pointing at it. Apple has no equivalent. Every Apple pass stands on its own.

## Declaring a Class

Create a Class with a type and unique suffix, set its native fields, then save:

```go
class := mobilepass.NewGoogleClass(mobilepass.EventTicket, "beatles-shea-1965").
    Set(mobilepass.Payload{
        "issuerName": "Fab Four Promotions",
        "eventName": mobilepass.Localized("The Beatles | Live at Shea", "en-US"),
        "venue": mobilepass.Payload{
            "name": mobilepass.Localized("Shea Stadium", "en-US"),
            "address": mobilepass.Localized("126th Street & Roosevelt Avenue, Flushing, NY", "en-US"),
        },
        "dateTime": mobilepass.Payload{"start": "2026-08-15T20:00:00-04:00"},
        "logo": mobilepass.GoogleImage("https://example.com/beatles-logo.png"),
        "heroImage": mobilepass.GoogleImage("https://example.com/beatles-hero.png"),
        "hexBackgroundColor": "#1a1a1a",
        "callbackOptions": mobilepass.Payload{"url": "https://tickets.example.com/passkit/v1/google/callbacks"},
    })
err := class.Save(ctx)
```

The suffix is what you reference when issuing tickets. The full ID is `{issuer-id}.{suffix}`, which the package stitches together. Classes live on Google's servers, not in your database. Creation uses POST and falls back to PATCH when the ID already exists.

## Fetching classes back

Look up a Class by suffix or list Classes of one type:

```go
class, err := mobilepass.FindGoogleClass(ctx, mobilepass.EventTicket, "beatles-shea-1965")
classes, err := mobilepass.GoogleClasses(ctx, mobilepass.EventTicket)
```

Fields from Google are available in `class.Content`. `GoogleClasses` returns the current response page. For issuers with more results, use `GoogleRequest` or your own action with Google's pagination API.

## Adding locations, links, and modules

Native payloads expose the same shared building blocks as PHP's class helpers:

```go
class.Set(mobilepass.Payload{
    "locations": []mobilepass.Payload{{"latitude": 40.7569, "longitude": -73.8458}},
    "linksModuleData": mobilepass.Payload{"uris": []mobilepass.Payload{
        {"uri": "https://fabfour.example.com", "description": "Official site"},
        {"uri": "tel:+15551234567"},
    }},
    "textModulesData": []mobilepass.Payload{{"id": "doors", "header": "Doors", "body": "Doors open at 18:30"}},
    "imageModulesData": []mobilepass.Payload{{
        "id": "seating",
        "mainImage": mobilepass.GoogleImage("https://example.com/seating-chart.png"),
    }},
})
```

Each array can contain more entries. Follow Google's per-type schema for supported modules. Reading the Class back preserves its native payload.

## Retiring a class

Google has no hard delete for Classes. `Retire` patches `reviewStatus` to `REJECTED`, matching the PHP package:

```go
err := class.Retire(ctx)
```

## Available Class builders

`NewGoogleClass` accepts `EventTicket`, `BoardingPass`, `StoreCard`, `Coupon` and `Generic`, mapped to Google's event ticket, flight, loyalty, offer and generic resource types.

See [Object methods](object-methods) for per-user passes.
