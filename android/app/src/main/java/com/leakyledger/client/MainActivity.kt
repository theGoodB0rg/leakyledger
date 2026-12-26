package com.leakyledger.client

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent { MaterialTheme(colorScheme = darkColorScheme()) { App() } }
    }
}

private fun naira(kobo: Long): String {
    val neg = kobo < 0
    val k = if (neg) -kobo else kobo
    val whole = (k / 100).toString().reversed().chunked(3).joinToString(",").reversed()
    return (if (neg) "-" else "") + "₦" + whole + "." + (k % 100).toString().padStart(2, '0')
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun App() {
    val ctx = LocalContext.current
    val prefs = remember { Prefs(ctx) }
    val api = remember { Api(prefs.base ?: BuildConfig.API_BASE) }
    val scope = rememberCoroutineScope()
    var token by remember { mutableStateOf(prefs.token) }
    var base by remember { mutableStateOf(prefs.base ?: BuildConfig.API_BASE) }
    var email by remember { mutableStateOf(prefs.email ?: "you@leakyledger.lab") }
    var password by remember { mutableStateOf("password") }
    var balance by remember { mutableStateOf(0L) }
    var txns by remember { mutableStateOf(listOf<String>()) }
    var toEmail by remember { mutableStateOf("") }
    var amount by remember { mutableStateOf("") }
    var error by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }

    fun refresh() {
        val t = token ?: return
        scope.launch {
            try {
                balance = api.wallet(t)
                val arr = api.transactions(t)
                txns = (0 until arr.length()).map { i ->
                    val o = arr.getJSONObject(i)
                    val sign = if (o.optString("Kind") == "debit") "-" else "+"
                    "$sign${naira(o.optLong("AmountKobo"))}  ·  ${o.optString("Counterpart")}  ${o.optString("Note")}"
                }
            } catch (e: Exception) {
                error = e.message
            }
        }
    }

    Scaffold(topBar = { TopAppBar(title = { Text("LeakyLedger") }) }) { pad ->
        Column(
            Modifier.padding(pad).padding(20.dp).verticalScroll(rememberScrollState()),
            verticalArrangement = Arrangement.spacedBy(14.dp),
        ) {
            Text("Demo client for the LeakyLedger lab. Intentionally insecure.",
                style = MaterialTheme.typography.bodySmall)
            error?.let { Text("Error: $it", color = MaterialTheme.colorScheme.error) }

            if (token == null) {
                OutlinedTextField(base, { base = it }, label = { Text("Server") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(email, { email = it }, label = { Text("Email") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(password, { password = it }, label = { Text("Password") }, modifier = Modifier.fillMaxWidth())
                Button(
                    enabled = !busy,
                    onClick = {
                        error = null; busy = true; api.base = base.trim()
                        scope.launch {
                            try {
                                val t = api.login(email.trim(), password)
                                prefs.token = t; prefs.email = email.trim(); prefs.base = api.base
                                token = t
                                refresh()
                            } catch (e: Exception) {
                                error = e.message
                            } finally {
                                busy = false
                            }
                        }
                    },
                    modifier = Modifier.fillMaxWidth(),
                ) { if (busy) CircularProgressIndicator(Modifier.padding(end = 8.dp)); Text("Log in") }
            } else {
                ElevatedCard {
                    Column(Modifier.padding(18.dp)) {
                        Text("Balance", style = MaterialTheme.typography.labelMedium)
                        Text(naira(balance), style = MaterialTheme.typography.headlineMedium)
                        Text(email, style = MaterialTheme.typography.bodySmall)
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    TextButton(onClick = { refresh() }) { Text("Refresh") }
                    TextButton(onClick = { prefs.clear(); token = null; txns = emptyList() }) { Text("Log out") }
                }

                Text("Send money", style = MaterialTheme.typography.titleMedium)
                OutlinedTextField(toEmail, { toEmail = it }, label = { Text("To (email)") }, modifier = Modifier.fillMaxWidth())
                OutlinedTextField(amount, { amount = it }, label = { Text("Amount (₦)") }, modifier = Modifier.fillMaxWidth())
                Button(
                    onClick = {
                        val t = token ?: return@Button
                        val kobo = ((amount.toDoubleOrNull() ?: 0.0) * 100).toLong()
                        error = null
                        scope.launch {
                            try {
                                api.send(t, toEmail.trim(), kobo)
                                toEmail = ""; amount = ""; refresh()
                            } catch (e: Exception) {
                                error = e.message
                            }
                        }
                    },
                    modifier = Modifier.fillMaxWidth(),
                ) { Text("Send") }

                Text("Transactions", style = MaterialTheme.typography.titleMedium)
                if (txns.isEmpty()) {
                    Text("None yet.", style = MaterialTheme.typography.bodySmall)
                } else {
                    txns.forEach { line ->
                        Text(line, fontFamily = FontFamily.Monospace, style = MaterialTheme.typography.bodySmall)
                    }
                }
            }
        }
    }

    // Initial load if already logged in.
    LaunchedEffect(token) {
        if (token != null) refresh()
    }
}
