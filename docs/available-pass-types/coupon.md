---
title: Coupon
weight: 4
---

Coupons cover discount codes and limited-time offers. Apple calls them coupons, Google calls them offers.

## Apple

```go
pass, err := mobilepass.NewApple(mobilepass.Coupon).
    Serial("COUPON-SUMMER25").
    Set(mobilepass.Payload{
        "organizationName": "Spatie Store",
        "description": "20% off everything this summer",
    }).
    Field("offer", "20%", mobilepass.Payload{"label": "Save"}).
    Field("expires", "2026-08-31", nil, "secondaryFields").Save(ctx)
```

## Google

Declare the Class once per offer, then create an Object per redeemer:

```go
err := mobilepass.NewGoogleClass(mobilepass.Coupon, "summer-2026-20off").
    Set(mobilepass.Payload{
        "issuerName": "Spatie Store",
        "title": "Save 20% this summer",
        "provider": "Spatie",
        "redemptionChannel": "ONLINE",
        "finePrint": "One use per customer. Expires 2026-08-31.",
        "logo": mobilepass.GoogleImage("https://cdn.example.com/spatie-logo.png"),
    }).Save(ctx)
if err != nil {
    return err
}
pass, err := mobilepass.NewGoogle(mobilepass.Coupon, "summer-2026-20off").
    Barcode("QR_CODE", "DAN20SUMMER").Save(ctx)
```
