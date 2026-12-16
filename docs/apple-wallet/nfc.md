---
title: NFC passes
weight: 4
---

Apple Wallet passes can carry an NFC payload transmitted when the pass is held up to a compatible reader. This makes tap-to-redeem loyalty cards, transit passes, and access control passes work.

NFC is Apple-only here. Google Wallet handles its own NFC flow and doesn't expose equivalent fields.

## Apple approval is required

Apple gates NFC behind the PassKit NFC Credentials Entitlement. Without it, iPhones ignore the `nfc` dictionary at scan time. Apply to Apple and describe your use case.

Without the entitlement, you can still generate pass bundles during development. The iPhone just won't transmit anything over NFC.

## Setting an NFC payload

```go
builder.Set(mobilepass.Payload{
    "nfc": mobilepass.Payload{
        "message": "TICKET-12345",
        "encryptionPublicKey": "your-base64-P256-public-key",
        "requiresAuthentication": true,
    },
})
```

`message` is what the reader receives. Keep it under 64 bytes. `encryptionPublicKey` is an ECC P-256 public key in base64-encoded X.509 SubjectPublicKeyInfo format, generated alongside your reader software.

`requiresAuthentication` asks for Face ID or Touch ID before sending the payload. Omit it if that isn't needed. See Apple's [Pass.NFC](https://developer.apple.com/documentation/walletpasses/pass/nfc-data.dictionary) reference for the full spec.
