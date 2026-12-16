---
title: Expiring passes
weight: 7
---

Every pass has a shelf life. The concert ends, the coupon gets redeemed, the gift card runs dry. When that happens, call `Expire` on the `MobilePass` model and let the package sort out the platform specifics:

```go
err := pass.Expire(ctx)
```

For Apple, the package flips `voided` to `true`, stamps `expirationDate` with the current time, and pushes the update through APNs. Wallet greys the pass out.

For Google, it patches `state=EXPIRED` on the Object. Google fans that out to the user's device, and Google Wallet greys the pass there too.

The package also stamps `expired_at` on the row, so you can filter expired passes out without thinking about the platform:

```go
passes, err := model.Query[mobilepass.MobilePass]().WhereNull("expired_at").Get(ctx)
```

Neither Apple nor Google lets you yank a pass off a user's device remotely. You can mark it expired. The wallet app greys it out, demotes it from the lock screen, and stops surfacing it in relevant moments. The user decides when to delete it.
