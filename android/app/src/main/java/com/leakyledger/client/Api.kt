package com.leakyledger.client

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.net.HttpURLConnection
import java.net.URL

class ApiException(val code: Int, val body: String) : Exception("HTTP $code")

// Api is a thin client for the LeakyLedger server.
//
// Mobile VULNs demonstrated here:
//  - the base URL and APP_KEY come from BuildConfig (baked into the APK), so
//    they are recoverable with jadx/strings.
//  - the embedded APP_KEY is sent on every request as if it were a secret.
//  - there is no certificate pinning; combined with cleartext traffic allowed in
//    the manifest, the traffic is interceptable and replayable through a proxy.
class Api(var base: String = BuildConfig.API_BASE) {

    suspend fun login(email: String, password: String): String {
        val (code, resp) = request("POST", "/api/login", null,
            JSONObject().put("email", email).put("password", password).toString())
        if (code !in 200..299) throw ApiException(code, resp)
        return JSONObject(resp).getString("token")
    }

    suspend fun wallet(token: String): Long {
        val (code, resp) = request("GET", "/api/wallet", token, null)
        if (code !in 200..299) throw ApiException(code, resp)
        return JSONObject(resp).getLong("balance_kobo")
    }

    suspend fun transactions(token: String): JSONArray {
        val (code, resp) = request("GET", "/api/transactions", token, null)
        if (code !in 200..299) throw ApiException(code, resp)
        return JSONObject(resp).optJSONArray("transactions") ?: JSONArray()
    }

    suspend fun send(token: String, toEmail: String, amountKobo: Long): Boolean {
        val (code, resp) = request("POST", "/api/send", token,
            JSONObject().put("to_email", toEmail).put("amount_kobo", amountKobo).toString())
        if (code !in 200..299) throw ApiException(code, resp)
        return true
    }

    // request performs the HTTP call off the main thread.
    private suspend fun request(method: String, path: String, token: String?, body: String?): Pair<Int, String> =
        withContext(Dispatchers.IO) {
            val conn = (URL(base + path).openConnection() as HttpURLConnection).apply {
                requestMethod = method
                connectTimeout = 10000
                readTimeout = 10000
                setRequestProperty("X-App-Key", BuildConfig.APP_KEY) // VULN: embedded "secret"
                if (token != null) setRequestProperty("Authorization", "Bearer $token")
                if (body != null) {
                    doOutput = true
                    setRequestProperty("Content-Type", "application/json")
                    outputStream.use { it.write(body.toByteArray()) }
                }
            }
            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else (conn.errorStream ?: conn.inputStream)
            val text = stream.bufferedReader().use(BufferedReader::readText)
            conn.disconnect()
            code to text
        }
}
