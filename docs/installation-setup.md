---
title: Installation & setup
weight: 4
---

## Upgrading to v0.1.3

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Pull the package in with Go:

```bash
go get github.com/spatie/laravel-mobile-pass-go
```

Install it in `bootstrap/app.go` alongside your existing application options:

```go
import "github.com/spatie/laravel-mobile-pass-go"

Packages: []laravel.Package{
    mobilepass.New(),
},
```

## Getting credentials from Apple and Google

Each platform wants its own credentials before you can issue passes. Follow the walkthrough for whichever platforms you plan to support:

- [Getting credentials from Apple](getting-credentials-from-apple)
- [Getting credentials from Google](getting-credentials-from-google)

Each guide walks you through what to register, which keys to download, and the environment variables to set.

## Configuring the package

Laravel Go uses typed configuration instead of publishing a PHP config file. Pass a callback to override environment defaults:

```go
mobilepass.New(func(c *mobilepass.Config) {
    c.Apple.OrganizationName = "Fab Four Promotions"
    c.Apple.TypeIdentifier = "pass.com.example.tickets"
    c.Apple.TeamIdentifier = "YOURTEAMID"
    c.Apple.CertificatePath = "/secure/pass.p12"
    c.Apple.CertificatePassword = "read-from-your-secret-store"
    c.Apple.WWDRCertificatePath = "/secure/AppleWWDR.pem"
    c.Apple.WebServiceHost = "https://tickets.example.com"
    c.Apple.WebServiceSecret = "read-from-your-secret-store-too"
    c.Apple.PerPassTokens = true
    c.Apple.AcceptSharedSecret = false
    c.Google.IssuerID = "3388000000022000000"
    c.Google.KeyPath = "/secure/service-account.json"
    c.Google.Origins = []string{"https://tickets.example.com"}
    c.RoutePrefix = "/passkit/v1"
    c.QueueConnection = "redis"
    c.QueueName = "wallet"
})
```

Read credentials from your environment or secret store. The values above show the config shape, not secrets to commit.

The package reads these environment variables before callbacks run:

| Setting | Environment variable |
| --- | --- |
| Apple identity | `MOBILE_PASS_APPLE_ORGANIZATION_NAME`, `MOBILE_PASS_APPLE_TYPE_IDENTIFIER`, `MOBILE_PASS_APPLE_TEAM_IDENTIFIER` |
| Apple signing | `MOBILE_PASS_APPLE_CERTIFICATE`, `MOBILE_PASS_APPLE_CERTIFICATE_PATH`, `MOBILE_PASS_APPLE_CERTIFICATE_PASSWORD`, `MOBILE_PASS_APPLE_WWDR_CERTIFICATE_PATH` |
| Apple web service | `MOBILE_PASS_APPLE_WEBSERVICE_HOST`, `MOBILE_PASS_APPLE_WEBSERVICE_SECRET`, `MOBILE_PASS_APPLE_WEBSERVICE_PER_PASS_TOKENS`, `MOBILE_PASS_APPLE_WEBSERVICE_ACCEPT_SHARED_SECRET` |
| Google | `MOBILE_PASS_GOOGLE_ISSUER_ID`, `MOBILE_PASS_GOOGLE_KEY`, `MOBILE_PASS_GOOGLE_KEY_PATH`, `MOBILE_PASS_GOOGLE_API_BASE_URL` |
| Queue | `MOBILE_PASS_QUEUE_CONNECTION`, `MOBILE_PASS_QUEUE_NAME` |

The HTTPS `APP_URL` supplies the Apple host when no host is set. Without both a secret and HTTPS host, passes don't carry a web service URL or token. The shared-secret mode matches PHP's default. Enable per-pass tokens for new applications, keep `APP_KEY` and the web service secret stable, and disable accepting legacy shared tokens when you no longer need them. A shared token grants access to any pass serial the holder knows.

The config also exposes `Models`, `Actions`, `Builders`, `Job` and `JobTypes`. See [Customizing models](advanced-usage/customizing-models), [Customizing actions](advanced-usage/customizing-actions) and [Updating a pass](basic-usage/updating-a-pass).

## Migrating the database

The package keeps track of generated passes, Apple device registrations, personalization and Google save/remove events in your database. Its five forward migrations register automatically:

```bash
go run . migrate
```

They create `mobile_passes`, `apple_mobile_pass_devices`, `apple_mobile_pass_registrations`, `apple_mobile_pass_personalizations`, and `mobile_pass_google_events`. Keep your application's database driver installed and registered as usual.

## Registering the routes

Apple needs to reach your app to register devices and log errors. Installing `mobilepass.New()` registers the bare routes automatically at `/passkit/v1`. No route macro is needed. `RoutePrefix` changes the prefix for every package endpoint.

The prefix must start with `/` and end with `/v1`, without a trailing slash. For example, `/wallet/v1` sets the pass's `webServiceURL` to `https://your-host/wallet`. Apple appends `/v1` when calling the update endpoints. Invalid prefixes stop application startup.

Google's signed save/remove callback endpoint is `POST /passkit/v1/google/callbacks`. Configure the callback URL on your Google Class with its native `callbackOptions` payload. Serve the application over public HTTPS for real device callbacks.
