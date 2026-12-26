package com.leakyledger.client

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.io.BufferedReader
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder

/** One HTTP answer. code 0 means the request never reached the server. */
class Resp(val code: Int, val body: String) {
    val ok: Boolean get() = code in 200..299
    val json: JSONObject? by lazy {
        try {
            JSONObject(body)
        } catch (_: Exception) {
            null
        }
    }

    /** The server's public error message. */
    val error: String
        get() = json?.optString("error").orEmpty().ifBlank { if (code == 0) "Can't reach the server" else "HTTP $code" }

    /** The internal detail a vulnerable server adds to its errors. */
    val detail: String get() = json?.optString("detail").orEmpty()

    /** The body, indented when it is JSON, for the "server said" panels. */
    val pretty: String
        get() = try {
            prettyJson(JSONObject(body))
        } catch (_: Exception) {
            body
        }
}

/** Indented JSON without org.json's escaped slashes, so URLs stay readable. */
fun prettyJson(o: JSONObject): String = o.toString(2).replace("\\/", "/")

// Api is a thin client for the LeakyLedger server. Every sandbox lives under
// /t/{tenant}/ on the server.
//
// Mobile VULNs demonstrated here:
//  - the base URL and APP_KEY come from BuildConfig (baked into the APK), so
//    they are recoverable with jadx/strings.
//  - the embedded APP_KEY is sent on every request as if it were a secret, so
//    it can also be read off the wire.
//  - there is no certificate pinning; combined with cleartext traffic allowed in
//    the manifest, the traffic is interceptable and replayable through a proxy.
class Api(@Volatile var base: String, private val installId: String = "") {

    suspend fun newSandbox(): Resp = call("POST", "/api/new")

    suspend fun login(t: String, email: String, password: String): Resp =
        call("POST", "/t/$t/api/login", body = JSONObject().put("email", email).put("password", password))

    suspend fun register(t: String, email: String, password: String): Resp =
        call("POST", "/t/$t/api/register", body = JSONObject().put("email", email).put("password", password))

    suspend fun me(t: String, token: String): Resp = call("GET", "/t/$t/api/me", token)

    suspend fun wallet(t: String, token: String): Resp = call("GET", "/t/$t/api/wallet", token)

    suspend fun transactions(t: String, token: String): Resp = call("GET", "/t/$t/api/transactions", token)

    suspend fun transaction(t: String, token: String, id: Long): Resp = call("GET", "/t/$t/api/transactions/$id", token)

    suspend fun search(t: String, token: String, ref: String): Resp =
        call("GET", "/t/$t/api/search?ref=" + URLEncoder.encode(ref, "UTF-8"), token)

    suspend fun send(t: String, token: String, to: String, amountKobo: Long, note: String, origin: String? = null): Resp =
        call(
            "POST", "/t/$t/api/send", token,
            JSONObject().put("to_email", to).put("amount_kobo", amountKobo).put("note", note),
            if (origin != null) mapOf("X-LL-Origin" to origin) else emptyMap(),
        )

    suspend fun board(t: String): Resp = call("GET", "/t/$t/api/game/challenges")

    suspend fun submitFlag(t: String, challenge: String, flag: String): Resp =
        call("POST", "/t/$t/api/game/flag", body = JSONObject().put("challenge", challenge).put("flag", flag))

    suspend fun leaderboard(t: String): Resp = call("GET", "/t/$t/api/game/leaderboard")

    suspend fun setMode(t: String, mode: String): Resp =
        call("POST", "/t/$t/api/game/mode", body = JSONObject().put("mode", mode))

    suspend fun setAlias(t: String, alias: String): Resp =
        call("POST", "/t/$t/api/game/alias", body = JSONObject().put("alias", alias))

    suspend fun reset(t: String): Resp = call("POST", "/t/$t/api/game/reset")

    suspend fun supportList(t: String, token: String): Resp = call("GET", "/t/$t/api/support", token)

    suspend fun supportPost(t: String, token: String, body: String): Resp =
        call("POST", "/t/$t/api/support", token, JSONObject().put("body", body))

    suspend fun profile(t: String, token: String): Resp = call("GET", "/t/$t/api/profile", token)

    suspend fun setProfile(t: String, token: String, name: String, avatar: String): Resp =
        call("POST", "/t/$t/api/profile", token, JSONObject().put("display_name", name).put("avatar", avatar))

    suspend fun promo(t: String, token: String, code: String): Resp =
        call("POST", "/t/$t/api/promo", token, JSONObject().put("code", code))

    // call performs the HTTP request off the main thread and never throws.
    private suspend fun call(
        method: String,
        path: String,
        token: String? = null,
        body: JSONObject? = null,
        headers: Map<String, String> = emptyMap(),
    ): Resp = withContext(Dispatchers.IO) {
        try {
            val conn = (URL(base.trimEnd('/') + path).openConnection() as HttpURLConnection).apply {
                requestMethod = method
                connectTimeout = 15000
                readTimeout = 15000
                setRequestProperty("Accept", "application/json")
                setRequestProperty("X-App-Key", BuildConfig.APP_KEY) // VULN: embedded "secret"
                setRequestProperty("X-Client", "android/" + BuildConfig.VERSION_NAME)
                if (installId.isNotEmpty()) setRequestProperty("X-Install", installId)
                if (token != null) setRequestProperty("Authorization", "Bearer $token")
                headers.forEach { (k, v) -> setRequestProperty(k, v) }
                if (body != null) {
                    doOutput = true
                    setRequestProperty("Content-Type", "application/json")
                    outputStream.use { it.write(body.toString().toByteArray()) }
                } else if (method == "POST") {
                    doOutput = true
                    setFixedLengthStreamingMode(0)
                    outputStream.close()
                }
            }
            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else (conn.errorStream ?: conn.inputStream)
            val text = stream.bufferedReader().use(BufferedReader::readText)
            conn.disconnect()
            Resp(code, text)
        } catch (e: Exception) {
            Resp(0, JSONObject().put("error", "Can't reach the server").put("detail", e.toString()).toString())
        }
    }
}
