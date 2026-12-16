---
title: Customizing models
weight: 3
---

If you want to change how models behave, embed the default record in your own Laravel Go model. Add methods, hooks, extra columns or another table name.

```go
type CustomPass struct {
    mobilepass.MobilePass
    Campaign *string `json:"campaign"`
}

func (p *CustomPass) Creating(ctx context.Context) error {
    campaign := "summer"
    p.Campaign = &campaign
    return nil
}
```

Add `campaign` through your application's forward migration, then configure the adapter:

```go
mobilepass.New(func(c *mobilepass.Config) {
    c.Models.Passes = mobilepass.UseModel(func(p *CustomPass) *mobilepass.MobilePass {
        return &p.MobilePass
    })
})
```

`UseModel` performs real Laravel model writes with your concrete type. Package writes load the complete custom model before updating, preserving extra columns. The update listener subscribes to your type, so `model.Save(ctx, &customPass)` still pushes wallet updates after commit.

Configure the other records the same way:

| Config field | Embedded record |
| --- | --- |
| `Models.Passes` | `MobilePass` |
| `Models.Devices` | `Device` |
| `Models.Registrations` | `Registration` |
| `Models.Personalizations` | `Personalization` |
| `Models.GoogleEvents` | `GoogleEvent` |

All five default models remain overridable. They can use their own `TableName` methods, but you must create matching tables and foreign keys yourself. The package's default migrations still create its default tables. For extra fields that must be set on creation, use your custom model's hook.

Package helpers return the embedded record. Use `model.Find[CustomPass]` or `ForModel[CustomPass]` to retrieve your additional columns. Go embedding does not provide virtual method overriding. Define application-specific helpers on your model explicitly.
