---
title: Getting credentials from Google
weight: 6
---

To generate passes for Google Wallet you need two things from Google: a service account key (which the package uses to call the Wallet API on your behalf) and an issuer ID (Google's label for your organization).

You get both by enrolling as an issuer in the Google Pay & Wallet Business Console.

## Create a GCP project and enable the Wallet API

1. Head to the [Google Cloud Console](https://console.cloud.google.com) and create a new project (or pick an existing one).
2. In the API library, search for "Google Wallet API" and click Enable.

## Create a service account

1. In the GCP console, go to IAM & Admin, then Service Accounts.
2. Click "Create Service Account". Give it a descriptive name like "Laravel Mobile Pass".
3. When asked about roles, skip the project-level role. Finish creating the account.
4. Open the service account, go to the Keys tab, click Add Key, then Create new key. Choose JSON. A `.json` file will download. Keep it safe.

## Register as a Wallet issuer

1. Head to the [Google Pay & Wallet Business Console](https://pay.google.com/business/console) and sign in.
2. Pick Google Wallet API and accept the terms.
3. Once your issuer account is created, grab the numeric Issuer ID from the top of the page.
4. Under Users, invite the service account's email address and grant it the Developer role. This gives your account the `wallet_object.issuer` scope on the issuer account.

## Configure environment variables

Set the issuer ID and point the package at the key file:

```bash
MOBILE_PASS_GOOGLE_ISSUER_ID=3388000000022000000
MOBILE_PASS_GOOGLE_KEY_PATH=/absolute/path/to/service-account.json
```

If you'd rather not put the file on disk, `MOBILE_PASS_GOOGLE_KEY` accepts either raw JSON or base64-encoded JSON. The package detects the format. To base64-encode the file on macOS:

```bash
base64 -i path/to/service-account.json | pbcopy
```

Store the result in your secret manager as `MOBILE_PASS_GOOGLE_KEY` and unset `MOBILE_PASS_GOOGLE_KEY_PATH`. Configure exactly one key source. Unlike PHP's inline-key precedence, setting both is an error.

## Verifying save/remove callbacks

When a user saves or removes a pass, Google sends a signed request using [ECv2SigningOnly](https://developers.google.com/wallet/generic/use-cases/use-callbacks-for-saves-and-deletions). The package verifies the root and intermediate signatures against Google's published root keys, cached per application and refreshed when needed. There is no callback signing key to copy into your environment.

The verifier needs your issuer ID as the signed recipient. Set `MOBILE_PASS_GOOGLE_ISSUER_ID` and configure the Class's `callbackOptions` URL to your public `POST /passkit/v1/google/callbacks` endpoint. Installing `mobilepass.New()` registers this route.

Allow outbound HTTPS to `pay.google.com` for root keys, `oauth2.googleapis.com` for access tokens, and `walletobjects.googleapis.com` for the Wallet API. See [Events](advanced-usage/events) for the callback flow.

Keep the service account key out of version control.
