# LeakyLedger — Android client

A real Jetpack Compose client of the LeakyLedger API: log in, see your balance,
send money, read transactions. It is **deliberately insecure** so the mobile
attack surface can be demonstrated alongside the server's.

> Part of the LeakyLedger security lab. Point it only at a LeakyLedger instance
> you run.

## Build

```bash
cd android
./gradlew :app:assembleDebug     # app/build/outputs/apk/debug/app-debug.apk
```

Set the server in the app's first screen (default is the deployed lab). Demo
login: `you@leakyledger.lab` / `password`.

## Mobile findings (deliberate)

| # | Finding | Where | How to show it | Fix |
|---|---|---|---|---|
| M1 | **Hardcoded config + embedded "key"** | `BuildConfig.API_BASE`, `APP_KEY` | `jadx app-debug.apk` → read `BuildConfig`; or `strings`/`apktool` | don't ship secrets in the app; the client holds no secret |
| M2 | **No certificate pinning + cleartext allowed** | `AndroidManifest` `usesCleartextTraffic`, no network-security-config | proxy the device (Caido/mitmproxy), read and **replay** requests — then run the server's IDOR/BOLA from the captured token | pin the server cert; disallow cleartext; a MITM can't read or replay |
| M3 | **Token stored in plaintext** | `Prefs` (SharedPreferences `MODE_PRIVATE`), `allowBackup=true` | `adb backup` / root → read `shared_prefs/session.xml` → replay the JWT | use `EncryptedSharedPreferences` / Keystore; `allowBackup=false` |
| M4 | **Trusts the server's flaws** | uses `/api/transactions/{id}`, etc. | from the intercepted token, the server's IDOR and `alg:none` apply from the phone | fix server-side (see [docs/VULNERABILITIES.md](../docs/VULNERABILITIES.md)); the client can't paper over them |

The chain that matters: **M2 → the server's IDOR**. Intercept the app's traffic,
lift the bearer token, and `GET /api/transactions/1` returns the victim's
₦2,500,000 — a mobile entry point to a server-side authorization bug.

## Notes

- Network calls use `HttpURLConnection` + `org.json` (no third-party HTTP lib),
  on `Dispatchers.IO`.
- Versions match the repo's other Android module: Gradle 8.9, AGP 8.7.0,
  Kotlin 2.0.0, Compose BOM 2024.10.01; `minSdk 28`, `compileSdk 35`.
