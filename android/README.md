# LeakyLedger for Android

The native client of the [LeakyLedger](../README.md) lab: a Jetpack Compose
wallet app that talks to the same sandbox API as the web app, and brings two
challenges of its own.

**Install:** take the APK from the [latest release](https://github.com/theGoodB0rg/leakyledger/releases/latest)
(Android 9 or newer). Then either spin up a new sandbox in the app, or choose
**I already have a sandbox code** and enter the code from your web sandbox
(`/t/CODE`). Score and money are shared.

> Vulnerable on purpose. It holds no real money or data; do not reuse its code.

## What is in it

| Screen | What it does | What hides there |
|---|---|---|
| Home | balance, quick actions, mission progress | |
| Activity | receipts, search, open a receipt by number | SQL injection, IDOR (the Previous / Next arrows) |
| Send | transfer to another account | |
| Hack | the challenge board: briefs, hints, flag entry, guided / realistic switch | |
| Ranks | leaderboard and your handle | |
| Support | chat with an agent, drawn in a WebView | stored XSS with a JavaScript bridge |
| Profile | name and picture URL | SSRF |
| Rewards | promo codes | reuse of a one-time bonus |
| Account | sign in as another user, register | mass assignment |
| Diagnostics | hidden: tap the version under More seven times | the app key and the partner endpoint |

Solves made anywhere (in the app, from the web, with curl or a proxy) are
picked up within a few seconds and celebrated in the app.

## The mobile flaws

Scored:

- **Baked In.** `BuildConfig.APP_KEY` ships in the APK and is sent on every
  request. `GET /api/partner/config` trusts it alone and returns a flag.
- **Link and Run.** The exported `leakyledger://pay?to=...&amount=...` link
  sends money without asking the user.

Not scored, marked `VULN:` in the source:

- the session token is stored in plain SharedPreferences, with `allowBackup="true"`;
- cleartext traffic is allowed and no certificate is pinned;
- the support chat is a WebView with JavaScript on and a bridge that exposes the token;
- a diagnostics screen was left in the release build.

Exploits and fixes: [docs/VULNERABILITIES.md](../docs/VULNERABILITIES.md) (spoilers).

## Build

Needs JDK 17 or newer and the Android SDK (platform 35).

```bash
./gradlew :app:assembleDebug                                  # talks to the public lab
./gradlew :app:assembleDebug -PapiBase=http://10.0.2.2:9090   # an API on your machine, from the emulator
./gradlew :app:assembleRelease                                # shrunk and optimised (about 2.5 MB)
```

On a real phone with a local API, forward the port and use loopback:
`adb reverse tcp:9090 tcp:9090`, then build with `-PapiBase=http://127.0.0.1:9090`.
The server address can also be changed in the app under **More > Settings**.

Release signing reads `LL_KEYSTORE_FILE`, `LL_KEYSTORE_PASSWORD`, `LL_KEY_ALIAS`
and `LL_KEY_PASSWORD` from the environment or from `android/keystore.properties`
(not committed). Without them the release build is signed with your local debug
key, so anyone can build from source. The release build is deliberately not
obfuscated: the code is meant to be read in jadx.

## Code map

```
MainActivity.kt        deep links (the vulnerable one included), board polling
AppViewModel.kt        all app state and actions
Api.kt                 HTTP client for /t/{sandbox}/api
Prefs.kt               plain-text session storage
ui/App.kt              navigation, bottom bar, toasts, solve celebration
ui/*Screen.kt          one file per screen
ui/Components.kt       shared building blocks (cards, buttons, fields, animations)
ui/Theme.kt            palette, type, custom icons
```
