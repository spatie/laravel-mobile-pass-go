---
title: Attaching Wi-Fi credentials
weight: 5
---

There are two ways to ship Wi-Fi credentials on an Apple pass. Pick the one that matches how users should join.

- The `wifiAccess` semantic tag exposes a "Join Wi-Fi network" button inside the pass holder's Wallet when the pass is relevant. Apple-only, with narrower pass-type support.
- A Wi-Fi QR code lets anyone scan the pass with a phone camera. Works cross-platform without relevance or an entitlement.

## Option 1: the wifiAccess semantic tag

```go
builder.Set(mobilepass.Payload{
    "semantics": mobilepass.Payload{
        "wifiAccess": []mobilepass.Payload{
            {"ssid": "SheaStadium-Guest", "password": "welcome1965"},
            {"ssid": "SheaStadium-VIP", "password": "backstage1965"},
        },
    },
})
```

### When the button actually surfaces

Apple only exposes the button when the pass is contextually relevant. Set [pass relevance](pass-relevance), including a date and venue location. Boarding passes and event tickets render this button. Other types may accept the payload without displaying it.

### What networks it supports

Personal WPA2/WPA3 networks use a shared password. WPA-Enterprise isn't supported. Hidden SSIDs need an exact match with the access point's network name.

## Option 2: a Wi-Fi QR code

`WifiURI` escapes the credentials using the standard Wi-Fi QR format understood by iOS and Android cameras:

```go
builder.Barcode("PKBarcodeFormatQR", mobilepass.WifiURI("Spatie Guest", "welcome", false), "Scan to join")
```

For an open network, pass an empty password. The third argument is `true` for hidden networks. Use `"QR_CODE"` as the barcode format on a Google builder.

This approach works well when guests scan the pass displayed on your phone.

## Security considerations

The password lives in the pass as plain text. Mail attachments, screenshots and exported passes can expose it. Use this for networks whose password is meant to be shared.

Changing the password means [updating the pass](../basic-usage/updating-a-pass). Devices already on the network keep the old password until they forget it.

## Apple's reference

See [`SemanticTags.wifiAccess`](https://developer.apple.com/documentation/walletpasses/semantictags) for Apple's current requirements.
