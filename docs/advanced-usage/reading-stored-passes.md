---
title: Reading stored passes
weight: 4
---

The package reads Apple's `pass.json` from a `.pkpass` byte slice:

```go
data, err := os.ReadFile("path/to/pass.pkpass")
if err != nil {
    return err
}
payload, err := mobilepass.ReadPKPass(data)
```

The same function works with bytes returned by `Generate`. It rejects a missing `pass.json` or one larger than 10 MB. It does not verify the bundle's manifest, certificate trust or signature. Don't treat parsed contents as authenticated input.

Use Go's `archive/zip` to list files or inspect `manifest.json`, images and localized strings. The package tests show how to verify manifest hashes and the detached CMS signature independently.

This is also handy in your test suite. Assert against the parsed payload rather than comparing raw signed ZIP bytes, whose signatures and metadata can vary.
