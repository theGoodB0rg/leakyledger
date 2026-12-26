package com.leakyledger.client

import android.app.Application
import android.webkit.WebSettings
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.launch

enum class ToastKind { Info, Good, Bad }

data class Toast(val id: Long, val msg: String, val kind: ToastKind)

/**
 * All app state. One sandbox ("tenant") at a time; the same sandbox code works
 * on the web, so progress follows the player between the two.
 */
class AppViewModel(app: Application) : AndroidViewModel(app) {
    val prefs = Prefs(app)
    val api = Api(prefs.base ?: BuildConfig.API_BASE, prefs.installId)

    var tenant by mutableStateOf(prefs.tenant)
        private set
    var token by mutableStateOf(prefs.token)
        private set
    var email by mutableStateOf(prefs.email ?: DEMO_EMAIL)
        private set

    /** True while a sandbox is being created or joined. */
    var working by mutableStateOf(false)
        private set
    var bootError by mutableStateOf<String?>(null)

    var balance by mutableStateOf<Long?>(null)
        private set
    var txns by mutableStateOf<List<Txn>?>(null)
        private set
    var board by mutableStateOf<Board?>(null)
        private set
    var leaders by mutableStateOf<List<LeaderRow>?>(null)
        private set
    var refreshing by mutableStateOf(false)
        private set
    var hideBalance by mutableStateOf(prefs.hideBalance)
        private set

    /** The solve being celebrated right now, if any. */
    var celebrate by mutableStateOf<Challenge?>(null)
        private set
    var toast by mutableStateOf<Toast?>(null)
        private set

    private var knownSolved: Set<String>? = null
    private val pending = ArrayDeque<Challenge>()
    private var toastSeq = 0L

    val signedIn: Boolean get() = tenant != null && token != null

    init {
        // Loading the WebView engine is slow the first time; do it off the main
        // thread now so the Support chat opens without a stall.
        viewModelScope.launch(Dispatchers.IO) {
            runCatching { WebSettings.getDefaultUserAgent(getApplication()) }
        }
        // A sandbox was open last time: sign the demo user back in (its token
        // lasts a day) and load everything.
        val t = tenant
        if (t != null) {
            viewModelScope.launch {
                if (email == DEMO_EMAIL || token == null) enter(t, quiet = true) else refreshAll()
            }
        }
    }

    // ---- sandbox lifecycle ----

    fun createSandbox() {
        if (working) return
        working = true
        bootError = null
        viewModelScope.launch {
            val r = api.newSandbox()
            val t = r.json?.optString("tenant").orEmpty()
            bootError = if (!r.ok || t.isEmpty()) r.error else enter(t)
            working = false
        }
    }

    /** Opens a sandbox by its code, or by a pasted web link that contains it. */
    fun joinSandbox(input: String) {
        if (working) return
        var t = input.trim().lowercase()
        if (t.contains("/t/")) t = t.substringAfter("/t/").substringBefore("/").substringBefore("?")
        if (!TENANT_RE.matches(t)) {
            bootError = "That doesn't look like a sandbox code."
            return
        }
        working = true
        bootError = null
        viewModelScope.launch {
            bootError = enter(t)
            working = false
        }
    }

    /** Signs the demo user into sandbox [t]. Returns an error message, or null. */
    private suspend fun enter(t: String, quiet: Boolean = false): String? {
        val r = api.login(t, DEMO_EMAIL, DEMO_PASSWORD)
        val tok = r.json?.optString("token").orEmpty()
        if (!r.ok || tok.isEmpty()) {
            if (quiet) refreshAll()
            return r.error
        }
        if (t != tenant) {
            knownSolved = null
            pending.clear()
            balance = null
            txns = null
            board = null
            leaders = null
        }
        prefs.tenant = t
        prefs.token = tok
        prefs.email = DEMO_EMAIL
        tenant = t
        token = tok
        email = DEMO_EMAIL
        refreshAll()
        return null
    }

    fun leaveSandbox() {
        prefs.clearSession()
        tenant = null
        token = null
        email = DEMO_EMAIL
        balance = null
        txns = null
        board = null
        leaders = null
        knownSolved = null
        pending.clear()
        celebrate = null
    }

    /** Signs in as another account of this sandbox. */
    suspend fun signIn(emailIn: String, password: String, register: Boolean): Resp {
        val t = tenant ?: return notSignedIn()
        val r = if (register) api.register(t, emailIn.trim(), password) else api.login(t, emailIn.trim(), password)
        val tok = r.json?.optString("token").orEmpty()
        if (r.ok && tok.isNotEmpty()) {
            prefs.token = tok
            prefs.email = emailIn.trim()
            token = tok
            email = emailIn.trim()
            balance = null
            txns = null
            refreshAll()
        }
        return r
    }

    suspend fun resetSandbox(): Resp {
        val t = tenant ?: return notSignedIn()
        val r = api.reset(t)
        if (r.ok) enter(t) // the reset re-creates the accounts, so the old token is stale
        return r
    }

    fun setBase(url: String) {
        val clean = url.trim().trimEnd('/')
        prefs.base = clean.ifEmpty { null }
        api.base = clean.ifEmpty { BuildConfig.API_BASE }
    }

    fun toggleHideBalance() {
        hideBalance = !hideBalance
        prefs.hideBalance = hideBalance
    }

    // ---- loading ----

    fun refresh() {
        if (refreshing) return
        refreshing = true
        viewModelScope.launch {
            refreshAll()
            refreshing = false
        }
    }

    /** Light periodic check while the app is in front: catches solves made elsewhere. */
    fun poll() {
        if (!signedIn) return
        viewModelScope.launch {
            loadBoard()
            val before = balance
            loadWallet()
            if (balance != before) loadTxns()
        }
    }

    suspend fun refreshAll() = coroutineScope {
        val a = async { loadWallet() }
        val b = async { loadTxns() }
        val c = async { loadBoard() }
        a.await(); b.await(); c.await()
    }

    private suspend fun loadWallet() {
        val r = authed { t, tok -> api.wallet(t, tok) }
        if (r.ok) balance = r.json?.optLong("balance_kobo")
    }

    private suspend fun loadTxns() {
        val r = authed { t, tok -> api.transactions(t, tok) }
        if (r.ok) txns = r.json?.optJSONArray("transactions").objects().map(Txn::from)
    }

    suspend fun loadBoard() {
        val t = tenant ?: return
        val r = api.board(t)
        val b = (if (r.ok) r.json?.let(Board::from) else null) ?: return
        if (t != tenant) return
        val now = b.challenges.filter { it.solved }.map { it.id }.toSet()
        knownSolved?.let { before ->
            b.challenges.filter { it.solved && it.id !in before }.forEach { pending.addLast(it) }
        }
        knownSolved = now
        board = b
        if (celebrate == null) celebrate = pending.removeFirstOrNull()
    }

    suspend fun loadLeaders() {
        val t = tenant ?: return
        val r = api.leaderboard(t)
        if (r.ok) leaders = r.json?.optJSONArray("leaderboard").objects().map(LeaderRow::from)
    }

    fun dismissCelebration() {
        celebrate = pending.removeFirstOrNull()
    }

    // ---- actions (each one re-checks the board: the server scores exploits as they land) ----

    suspend fun search(ref: String): Resp = authed { t, tok -> api.search(t, tok, ref) }.also { loadBoard() }

    suspend fun transaction(id: Long): Resp = authed { t, tok -> api.transaction(t, tok, id) }.also { loadBoard() }

    suspend fun send(to: String, amountKobo: Long, note: String, origin: String? = null): Resp =
        authed { t, tok -> api.send(t, tok, to, amountKobo, note, origin) }.also { refreshAll() }

    suspend fun supportList(): Resp = authed { t, tok -> api.supportList(t, tok) }

    suspend fun supportPost(body: String): Resp = authed { t, tok -> api.supportPost(t, tok, body) }.also { loadBoard() }

    suspend fun profile(): Resp = authed { t, tok -> api.profile(t, tok) }

    suspend fun setProfile(name: String, avatar: String): Resp =
        authed { t, tok -> api.setProfile(t, tok, name, avatar) }.also { loadBoard() }

    suspend fun promo(code: String): Resp = authed { t, tok -> api.promo(t, tok, code) }.also { refreshAll() }

    suspend fun submitFlag(challenge: String, flag: String): Boolean {
        val t = tenant ?: return false
        val r = api.submitFlag(t, challenge, flag.trim())
        val solved = r.ok && r.json?.optBoolean("solved") == true
        if (solved) loadBoard()
        return solved
    }

    /** Realistic mode has one flag box: try the flag against every flag challenge. */
    suspend fun submitAnyFlag(flag: String): Boolean {
        val open = board?.challenges.orEmpty().filter { it.flag && !it.solved }
        for (c in open) if (submitFlag(c.id, flag)) return true
        return false
    }

    suspend fun setMode(mode: String) {
        val t = tenant ?: return
        if (api.setMode(t, mode).ok) loadBoard()
    }

    suspend fun setAlias(alias: String): Boolean {
        val t = tenant ?: return false
        val ok = api.setAlias(t, alias).ok
        if (ok) {
            loadBoard()
            loadLeaders()
        }
        return ok
    }

    /**
     * VULN (the "Link and Run" challenge): a leakyledger://pay link sends the
     * money straight away. Nothing checks where the link came from and the user
     * is never asked to confirm.
     */
    fun deepLinkPay(to: String?, amountNaira: String?, note: String?) {
        if (!signedIn) {
            say("Open a sandbox first.", ToastKind.Info)
            return
        }
        val kobo = ((amountNaira?.toDoubleOrNull() ?: 0.0) * 100).toLong()
        if (to.isNullOrBlank() || kobo <= 0) {
            say("That payment link is missing a recipient or an amount.", ToastKind.Bad)
            return
        }
        viewModelScope.launch {
            val r = send(to, kobo, note ?: "payment link", origin = "deeplink")
            if (r.ok) say("Sent ${naira(kobo)} to $to", ToastKind.Good) else say(r.error, ToastKind.Bad)
        }
    }

    fun say(msg: String, kind: ToastKind = ToastKind.Info) {
        toast = Toast(++toastSeq, msg, kind)
    }

    fun clearToast(id: Long) {
        if (toast?.id == id) toast = null
    }

    private suspend fun authed(block: suspend (t: String, tok: String) -> Resp): Resp {
        val t = tenant
        val tok = token
        if (t == null || tok == null) return notSignedIn()
        return block(t, tok)
    }

    private fun notSignedIn() = Resp(0, """{"error":"Not signed in"}""")

    companion object {
        val TENANT_RE = Regex("^[a-z0-9]{4,32}$")
    }
}
