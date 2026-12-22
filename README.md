# Generate mobile passes for iOS and Android

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-mobile-pass-go?style=flat-square)](https://github.com/spatie/laravel-mobile-pass-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-mobile-pass-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-mobile-pass-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-mobile-pass-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-mobile-pass-go)

Using this package you can generate mobile passes for Apple Wallet and Google Wallet in Laravel Go. Possible use cases are boarding passes, event tickets, coupons, store cards, membership cards, gift cards etc.

You can even push out updates to issued passes, making sure that they are always up-to-date on your users' devices.

Here's an example of a boarding pass that you can generate with this package.

![boarding pass](docs/images/boarding.jpg)

And here's an example of a coupon.

![coupon](docs/images/coupon.jpg)

## Try it live

A live demo of the original PHP package runs at [mobile-pass-demo.spatie.be](https://mobile-pass-demo.spatie.be). Generate every pass type, install it on your iPhone, and push a live update to your device. Source: [spatie/laravel-mobile-pass-demo](https://github.com/spatie/laravel-mobile-pass-demo).

The original package has been made in collaboration with [Dan Johnson](https://github.com/danjohnson95).

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-mobile-pass-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-mobile-pass-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Documentation

You can find the full documentation on how to use this package on [our documentation site](https://spatie.be/docs/laravel-mobile-pass-go/v1/introduction).

Requires Go 1.27 and Laravel Go v0.5.0. Install with `go get github.com/spatie/laravel-mobile-pass-go`, add `mobilepass.New()` to your application's `Packages`, then follow [Installation & setup](docs/installation-setup.md).

```go
pass, err := mobilepass.NewApple(mobilepass.EventTicket).
    Serial("BTL-SHEA-0042").
    Set(mobilepass.Payload{"description": "The Beatles at Shea Stadium"}).
    Field("attendee", "John Lennon", mobilepass.Payload{"label": "Name"}).
    Save(r)
if err != nil {
    return web.Fail(err)
}
return pass.Response(r)
```

This ports PHP v1.13.0 using native payload maps, model events, configurable model adapters and action functions. Read the [differences from PHP](docs/introduction.md#differences-from-php) before migrating an application.

## Testing

```bash
go test -race ./...
```

The tests use real SQLite persistence and Laravel's HTTP fakes. They do not call Apple or Google.

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Dan Johnson](https://github.com/danjohnson95)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-mobile-pass-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
