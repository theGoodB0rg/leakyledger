package com.leakyledger.client.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.Resp
import com.leakyledger.client.naira
import kotlinx.coroutines.launch

/** "12.5" -> 1250 kobo; anything unparsable -> 0. */
fun nairaToKobo(text: String): Long {
    val v = text.trim().replace(",", "").toBigDecimalOrNull() ?: return 0L
    return try {
        v.movePointRight(2).toLong()
    } catch (_: Exception) {
        0L
    }
}

private class Sent(val to: String, val kobo: Long, val balance: Long?)

@Composable
fun SendScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var to by remember { mutableStateOf("") }
    var amount by remember { mutableStateOf("") }
    var note by remember { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var failure by remember { mutableStateOf<Resp?>(null) }
    var sent by remember { mutableStateOf<Sent?>(null) }
    val kobo = nairaToKobo(amount)

    SubScreen("Send money", onBack = { nav.pop() }, subtitle = "Balance " + (vm.balance?.let { naira(it) } ?: "…")) {
        AnimatedContent(
            targetState = sent,
            transitionSpec = { (fadeIn(tween(260)) + scaleIn(tween(260), initialScale = 0.96f)) togetherWith fadeOut(tween(140)) },
            label = "send",
        ) { done ->
            if (done != null) {
                Panel(Modifier.fillMaxWidth(), border = C.Good.copy(alpha = 0.45f)) {
                    Column(Modifier.fillMaxWidth().padding(vertical = 10.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                        SuccessMark()
                        Spacer(Modifier.height(14.dp))
                        Text("Sent ${naira(done.kobo)}", style = T.title)
                        Spacer(Modifier.height(4.dp))
                        Text("to ${done.to}", style = T.small, textAlign = TextAlign.Center)
                        if (done.balance != null) {
                            Spacer(Modifier.height(12.dp))
                            Pill("New balance ${naira(done.balance)}", C.Good)
                        }
                        Spacer(Modifier.height(18.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            GhostButton("Send again", onClick = {
                                sent = null
                                amount = ""
                                note = ""
                            })
                            GhostButton("Done", onClick = { nav.pop() }, color = C.Accent)
                        }
                    }
                }
            } else {
                Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    Field(to, { to = it.trim() }, "Recipient email", placeholder = "name@leakyledger.lab", keyboard = KeyboardType.Email, ime = ImeAction.Next)
                    Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        for (who in listOf("victim@leakyledger.lab", "admin@leakyledger.lab")) {
                            val shape = RoundedCornerShape(999.dp)
                            Text(
                                who,
                                Modifier
                                    .clip(shape)
                                    .background(C.Panel)
                                    .border(1.dp, if (to == who) C.Accent else C.Line, shape)
                                    .pressable { to = who }
                                    .padding(horizontal = 12.dp, vertical = 7.dp),
                                style = T.small.copy(color = if (to == who) C.Accent else C.Dim, fontSize = 12.sp),
                            )
                        }
                    }
                    Field(
                        amount,
                        { v -> amount = v.filter { it.isDigit() || it == '.' }.take(12) },
                        "Amount (₦)",
                        placeholder = "0.00",
                        keyboard = KeyboardType.Decimal,
                        ime = ImeAction.Next,
                    )
                    Field(note, { note = it.take(120) }, "Note (optional)", placeholder = "What is it for?")

                    val f = failure
                    Reveal(f != null) {
                        if (f != null) {
                            ServerSaid(
                                "Transfer failed · HTTP ${f.code}",
                                listOf(f.error, f.detail).filter { it.isNotBlank() }.joinToString("\n\n"),
                            )
                        }
                    }

                    PrimaryButton(
                        if (kobo > 0) "Send ${naira(kobo)}" else "Send",
                        onClick = {
                            focus.clearFocus()
                            busy = true
                            failure = null
                            scope.launch {
                                val r = vm.send(to, kobo, note)
                                busy = false
                                if (r.ok) {
                                    sent = Sent(to, kobo, r.json?.optLong("balance_kobo"))
                                } else {
                                    failure = r
                                }
                            }
                        },
                        loading = busy,
                        enabled = to.isNotBlank() && kobo > 0,
                        icon = Icons.AutoMirrored.Filled.Send,
                    )
                    Text(
                        "Transfers inside your sandbox are instant and cannot be undone. It is play money.",
                        style = T.small.copy(color = C.Muted, fontWeight = FontWeight.Normal),
                    )
                }
            }
        }
    }
}
