---
title: Object methods
weight: 2
---

A Google Object holds the parts of a pass specific to one user. Shared visuals, event name and venue live on the [Class](pass-classes), except for Google's generic-card fields that belong on the Object.

## Referencing the Class

Every Object must point at a Class. Supply the suffix when constructing it:

```go
builder := mobilepass.NewGoogle(mobilepass.EventTicket, "beatles-shea-1965").
    Set(mobilepass.Payload{
        "ticketHolderName": "John Lennon",
        "seatInfo": mobilepass.Payload{
            "section": mobilepass.Localized("Floor A", "en-US"),
            "row": mobilepass.Localized("12", "en-US"),
            "seat": mobilepass.Localized("24", "en-US"),
        },
    })
pass, err := builder.Save(ctx)
```

An empty suffix returns `ErrInvalidPass`. `Save` inserts the Object remotely, patching on an ID conflict, and persists the `MobilePass` locally. No distributed transaction can roll back Google if the local insert fails. Retrying with the same explicit serial patches the same remote Object.

## Hero images

Set `heroImage` for one pass:

```go
builder.Set(mobilepass.Payload{
    "heroImage": mobilepass.GoogleImage("https://cdn.example.com/members/7842.jpg"),
})
```

Event tickets, boarding passes, loyalty cards and offers fall back to the Class's hero image. Generic passes have no Class-level hero image. The URL must be public HTTPS, like every [Google image](hosting-images).

## Object IDs

The package generates a UUID by default. To line an Object up with your database, supply a suffix:

```go
builder.Serial("ticket-42")
```

The issuer prefix is added once, so a fully qualified ID for the configured issuer also works. `Data(ctx)` compiles the native payload without issuing it. `Set` supports other native Object fields, including state, valid-time intervals, text modules and links.
