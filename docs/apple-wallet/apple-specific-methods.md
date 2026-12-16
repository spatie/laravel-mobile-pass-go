---
title: Apple-specific methods
weight: 2
---

A handful of Apple-only customizations on top of the essentials covered in [Generating your first pass](../basic-usage/generating-your-first-pass). Use the platform's native keys with `Set`.

## Colors

Background color is covered in [Adding images](../basic-usage/adding-images). For foreground and label colors, pass Apple RGB strings:

```go
builder.Set(mobilepass.Payload{
    "foregroundColor": "rgb(255,255,255)",
    "labelColor": "rgb(167,199,231)",
})
```

Both are optional. Apple picks defaults if you skip them.

## Download name

The default filename is `pass.pkpass`. Call `Named("Beatles-Shea-Ticket")` for a friendlier name. The response strips path components and adds `.pkpass` if needed.

## Total price

Record a monetary value through `semantics.totalPrice`, so Apple can surface it consistently in Wallet and Mail previews:

```go
builder.Set(mobilepass.Payload{
    "semantics": mobilepass.Payload{
        "totalPrice": mobilepass.Payload{"amount": "49.50", "currencyCode": "USD"},
    },
})
```

`Set` replaces a nested map. Include any other semantic tags you need in the same map.

## Sharing

Wallet shows a Share button on the back of every pass by default. Hide it with:

```go
builder.Set(mobilepass.Payload{"sharingProhibited": true})
```
