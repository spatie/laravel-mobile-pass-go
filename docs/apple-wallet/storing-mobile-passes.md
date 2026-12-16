---
title: Storing mobile passes
weight: 6
---

Most of the time you don't need to store a mobile pass yourself. The package generates it on the fly when a user downloads it.

Everything on this page is Apple-only. Google passes live on Google's servers, reached through a save URL rather than a file download.

To keep a copy of the `.pkpass`, call `Generate` on the model:

```go
data, err := pass.Generate(ctx)
if err != nil {
    return err
}
return os.WriteFile("pass.pkpass", data, 0600)
```

## Generating a mobile pass without a model

Call `Generate` on an Apple builder to skip persistence:

```go
data, err := mobilepass.NewApple(mobilepass.Generic).
    Set(mobilepass.Payload{"description": "Guest badge"}).
    Field("name", "Ringo Starr", nil).Generate(ctx)
```

Without the model, you can't track device registrations or push updates. A builder can include personalization metadata in this mode, but Apple's enrollment endpoint needs a persisted pass to record submissions.
