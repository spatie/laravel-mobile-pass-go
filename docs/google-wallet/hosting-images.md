---
title: Hosting pass images
weight: 3
---

Google Wallet expects every image on a pass to live at a public HTTPS URL. Google fetches it itself. It doesn't accept uploaded bytes the way Apple's `.pkpass` format does.

## Pass a public URL (recommended)

If images already live on a CDN, S3 bucket or another public host, hand Google the URL:

```go
class.Set(mobilepass.Payload{
    "logo": mobilepass.GoogleImage("https://cdn.example.com/beatles-logo.png"),
    "heroImage": mobilepass.GoogleImage("https://cdn.example.com/beatles-hero.png"),
})
```

`GoogleImage` builds the native `sourceUri.uri` dictionary. Use it for Class and Object images.

## Use a local file

The PHP package's local-image hosting route hasn't shipped. The Go port also doesn't host local Google images. Upload your files to a public host before referencing them. A small S3 bucket or Cloudflare R2 bucket with a public domain works well.

Apple's `Image` helper bundles bytes and is a different API. It must not be used for Google image payloads.
