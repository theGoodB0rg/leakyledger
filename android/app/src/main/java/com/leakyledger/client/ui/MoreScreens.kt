package com.leakyledger.client.ui

import android.annotation.SuppressLint
import android.content.Intent
import android.webkit.JavascriptInterface
import android.webkit.JsResult
import android.webkit.WebChromeClient
import android.webkit.WebView
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.AccountCircle
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Share
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.BuildConfig
import com.leakyledger.client.DEMO_EMAIL
import com.leakyledger.client.DEMO_PASSWORD
import com.leakyledger.client.Msg
import com.leakyledger.client.Prefs
import com.leakyledger.client.Resp
import com.leakyledger.client.ToastKind
import com.leakyledger.client.naira
import com.leakyledger.client.objects
import com.leakyledger.client.prettyJson
import kotlinx.coroutines.launch
import org.json.JSONObject

// ---------------------------------------------------------------- More

@Composable
fun MoreScreen(vm: AppViewModel, nav: Nav) {
    val ctx = LocalContext.current
    val clip = LocalClipboardManager.current
    val code = vm.tenant.orEmpty()
    val link = vm.api.base.trimEnd('/') + "/t/" + code
    var taps by remember { mutableStateOf(0) }

    TabPage(vm) {
        Enter(0) {
            Column {
                Text("More", style = T.title)
                Text("Signed in as ${vm.email}", style = T.small)
            }
        }
        Enter(1) {
            val shape = RoundedCornerShape(22.dp)
            Column(
                Modifier
                    .fillMaxWidth()
                    .clip(shape)
                    .background(Brush.linearGradient(listOf(C.Flag.copy(alpha = 0.16f), C.Panel, C.Mobile.copy(alpha = 0.1f))))
                    .border(1.dp, C.Flag.copy(alpha = 0.35f), shape)
                    .padding(18.dp),
            ) {
                Text("YOUR SANDBOX", style = T.label.copy(color = C.Flag))
                Spacer(Modifier.height(6.dp))
                Text(code, style = T.mono.copy(fontSize = 26.sp, fontWeight = FontWeight.Bold, letterSpacing = 2.sp))
                Spacer(Modifier.height(6.dp))
                Text("The same code opens this sandbox on the web. Score and money are shared.", style = T.small)
                Spacer(Modifier.height(14.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    GhostButton(
                        "Copy code",
                        onClick = {
                            clip.setText(AnnotatedString(code))
                            vm.say("Sandbox code copied.", ToastKind.Good)
                        },
                        icon = Glyph.Copy,
                    )
                    GhostButton(
                        "Share link",
                        onClick = {
                            val send = Intent(Intent.ACTION_SEND).setType("text/plain").putExtra(Intent.EXTRA_TEXT, link)
                            ctx.startActivity(Intent.createChooser(send, "Share your sandbox"))
                        },
                        color = C.Accent,
                        icon = Icons.Filled.Share,
                    )
                }
            }
        }
        Enter(2) {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                MenuRow(Icons.Filled.Person, C.Flag, "Profile", "Name and picture") { nav.push(Dest.Profile) }
                MenuRow(Glyph.Chat, C.Info, "Support", "Chat with an agent") { nav.push(Dest.Support) }
                MenuRow(Glyph.Gift, C.Good, "Rewards", "Promo codes and bonuses") { nav.push(Dest.Rewards) }
                MenuRow(Icons.Filled.AccountCircle, C.Accent, "Account", "Sign in as someone else, or register") { nav.push(Dest.Account) }
                MenuRow(Icons.Filled.Settings, C.Dim, "Settings", "Mode, server, reset") { nav.push(Dest.Settings) }
            }
        }
        Enter(3) {
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Spacer(Modifier.height(6.dp))
                // Seven taps on the version open a screen that should not have shipped.
                Text(
                    "LeakyLedger ${BuildConfig.VERSION_NAME}",
                    Modifier
                        .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) {
                            taps += 1
                            if (taps >= 7) {
                                taps = 0
                                nav.push(Dest.Diagnostics)
                            }
                        }
                        .padding(8.dp),
                    style = T.small.copy(color = C.Muted),
                )
                Text("A security lab. Built to be attacked.", style = T.small.copy(color = C.Muted, fontSize = 12.sp))
            }
        }
    }
}

@Composable
private fun MenuRow(icon: ImageVector, tint: Color, title: String, sub: String, onClick: () -> Unit) {
    Panel(Modifier.fillMaxWidth(), onClick = onClick, pad = 13.dp) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconBubble(icon, tint)
            Spacer(Modifier.width(13.dp))
            Column(Modifier.weight(1f)) {
                Text(title, style = T.h.copy(fontSize = 15.5.sp))
                Text(sub, style = T.small.copy(fontSize = 12.5.sp))
            }
            Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, null, tint = C.Muted)
        }
    }
}

@Composable
private fun Confirm(title: String, body: String, action: String, danger: Boolean, onYes: () -> Unit, onNo: () -> Unit) {
    AlertDialog(
        onDismissRequest = onNo,
        containerColor = C.Panel2,
        titleContentColor = C.Ink,
        textContentColor = C.Dim,
        title = { Text(title, fontWeight = FontWeight.SemiBold) },
        text = { Text(body) },
        confirmButton = { TextButton(onClick = onYes) { Text(action, color = if (danger) C.Bad else C.Accent, fontWeight = FontWeight.SemiBold) } },
        dismissButton = { TextButton(onClick = onNo) { Text("Cancel", color = C.Dim) } },
    )
}

private fun failText(r: Resp): String = listOf(r.error, r.detail).filter { it.isNotBlank() }.joinToString("\n\n")

// ---------------------------------------------------------------- Profile (SSRF)

@Composable
fun ProfileScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var name by remember { mutableStateOf("") }
    var avatar by remember { mutableStateOf("") }
    var loaded by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }
    var fetched by remember { mutableStateOf<JSONObject?>(null) }
    var failure by remember { mutableStateOf<Resp?>(null) }
    val guided = vm.board?.realistic == false

    LaunchedEffect(Unit) {
        val r = vm.profile()
        if (r.ok) {
            name = r.json?.optString("display_name").orEmpty()
            avatar = r.json?.optString("avatar").orEmpty()
        }
        loaded = true
    }

    SubScreen("Profile", onBack = { nav.pop() }, subtitle = vm.email) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                Modifier
                    .size(72.dp)
                    .clip(CircleShape)
                    .background(Brush.linearGradient(listOf(C.Flag, C.Info))),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    (name.ifBlank { vm.email }).take(1).uppercase(),
                    fontSize = 30.sp,
                    fontWeight = FontWeight.Bold,
                    color = Color.White,
                )
            }
            Spacer(Modifier.width(16.dp))
            Column {
                Text(name.ifBlank { "No name yet" }, style = T.h)
                Text(if (avatar.isBlank()) "No picture set" else "Picture: linked", style = T.small)
            }
        }
        if (!loaded) {
            Shimmer(Modifier.fillMaxWidth().height(58.dp))
            Shimmer(Modifier.fillMaxWidth().height(58.dp))
        } else {
            Field(name, { name = it.take(40) }, "Display name", placeholder = "How should we call you?", ime = ImeAction.Next)
            Field(
                avatar,
                { avatar = it.trim() },
                "Picture URL",
                placeholder = "https://example.com/me.png",
                keyboard = KeyboardType.Uri,
                mono = true,
            )
            Text("We fetch the picture from this address to check it before saving.", style = T.small)
        }
        if (guided) TargetHint("The server fetches whatever address you give it. Where could it be made to look?")

        val f = fetched
        Reveal(f != null) {
            if (f != null) {
                val internal = f.optString("reached").contains("internal")
                ServerSaid(
                    if (internal) "The picture fetcher reached something internal" else "Picture fetcher",
                    prettyJson(f),
                    color = if (internal) C.Bad else C.Good,
                )
            }
        }
        val bad = failure
        Reveal(bad != null) { if (bad != null) ServerSaid("Could not save · HTTP ${bad.code}", failText(bad)) }

        PrimaryButton(
            "Save profile",
            onClick = {
                focus.clearFocus()
                busy = true
                scope.launch {
                    val r = vm.setProfile(name, avatar)
                    busy = false
                    if (r.ok) {
                        failure = null
                        fetched = r.json?.optJSONObject("avatar_fetch")
                        vm.say("Profile saved.", ToastKind.Good)
                    } else {
                        failure = r
                    }
                }
            },
            loading = busy,
            enabled = loaded,
        )
    }
}

// ---------------------------------------------------------------- Support (stored XSS in a WebView)

/** VULN: handed to the chat WebView, so any script in a message can read the session token. */
private class Bridge(private val token: () -> String) {
    @JavascriptInterface
    fun getToken(): String = token()

    @JavascriptInterface
    fun appVersion(): String = BuildConfig.VERSION_NAME
}

private fun esc(s: String): String =
    s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace("\"", "&quot;")

private fun chatHtml(msgs: List<Msg>, me: String): String {
    val sb = StringBuilder()
    sb.append(
        """<!doctype html><html><head><meta name="viewport" content="width=device-width, initial-scale=1">
<style>
body{margin:0;padding:14px;background:#141821;color:#e8edf4;font:15px/1.45 Roboto,system-ui,sans-serif}
.m{max-width:84%;margin:0 0 10px;padding:10px 13px;border-radius:16px;overflow-wrap:anywhere;width:fit-content}
.me{margin-left:auto;background:#3a2c0e;border:1px solid #6b5216;border-bottom-right-radius:4px}
.them{background:#1a1f2b;border:1px solid #262c38;border-bottom-left-radius:4px}
.a{font-size:11px;color:#9aa4b2;margin-bottom:3px}
.empty{color:#6b7686;text-align:center;margin-top:48px}
img{max-width:100%}
</style></head><body>""",
    )
    if (msgs.isEmpty()) sb.append("""<div class="empty">No messages yet.<br>Say hello and an agent will answer.</div>""")
    for (m in msgs) {
        val mine = m.author == me
        sb.append("<div class=\"m ").append(if (mine) "me" else "them").append("\">")
        sb.append("<div class=\"a\">").append(esc(if (mine) "You" else m.author)).append("</div>")
        sb.append(m.body) // VULN: message bodies go into the page as raw HTML
        sb.append("</div>")
    }
    sb.append("<script>window.scrollTo(0, document.body.scrollHeight)</script></body></html>")
    return sb.toString()
}

@SuppressLint("SetJavaScriptEnabled", "JavascriptInterface")
@Composable
fun SupportScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var msgs by remember { mutableStateOf<List<Msg>?>(null) }
    var draft by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var scriptSaid by remember { mutableStateOf<String?>(null) }
    val guided = vm.board?.realistic == false

    LaunchedEffect(Unit) {
        val r = vm.supportList()
        msgs = r.json?.optJSONArray("messages").objects().map(Msg::from)
    }

    fun post() {
        val body = draft
        if (body.isBlank() || busy) return
        busy = true
        scope.launch {
            val r = vm.supportPost(body)
            busy = false
            if (r.ok) {
                draft = ""
                msgs = r.json?.optJSONArray("messages").objects().map(Msg::from)
            } else {
                vm.say(r.error, ToastKind.Bad)
            }
        }
    }

    SubScreen("Support", onBack = { nav.pop() }, subtitle = "Agents usually reply right away", scroll = false) {
        if (guided) TargetHint("The conversation is drawn as a web page inside the app. What else will it draw?")
        val shape = RoundedCornerShape(20.dp)
        Box(
            Modifier
                .weight(1f)
                .fillMaxWidth()
                .clip(shape)
                .background(C.Panel)
                .border(1.dp, C.Line, shape),
        ) {
            val list = msgs
            if (list == null) {
                Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Shimmer(Modifier.fillMaxWidth(0.7f).height(46.dp))
                    Shimmer(Modifier.fillMaxWidth(0.55f).height(46.dp))
                }
            } else {
                val html = chatHtml(list, vm.email)
                AndroidView(
                    modifier = Modifier.fillMaxSize(),
                    factory = { c ->
                        WebView(c).apply {
                            setBackgroundColor(0xFF141821.toInt())
                            settings.javaScriptEnabled = true // VULN: scripts in messages run
                            settings.allowFileAccess = false
                            settings.allowContentAccess = false
                            addJavascriptInterface(Bridge { vm.token.orEmpty() }, "LeakyBridge") // VULN
                            webChromeClient = object : WebChromeClient() {
                                override fun onJsAlert(view: WebView?, url: String?, message: String?, result: JsResult?): Boolean {
                                    scriptSaid = message ?: ""
                                    result?.confirm()
                                    return true
                                }
                            }
                        }
                    },
                    update = { wv ->
                        if (wv.tag != html) {
                            wv.tag = html
                            wv.loadDataWithBaseURL(vm.api.base, html, "text/html", "utf-8", null)
                        }
                    },
                )
            }
        }
        Row(verticalAlignment = Alignment.CenterVertically) {
            Field(
                draft,
                { draft = it },
                "Message",
                modifier = Modifier.weight(1f),
                placeholder = "Type a message",
                ime = ImeAction.Send,
                onIme = {
                    focus.clearFocus()
                    post()
                },
            )
            Spacer(Modifier.width(10.dp))
            Box(
                Modifier
                    .padding(top = 8.dp)
                    .size(52.dp)
                    .clip(CircleShape)
                    .background(Brush.linearGradient(listOf(C.Accent, C.AccentDeep)))
                    .pressable(enabled = !busy) {
                        focus.clearFocus()
                        post()
                    },
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.AutoMirrored.Filled.Send, "Send", tint = C.OnAccent, modifier = Modifier.size(22.dp))
            }
        }
    }

    val said = scriptSaid
    if (said != null) {
        AlertDialog(
            onDismissRequest = { scriptSaid = null },
            containerColor = C.Panel2,
            titleContentColor = C.Bad,
            textContentColor = C.Ink,
            title = { Text("A script ran inside the app", fontWeight = FontWeight.SemiBold) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("Code hidden in a chat message just executed in this screen. It said:", color = C.Dim, fontSize = 14.sp)
                    Text(said.take(600), style = T.mono)
                }
            },
            confirmButton = { TextButton(onClick = { scriptSaid = null }) { Text("Close", color = C.Accent) } },
        )
    }
}

// ---------------------------------------------------------------- Rewards (promo reuse)

@Composable
fun RewardsScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var code by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var times by remember { mutableStateOf(0) }
    var failure by remember { mutableStateOf<Resp?>(null) }
    val guided = vm.board?.realistic == false

    SubScreen("Rewards", onBack = { nav.pop() }, subtitle = "Balance " + (vm.balance?.let { naira(it) } ?: "…")) {
        val shape = RoundedCornerShape(24.dp)
        Column(
            Modifier
                .fillMaxWidth()
                .clip(shape)
                .background(Brush.linearGradient(listOf(Color(0xFF0E3B2C), C.Panel, Color(0xFF3A2C0E))))
                .border(1.dp, C.Good.copy(alpha = 0.4f), shape)
                .padding(20.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                IconBubble(Glyph.Gift, C.Good, size = 46.dp)
                Spacer(Modifier.width(12.dp))
                Column {
                    Text("WELCOME BONUS", style = T.label.copy(color = C.Good))
                    Text("₦500 on us", style = T.title)
                }
            }
            Spacer(Modifier.height(14.dp))
            Text("Use code", style = T.small)
            Text(
                "WELCOME50",
                Modifier.pressable { code = "WELCOME50" },
                style = T.mono.copy(fontSize = 24.sp, fontWeight = FontWeight.Bold, letterSpacing = 3.sp, color = C.Accent),
            )
            Spacer(Modifier.height(6.dp))
            Text("One per customer. Tap the code to fill it in.", style = T.small)
        }

        Field(code, { code = it.trim().uppercase().take(24) }, "Promo code", placeholder = "Enter a code", mono = true)
        if (guided) TargetHint("One per customer, the card says. Who is checking?")

        Reveal(times > 0) {
            Panel(Modifier.fillMaxWidth(), border = C.Good.copy(alpha = 0.45f)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    SuccessMark(Modifier.size(48.dp))
                    Spacer(Modifier.width(14.dp))
                    Column {
                        Text("₦500.00 added", style = T.h)
                        Text(
                            if (times == 1) "Bonus redeemed." else "Bonus redeemed $times times.",
                            style = T.small.copy(color = if (times > 1) C.Accent else C.Dim),
                        )
                    }
                }
            }
        }
        val bad = failure
        Reveal(bad != null) { if (bad != null) ServerSaid("Not redeemed · HTTP ${bad.code}", failText(bad)) }

        PrimaryButton(
            "Redeem",
            onClick = {
                focus.clearFocus()
                busy = true
                scope.launch {
                    val r = vm.promo(code)
                    busy = false
                    if (r.ok) {
                        failure = null
                        times = r.json?.optInt("times") ?: (times + 1)
                    } else {
                        failure = r
                    }
                }
            },
            loading = busy,
            enabled = code.isNotBlank(),
            icon = Glyph.Gift,
        )
    }
}

// ---------------------------------------------------------------- Account (sign in / register)

@Composable
fun AccountScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var email by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var failure by remember { mutableStateOf<Resp?>(null) }
    val guided = vm.board?.realistic == false

    fun go(register: Boolean, e: String = email, p: String = password) {
        if (busy) return
        focus.clearFocus()
        busy = true
        failure = null
        scope.launch {
            val r = vm.signIn(e, p, register)
            busy = false
            if (r.ok) {
                vm.say(if (register) "Account created. You are signed in." else "Signed in as $e", ToastKind.Good)
                nav.pop()
            } else {
                failure = r
            }
        }
    }

    SubScreen("Account", onBack = { nav.pop() }, subtitle = "Signed in as ${vm.email}") {
        Panel(Modifier.fillMaxWidth()) {
            Text("Accounts in this sandbox", style = T.h)
            Spacer(Modifier.height(6.dp))
            Text("Your sandbox has its own users. Sign in as another one, or register a new account.", style = T.small)
        }
        Field(email, { email = it.trim() }, "Email", placeholder = "name@leakyledger.lab", keyboard = KeyboardType.Email, ime = ImeAction.Next)
        Field(
            password,
            { password = it },
            "Password",
            keyboard = KeyboardType.Password,
            transform = PasswordVisualTransformation(),
            onIme = { go(false) },
        )
        if (guided) TargetHint("Registering sends a small JSON body. The server binds every field it finds in it.")

        val bad = failure
        Reveal(bad != null) { if (bad != null) ServerSaid("Sign-in failed · HTTP ${bad.code}", failText(bad)) }

        PrimaryButton("Sign in", onClick = { go(false) }, loading = busy, enabled = email.isNotBlank() && password.isNotBlank())
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            GhostButton(
                "Create account",
                onClick = { if (email.isNotBlank() && password.isNotBlank()) go(true) else vm.say("Enter an email and a password first.") },
                modifier = Modifier.weight(1f),
            )
            GhostButton("Demo account", onClick = { go(false, DEMO_EMAIL, DEMO_PASSWORD) }, modifier = Modifier.weight(1f), color = C.Accent)
        }
    }
}

// ---------------------------------------------------------------- Settings

@Composable
fun SettingsScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var base by remember { mutableStateOf(vm.prefs.base.orEmpty()) }
    var ask by remember { mutableStateOf<String?>(null) }
    val realistic = vm.board?.realistic == true

    SubScreen("Settings", onBack = { nav.pop() }) {
        SectionLabel("Challenge mode")
        ModeSwitch(realistic) { r -> scope.launch { vm.setMode(if (r) "realistic" else "guided") } }

        SectionLabel("Server")
        Field(base, { base = it.trim() }, "Lab address", placeholder = BuildConfig.API_BASE, keyboard = KeyboardType.Uri, mono = true)
        Text("Leave empty for the public lab. Point it at your own copy if you run one.", style = T.small)
        GhostButton(
            "Save address",
            onClick = {
                focus.clearFocus()
                vm.setBase(base)
                vm.say("Server address saved.", ToastKind.Good)
                vm.refresh()
            },
            color = C.Accent,
        )

        SectionLabel("Sandbox")
        Panel(Modifier.fillMaxWidth()) {
            Text("Reset sandbox", style = T.h)
            Text("Puts the accounts, balances and messages back to how they started. Your solves are kept.", style = T.small)
            Spacer(Modifier.height(12.dp))
            GhostButton("Reset", onClick = { ask = "reset" })
        }
        Panel(Modifier.fillMaxWidth()) {
            Text("Leave sandbox", style = T.h)
            Text("Signs this phone out. The sandbox stays on the server, so keep the code if you want to come back.", style = T.small)
            Spacer(Modifier.height(12.dp))
            GhostButton("Leave", onClick = { ask = "leave" }, color = C.Bad)
        }

        Text(
            "LeakyLedger is a deliberately vulnerable app for learning and practice. It holds no real money and no real personal data.",
            style = T.small.copy(color = C.Muted),
            textAlign = TextAlign.Center,
            modifier = Modifier.fillMaxWidth(),
        )
    }

    when (ask) {
        "reset" -> Confirm(
            "Reset this sandbox?",
            "Balances, accounts and support messages go back to the start. Solved challenges stay solved.",
            "Reset",
            danger = false,
            onYes = {
                ask = null
                scope.launch {
                    val r = vm.resetSandbox()
                    vm.say(if (r.ok) "Sandbox reset." else r.error, if (r.ok) ToastKind.Good else ToastKind.Bad)
                }
            },
            onNo = { ask = null },
        )
        "leave" -> Confirm(
            "Leave this sandbox?",
            "You will need the code ${vm.tenant.orEmpty()} to open it again.",
            "Leave",
            danger = true,
            onYes = {
                ask = null
                vm.leaveSandbox()
            },
            onNo = { ask = null },
        )
    }
}

// ---------------------------------------------------------------- Diagnostics (hidden)

/** VULN: an internal debug screen left in the build. Seven taps on the version open it. */
@Composable
fun DiagnosticsScreen(vm: AppViewModel, nav: Nav) {
    val clip = LocalClipboardManager.current
    val base = vm.api.base.trimEnd('/')
    val t = vm.tenant.orEmpty()
    SubScreen("Diagnostics", onBack = { nav.pop() }, subtitle = "Internal build tools. Not for release.") {
        Panel(Modifier.fillMaxWidth(), border = C.Mobile.copy(alpha = 0.4f)) {
            Text("BUILD", style = T.label.copy(color = C.Mobile))
            KeyValue("Version", "${BuildConfig.VERSION_NAME} (${BuildConfig.VERSION_CODE}) ${BuildConfig.BUILD_TYPE}", mono = true)
            KeyValue("API base", base, mono = true)
            KeyValue("App key", BuildConfig.APP_KEY, mono = true, valueColor = C.Accent)
            KeyValue("Sent as", "X-App-Key header, every request", mono = true)
        }
        Panel(Modifier.fillMaxWidth(), border = C.Mobile.copy(alpha = 0.4f)) {
            Text("PARTNER CONFIG", style = T.label.copy(color = C.Mobile))
            KeyValue("Endpoint", "GET $base/t/$t/api/partner/config", mono = true)
            KeyValue("Auth", "X-App-Key only", mono = true)
            KeyValue("Used by", "settlement jobs (not this app)")
        }
        Panel(Modifier.fillMaxWidth(), border = C.Mobile.copy(alpha = 0.4f)) {
            Text("SESSION", style = T.label.copy(color = C.Mobile))
            KeyValue("Sandbox", t, mono = true)
            KeyValue("User", vm.email, mono = true)
            KeyValue("Stored in", "shared_prefs/${Prefs.FILE}.xml (plain text)", mono = true)
            KeyValue("Token", vm.token.orEmpty(), mono = true)
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                GhostButton(
                    "Copy token",
                    onClick = {
                        clip.setText(AnnotatedString(vm.token.orEmpty()))
                        vm.say("Token copied.", ToastKind.Good)
                    },
                    icon = Glyph.Copy,
                )
                GhostButton(
                    "Copy app key",
                    onClick = {
                        clip.setText(AnnotatedString(BuildConfig.APP_KEY))
                        vm.say("App key copied.", ToastKind.Good)
                    },
                    color = C.Accent,
                    icon = Glyph.Copy,
                )
            }
        }
    }
}
