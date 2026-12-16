---
title: Boarding pass
weight: 2
---

Boarding passes cover flights, trains, buses, and boats. Apple uses one `boardingPass` payload with a transit type. Google boarding passes are flight-specific.

## Apple

```go
pass, err := mobilepass.NewApple(mobilepass.BoardingPass).
    Serial("TICKET-123").
    Set(mobilepass.Payload{
        "organizationName": "Etihad",
        "description": "Etihad flight EY066 boarding pass",
        "boardingPass": mobilepass.Payload{"transitType": "PKTransitTypeAir"},
        "semantics": mobilepass.Payload{
            "departureAirportCode": "AUH",
            "destinationAirportCode": "LHR",
            "passengerName": mobilepass.Payload{"givenName": "Paul", "familyName": "McCartney"},
            "seats": []mobilepass.Payload{{"number": "12A"}},
        },
    }).
    Field("departure", "AUH", mobilepass.Payload{"label": "Abu Dhabi"}).
    Field("destination", "LHR", mobilepass.Payload{"label": "London"}).Save(ctx)
```

For trains, use `PKTransitTypeTrain` with semantic keys such as `carNumber`, `departurePlatform`, `departureStationName`, `destinationPlatform` and `destinationStationName`. Buses and boats use `PKTransitTypeBus` and `PKTransitTypeBoat`. `PKTransitTypeGeneric` covers other transit.

A seat may carry `description`, `identifier`, `number`, `row`, `section`, `type`, `aisle`, `level` and `sectionColor`. All are optional. Include more maps in `seats` for multiple seats.

General transit semantics also include `boardingZone`, `ticketFareClass`, `membershipProgramStatus`, departure and destination city names and time zones, international-document verification, security programs and lounge place IDs. Airline passes add `passengerAirlineSSRs`, `passengerInformationSSRs`, `passengerServiceSSRs` and `passengerCapabilities`. Use the exact keys and values in [Apple's semantic-tag reference](https://developer.apple.com/documentation/walletpasses/semantictags).

## Google

Declare the Class once per flight, then create an Object per passenger:

```go
err := mobilepass.NewGoogleClass(mobilepass.BoardingPass, "lh123-2026-04-20").
    Set(mobilepass.Payload{
        "issuerName": "Lufthansa",
        "flightHeader": mobilepass.Payload{
            "carrier": mobilepass.Payload{"carrierIataCode": "LH"},
            "flightNumber": "123",
        },
        "origin": mobilepass.Payload{"airportIataCode": "FRA"},
        "destination": mobilepass.Payload{"airportIataCode": "JFK"},
        "localScheduledDepartureDateTime": "2026-04-20T14:30:00",
        "logo": mobilepass.GoogleImage("https://cdn.example.com/lh-logo.png"),
    }).Save(ctx)
if err != nil {
    return err
}
pass, err := mobilepass.NewGoogle(mobilepass.BoardingPass, "lh123-2026-04-20").
    Set(mobilepass.Payload{
        "passengerName": "Paul McCartney",
        "boardingAndSeatingInfo": mobilepass.Payload{"seatNumber": "12A"},
        "reservationInfo": mobilepass.Payload{"confirmationCode": "ABC123"},
    }).Save(ctx)
```
