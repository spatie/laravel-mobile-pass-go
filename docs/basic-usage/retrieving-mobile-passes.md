---
title: Retrieving mobile passes
weight: 6
---

Once a pass is [associated with one of your models](generating-your-first-pass#associating-a-pass-with-a-model), `ForModel[T]` gives you a normal Laravel Go model query. There is no trait to add or implicit relationship loading.

## Fetching Apple or Google passes

If you issue passes for both platforms, add the platform filter:

```go
applePasses, err := mobilepass.ForModel[mobilepass.MobilePass]("users", userID).
    WhereEq("platform", mobilepass.Apple).Get(ctx)

googlePass, err := mobilepass.ForModel[mobilepass.MobilePass]("users", userID).
    WhereEq("platform", mobilepass.Google).
    WhereEq("type", mobilepass.EventTicket).First(ctx)
```

`First` returns `*db.NotFoundError` when nothing matches, just like any Laravel Go model query.

## Fetching all passes

If you don't care about the platform, grab every pass tied to the model:

```go
passes, err := mobilepass.ForModel[mobilepass.MobilePass]("users", userID).Get(ctx)
```

Use `First(ctx)` for one pass, or add ordinary `WhereEq`, ordering and pagination clauses. With a custom pass model, use its type parameter instead of `mobilepass.MobilePass` so the query uses its table, extra columns and scopes.

When you already know the pass ID, `mobilepass.Find(ctx, id)` uses the configured model adapter and returns the embedded package record.
