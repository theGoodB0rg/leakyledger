package com.leakyledger.client

import android.content.Context

// Prefs stores the session.
//
// Mobile VULN: the JWT is written to a plain SharedPreferences file in clear
// text (not EncryptedSharedPreferences / Keystore), and allowBackup is true, so
// the token can be pulled from the device with `adb backup` or root and replayed.
class Prefs(ctx: Context) {
    private val sp = ctx.getSharedPreferences("session", Context.MODE_PRIVATE)

    var token: String?
        get() = sp.getString("token", null)
        set(v) = sp.edit().putString("token", v).apply()

    var email: String?
        get() = sp.getString("email", null)
        set(v) = sp.edit().putString("email", v).apply()

    var base: String?
        get() = sp.getString("base", null)
        set(v) = sp.edit().putString("base", v).apply()

    fun clear() = sp.edit().clear().apply()
}
