package com.leakyledger.client

import android.content.Context

// Prefs stores the session.
//
// Mobile VULN: the JWT is written to a plain SharedPreferences file in clear
// text (not EncryptedSharedPreferences / Keystore), and allowBackup is true, so
// the token can be pulled from the device with `adb backup` or root and replayed.
class Prefs(ctx: Context) {
    private val sp = ctx.getSharedPreferences(FILE, Context.MODE_PRIVATE)

    var tenant: String?
        get() = sp.getString("tenant", null)
        set(v) = sp.edit().putString("tenant", v).apply()

    var token: String?
        get() = sp.getString("token", null)
        set(v) = sp.edit().putString("token", v).apply()

    var email: String?
        get() = sp.getString("email", null)
        set(v) = sp.edit().putString("email", v).apply()

    var base: String?
        get() = sp.getString("base", null)
        set(v) = sp.edit().putString("base", v).apply()

    var hideBalance: Boolean
        get() = sp.getBoolean("hide_balance", false)
        set(v) = sp.edit().putBoolean("hide_balance", v).apply()

    /**
     * A random id made up on first run. It is not derived from the device; it
     * only lets the lab's visit counter tell a returning install from a new one.
     */
    val installId: String
        get() {
            sp.getString("install", null)?.let { return it }
            val id = java.util.UUID.randomUUID().toString().replace("-", "").take(24)
            sp.edit().putString("install", id).apply()
            return id
        }

    fun clearSession() = sp.edit().remove("tenant").remove("token").remove("email").apply()

    companion object {
        const val FILE = "session_v2"
    }
}
