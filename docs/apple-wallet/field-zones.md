---
title: Field zones
weight: 1
---

Apple divides a pass into field zones. The zone determines where and how prominently the information appears.

## The five classic zones

- Header fields sit next to the logo at the top. Use them for glanceable information such as a balance. Up to three.
- Primary fields are the largest fields on the front. Use them for the pass's main identity. Up to three, or two on a boarding pass.
- Secondary fields sit below primary fields. Up to four.
- Auxiliary fields sit below secondary fields. Up to four, or five on boarding passes.
- Back fields sit behind the info button. They support long text, line breaks, URLs and phone numbers.

## The add methods

Use `Field(key, value, options, zone)` for every classic zone. Omitting the zone uses `primaryFields`:

```go
builder.Field("flight", "EY066", nil, "headerFields").
    Field("destination", "London", nil).
    Field("gate", "D68", mobilepass.Payload{
        "label": "Gate",
        "changeMessage": "Your gate has changed to %@",
    }, "secondaryFields").
    Field("support", "https://example.com/help", nil, "backFields")
```

Other zone strings are `auxiliaryFields` and `secondaryFields`. Keys identify fields for later updates. Labels default to a title-cased version of the key.

The options map accepts native Apple field keys such as `dateStyle`, `timeStyle`, `isRelative`, `currencyCode`, `numberStyle`, `textAlignment` and `semantics`. Date styles use Apple's values such as `PKDateStyleShort`. Apple's change-message placeholder is `%@`.

## Poster zones

Generic poster layouts use `headerFields`, `primaryFields`, `footerFields` and `backFields` inside a separate `posterGeneric` block. Populate it through `Set`, as shown on [Generic](../available-pass-types/generic).

There are no secondary or auxiliary poster zones. A key used in both classic and poster blocks is stored twice. `MobilePass.UpdateField` updates both copies, so old and new devices stay in sync.
