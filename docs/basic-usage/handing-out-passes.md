---
title: Delivering passes to users
weight: 2
---

Once a `MobilePass` exists, you've got a handful of ways to get it in front of the user. Controllers, buttons, and QR codes on printed confirmations all use the same links. The model figures out the right link for its platform.

## Generating a URL

Call `AddToWalletURL` on the model to get a shareable link:

```go
link, err := pass.AddToWalletURL(ctx)
```

For Apple, that's a signed download URL serving the `.pkpass` file. For Google, it's a `pay.google.com` save link that Google itself presents to the user. Put the URL behind an "Add to Wallet" anchor or button.

Signed Apple links grant access to the pass. Treat them as bearer links, and authorize access before handing one out.

## Returning the model from a controller

Call `Response(r)` explicitly in Go. It serves the signed `.pkpass` for Apple and redirects to Google Wallet for Google passes. One handler, both platforms:

```go
func Show(r *web.Request) *web.Response {
    pass, err := mobilepass.Find(r, r.PathValue("pass"))
    if err != nil {
        return web.Fail(err)
    }
    // Apply your application's authorization before serving the pass.
    return pass.Response(r)
}
```

## As a QR code

If you're printing confirmations or showing them on another screen, wrap the URL from `AddToWalletURL` in a QR code. Any QR library works. This QR encodes the download link, not the ticket barcode inside the pass.

## As an email attachment

For Apple passes, attach the `.pkpass` file to a Laravel Go mailable:

```go
attachment, err := pass.Attachment(ctx)
if err != nil {
    return err
}
message.Attachments = append(message.Attachments, attachment)
```

The attachment lands as a `.pkpass` file named after the pass's download name. iPhones recognise `application/vnd.apple.pkpass` and offer to add it to Wallet straight from Mail. Google passes aren't files, so link to their save URL instead.

## Giving the Apple URL an expiration

The default Apple link doesn't expire, since people may open it days later on a new device. You can generate a temporary signed link with Laravel's URL helper:

```go
link, err := urls.TemporarySignedRoute(
    ctx, "mobile-pass.apple.download", time.Hour, "mobilePass", pass.ID,
)
```

The package's download endpoint checks both the signature and expiration.
