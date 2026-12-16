---
title: Adding images
weight: 3
---

Apple and Google Wallet want pass artwork in very different shapes. Apple needs image files bundled into the signed `.pkpass`, so you point the builder at paths on disk. Google needs publicly reachable URLs, so you hand the Class a URL that Google's servers fetch.

## Apple

Every Apple pass takes a logo and an icon. Boarding passes also take a footer image above the barcode. Pass the path to the image file on disk:

```go
builder.Image("logo", mobilepass.Image{X1: "public/images/logo.png"}).
    Image("icon", mobilepass.Image{X1: "public/images/icon.png"})
```

Use `strip`, `thumbnail`, `background`, `artwork`, `venueMap`, `footer` or `personalizationLogo` as the name for other image types. An artwork image is the full poster behind newer event-ticket and generic layouts. A poster pass without artwork won't render as intended.

Apple renders passes at 1x, 2x and 3x densities. Providing higher-density versions gives crisper results:

```go
builder.Image("logo", mobilepass.Image{
    X1: "public/images/logo.png",
    X2: "public/images/logo@2x.png",
    X3: "public/images/logo@3x.png",
})
```

Set `Remote: true` to download those sources through Laravel's HTTP client when generating the bundle. Only use image sources you trust. Missing files and HTTP failures return an error from `Generate`, not from `Image`.

Use `Locale` to bundle translated strings and locale-specific images:

```go
builder.Locale("nl", mobilepass.Locale{
    Strings: map[string]string{"Name": "Naam"},
    Images: map[string]mobilepass.Image{
        "logo": {X1: "public/images/logo-nl.png"},
    },
})
```

### Recommended dimensions

The values below are for the 1x density. Double them for 2x, triple for 3x.

| Image | 1x size (points) | Notes |
| --- | --- | --- |
| Icon | 29 × 29 | Notifications and email attachments. Ship this one at minimum. |
| Logo | up to 160 × 50 | Top-left of the pass. |
| Thumbnail | up to 90 × 90 | Square artwork next to primary fields. |
| Strip | 375 × 123 (coupon) / 375 × 98 (event ticket) | Full-width image behind primary fields. |
| Background | 180 × 220 | Event tickets only. Blurred and stretched by Wallet. |
| Artwork | See Apple's current reference | Newer poster layouts. |
| Venue map | See Apple's current reference | Event guide panel. |
| Footer | 286 × 15 | Boarding passes, above the barcode. |

See Apple's [Pass Design and Creation](https://developer.apple.com/library/archive/documentation/UserExperience/Conceptual/PassKit_PG/Creating.html) chapter for the full table and which images each pass style supports.

## Google

Google doesn't ship image bytes. You provide a public HTTPS URL, and Google fetches it when rendering the pass. Set shared artwork on the Class:

```go
class.Set(mobilepass.Payload{
    "logo": mobilepass.GoogleImage("https://cdn.example.com/beatles-logo.png"),
    "heroImage": mobilepass.GoogleImage("https://cdn.example.com/beatles-hero.png"),
})
```

Loyalty Classes use `programLogo`. An Object's `heroImage` overrides its Class's hero image for event tickets, boarding passes, loyalty cards and offers. Generic passes use Object-level images.

Google caches images. Use a new URL or append a cache-busting query string when changing an image's contents.

### Recommended dimensions

| Image | Recommended size (px) | Notes |
| --- | --- | --- |
| Logo | 660 × 660 minimum | Masked into a circle. Keep a margin around the mark. |
| Wide logo | 1280 × 400 | Rectangular logo. |
| Hero image | 1032 × 336 | Full-width banner. |
| Full-width image | 1860 wide | Variable height. |
| Above/below-barcode strip | 1600 × 80 | Thin strip around the barcode. |

Google's [Brand guidelines](https://developers.google.com/wallet/generic/resources/brand-guidelines) carry the full reference.

## Background colors

Both platforms support a background color. Use native color formats:

```go
appleBuilder.Set(mobilepass.Payload{"backgroundColor": "rgb(29,114,184)"})
googleClass.Set(mobilepass.Payload{"hexBackgroundColor": "#1d72b8"})
```
