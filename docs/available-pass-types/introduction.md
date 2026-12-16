---
title: Introduction
weight: 1
---

The package supports every pass type from the PHP package. Pick `NewApple` or `NewGoogle` with the kind of pass you're issuing, then use native payload keys for type-specific details.

Apple and Google don't name the equivalents the same way:

| Go type | Apple | Google | Typical use |
| --- | --- | --- | --- |
| `BoardingPass` | `boardingPass` with air transit | `flight` | Flight boarding passes |
| `BoardingPass` | `boardingPass` with train, bus or boat transit | No equivalent | Other transit |
| `EventTicket` | `eventTicket` | `eventTicket` | Concerts, festivals, sports |
| `Coupon` | `coupon` | `offer` | Discounts and offers |
| `StoreCard` | `storeCard` | `loyalty` | Loyalty cards and memberships |
| `Generic` | `generic` | `generic` | Anything else |

The Apple and Google pairs aren't interchangeable. To support both platforms for the same conceptual pass, build twice. Each page walks through one type side by side. For the full flow from builder to wallet, see [Generating your first pass](../basic-usage/generating-your-first-pass).
