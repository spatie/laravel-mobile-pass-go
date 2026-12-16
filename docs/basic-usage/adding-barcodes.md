---
title: Adding barcodes
weight: 4
---

Barcodes are the scannable bit of a pass: a QR code at a festival gate, a PDF417 on a boarding pass, an Aztec for a bus ticket. Pick the format your scanners expect.

The Go API accepts the platform's native format string instead of PHP's shared `BarcodeType` enum.

## Apple

Every Apple builder accepts a barcode through `Barcode`. Pass the format and encoded value:

```go
builder := mobilepass.NewApple(mobilepass.EventTicket).
    Serial("BTL-SHEA-0042").
    Set(mobilepass.Payload{"description": "The Beatles at Shea Stadium"}).
    Barcode("PKBarcodeFormatQR", "TICKET-12345", "Show this at the gate")
```

The optional third argument is the human-readable fallback rendered under the code.

Each call appends to the ordered `barcodes` list. Wallet renders the first format the device supports, so you can offer a preferred format with a fallback behind it:

```go
builder.Barcode("PKBarcodeFormatPDF417", "TICKET-12345").
    Barcode("PKBarcodeFormatQR", "TICKET-12345")
```

The deprecated singular `barcode` key gets the last entry for older devices. To replace the list instead of appending, use `Set` with native `barcode` and `barcodes` values.

Apple format strings include `PKBarcodeFormatQR`, `PKBarcodeFormatPDF417`, `PKBarcodeFormatAztec` and `PKBarcodeFormatCode128`. Check Apple's current documentation before using other formats on your target devices.

## Google

Every Google builder accepts the same call shape with Google's format names:

```go
builder := mobilepass.NewGoogle(mobilepass.EventTicket, "beatles-shea-1965").
    Barcode("QR_CODE", "TICKET-12345")
```

Google supports one barcode per Object. Another call replaces it. Formats include `QR_CODE`, `PDF_417`, `AZTEC`, `CODE_128`, `CODE_39`, `CODABAR` and `EAN_13`. Don't assume a format supported by Google is supported by Apple too.
