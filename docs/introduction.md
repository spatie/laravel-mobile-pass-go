---
title: Introduction
weight: 1
---

With this package you can generate mobile passes for Apple Wallet and Google Wallet. Think boarding passes, event tickets, coupons, store cards, membership cards, gift cards, and anything else that belongs in a wallet.

You can also push updates to passes you've already handed out, so they stay current on your users' devices.

Here are two examples of passes you can generate with this package, a boarding pass and a coupon.

<div style="display: flex; gap: 1rem; flex-wrap: wrap;">
    <img src="images/boarding.jpg" alt="boarding pass" style="width: 100%; max-width: 400px; flex: 1 1 300px;">
    <img src="images/coupon.jpg" alt="coupon" style="width: 100%; max-width: 400px; flex: 1 1 300px;">
</div>

## Try it live

The original PHP package's [live demo](https://mobile-pass-demo.spatie.be) lets you generate every supported pass type, install them on your iPhone, and watch live updates roll in. The source lives at [spatie/laravel-mobile-pass-demo](https://github.com/spatie/laravel-mobile-pass-demo).

## Differences from PHP

This package ports `spatie/laravel-mobile-pass` 1.13.0 to Laravel Go v0.3.0.

- Install the package explicitly with `mobilepass.New()`. Routes, migrations and the configured update job register with Laravel. There is no vendor publishing, route macro or PHP facade.
- Build with `NewApple` or `NewGoogle`, then work with the returned `MobilePass` model. `Set(Payload{...})` uses Apple or Google native keys instead of PHP's type-specific setter classes and value objects. Nested maps replace that whole key, so include all values you want to keep. Maps belong to their builder and must not be mutated concurrently.
- Apple fields, images, locales, barcodes and personalization have fluent helpers. Use native payloads for semantics, poster layouts, Wi-Fi, NFC, relevance and Google modules. Colors use Apple's `rgb(r,g,b)` strings or Google's hex strings directly. Barcode format strings are platform-specific. Apple `Barcode` appends, Google `Barcode` replaces.
- Configure models with `UseModel`, actions with function callbacks, and custom builders with named callbacks. Custom tables require your own matching migrations. Model writes through the configured model type trigger update notifications after commit, including ordinary `model.Save` calls. Bulk SQL writes skip model events, as they do in Laravel.
- Associate passes using `Associate` and query with `ForModel[T]`. There is no `HasMobilePasses` trait or implicit relationship loading.
- Handlers call `Response(r)`, mail uses `Attachment(ctx)`, and links use `AddToWalletURL(ctx)`. Go does not implicitly turn a returned model into an HTTP response or attachment.
- `ReadPKPass` returns `pass.json`. Use Go's `archive/zip` for the manifest and other files. Reading a pass does not authenticate its signer.
- Operations return errors. `ErrInvalidPass`, `ErrPlatform`, `ErrUnauthorized` and `WalletError` replace PHP exceptions. Validation checks the package's required fields and workflow constraints, not every optional Apple or Google schema field. Native API values remain your responsibility.
- Configure exactly one Apple certificate source and exactly one Google key source. Include Apple's WWDR intermediate in the PKCS12 chain or set `WWDRCertificatePath`. PHP's runtime and OpenSSL extensions are not required.
- The default route prefix is `/passkit/v1`, with no extra application prefix. Malformed log requests return 400. Invalid registration and personalization bodies return 422.

The tests fake all wallet APIs and verify signatures with generated keys. They do not certify live issuance, Apple entitlements, NFC transmission or rendering on a physical phone. Test those with your own issuer credentials before production use.

## Credits

The original package has been made in collaboration with [Dan Johnson](https://github.com/danjohnson95).
