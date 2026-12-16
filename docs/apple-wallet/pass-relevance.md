---
title: Pass relevance
weight: 3
---

Apple Wallet can surface a pass on the lock screen at the right moment. A boarding pass appears before a flight, a loyalty card when the user walks into a shop, a concert ticket as the doors open. A date, locations or both drive this relevance.

Relevance is Apple-only. Google handles it from the Class data you provide. See Apple's [Location and Time Relevance](https://developer.apple.com/library/archive/documentation/UserExperience/Conceptual/PassKit_PG/Creating.html#//apple_ref/doc/uid/TP40012195-CH4-SW5) reference.

## A relevant date

Set an RFC3339 date string. Wallet chooses when to surface it around that moment:

```go
builder.Set(mobilepass.Payload{"relevantDate": "2026-08-15T20:00:00-04:00"})
```

## Multiple relevance windows

Apple deprecated the single date in favour of `relevantDates`, an array available since iOS 18, iPadOS 18 and watchOS 11. Add moments or explicit intervals:

```go
builder.Set(mobilepass.Payload{
    "relevantDates": []mobilepass.Payload{
        {"date": "2026-08-15T20:00:00-04:00"},
        mobilepass.RelevantInterval(start, end),
    },
})
```

`RelevantInterval` takes two `time.Time` values. If no explicit `relevantDate` exists, the builder also writes the first window's date or start time there for older devices. Modern Wallet reads the array and ignores the legacy date, so the two keys aren't additive.

## Locations

Attach physical locations to bring the pass forward when the user is nearby:

```go
builder.Set(mobilepass.Payload{
    "locations": []mobilepass.Payload{
        {"latitude": 40.7559, "longitude": -73.8456, "relevantText": "Welcome to Shea Stadium"},
        {"latitude": 40.7580, "longitude": -73.9855},
    },
})
```

Altitude and `relevantText` are optional. Apple allows up to ten locations.

## Tuning the radius

Set `maxDistance` in metres. Pick a larger radius for an airport, a tighter one for a coffee shop:

```go
builder.Set(mobilepass.Payload{"maxDistance": 500})
```

## Beacons

Locations use GPS. For indoor precision, attach iBeacons. Wallet surfaces the pass when it detects a matching Bluetooth identifier:

```go
builder.Set(mobilepass.Payload{
    "beacons": []mobilepass.Payload{{
        "proximityUUID": "f7826da6-4fa2-4e98-8024-bc5b71e0893e",
        "major": 12,
        "minor": 3,
        "relevantText": "Welcome to the flagship store",
    }},
})
```

Apple allows up to ten beacons. Omitting `major` and `minor` matches every beacon broadcasting that UUID. The most specific match supplies the relevant text.

## Combining them

Relevance is strongest when a date and location agree. A concert ticket with the showtime and stadium coordinates can surface on the way to the venue and drop out again after the event.
