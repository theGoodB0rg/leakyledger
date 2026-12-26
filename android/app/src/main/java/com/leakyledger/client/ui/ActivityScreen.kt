package com.leakyledger.client.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowLeft
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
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
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.Resp
import com.leakyledger.client.Txn
import com.leakyledger.client.fullTime
import com.leakyledger.client.naira
import com.leakyledger.client.objects
import kotlinx.coroutines.launch

@Composable
fun ActivityScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var query by remember { mutableStateOf("") }
    var searched by remember { mutableStateOf<String?>(null) }
    var results by remember { mutableStateOf<List<Txn>?>(null) }
    var failure by remember { mutableStateOf<Resp?>(null) }
    var busy by remember { mutableStateOf(false) }
    var lookup by remember { mutableStateOf("") }
    val guided = vm.board?.realistic == false

    fun runSearch() {
        val q = query
        if (q.isBlank() || busy) return
        focus.clearFocus()
        busy = true
        scope.launch {
            val r = vm.search(q)
            busy = false
            searched = q
            if (r.ok) {
                results = r.json?.optJSONArray("transactions").objects().map(Txn::from)
                failure = null
            } else {
                results = null
                failure = r
            }
        }
    }

    fun clearSearch() {
        query = ""
        searched = null
        results = null
        failure = null
    }

    TabPage(vm) {
        Enter(0) {
            Column {
                Text("Activity", style = T.title)
                Text("Every movement on your wallet.", style = T.small)
            }
        }
        Enter(1) {
            Field(
                query,
                { query = it },
                "Search by reference",
                placeholder = "e.g. WELCOME50",
                ime = ImeAction.Search,
                onIme = { runSearch() },
                leading = { Icon(Icons.Filled.Search, null, tint = C.Muted) },
                trailing = {
                    when {
                        busy -> CircularProgressIndicator(Modifier.size(18.dp), color = C.Accent, strokeWidth = 2.dp)
                        query.isNotEmpty() -> Icon(
                            Icons.Filled.Close,
                            "Clear",
                            tint = C.Muted,
                            modifier = Modifier
                                .clip(CircleShape)
                                .pressable { clearSearch() }
                                .padding(6.dp),
                        )
                    }
                },
            )
        }
        Enter(2) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Field(
                    lookup,
                    { v -> lookup = v.filter { it.isDigit() }.take(9) },
                    "Receipt number",
                    modifier = Modifier.weight(1f),
                    placeholder = "e.g. 3",
                    keyboard = KeyboardType.Number,
                    onIme = { lookup.toLongOrNull()?.let { nav.push(Dest.TxnDetail(it)) } },
                )
                Spacer(Modifier.width(10.dp))
                GhostButton(
                    "Open",
                    onClick = {
                        focus.clearFocus()
                        lookup.toLongOrNull()?.let { nav.push(Dest.TxnDetail(it)) }
                    },
                    modifier = Modifier.padding(top = 8.dp),
                    color = C.Accent,
                )
            }
        }
        if (guided) {
            Enter(3) { TargetHint("Two challenges hide on this screen: one in the search box, one in the receipt numbers.") }
        }

        val f = failure
        Reveal(f != null) {
            if (f != null) {
                // VULN (disclosure): the app shows whatever the server said, including its internals.
                ServerSaid(
                    "Search failed · HTTP ${f.code}",
                    listOf(f.error, f.detail).filter { it.isNotBlank() }.joinToString("\n\n"),
                )
            }
        }

        val list = results ?: vm.txns
        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            SectionLabel(
                when {
                    searched != null && results != null -> "${results?.size ?: 0} result(s) for \"$searched\""
                    else -> "All transactions"
                },
            )
            when {
                list == null -> repeat(4) { Shimmer(Modifier.fillMaxWidth().height(64.dp)) }
                list.isEmpty() -> Panel(Modifier.fillMaxWidth()) { Text("No transactions match.", style = T.small) }
                else -> list.forEach { t -> TxnRow(t) { nav.push(Dest.TxnDetail(t.id)) } }
            }
        }
    }
}

@Composable
fun TxnDetailScreen(vm: AppViewModel, nav: Nav, startId: Long) {
    var id by remember { mutableStateOf(startId) }
    var resp by remember { mutableStateOf<Resp?>(null) }
    var loading by remember { mutableStateOf(true) }
    val myUserId = vm.txns?.firstOrNull()?.userId
    val guided = vm.board?.realistic == false

    LaunchedEffect(id) {
        loading = true
        resp = vm.transaction(id)
        loading = false
    }

    SubScreen("Receipt #$id", onBack = { nav.pop() }, subtitle = "Transaction details") {
        AnimatedContent(
            targetState = if (loading) null else resp,
            transitionSpec = { fadeIn(tween(220)) togetherWith fadeOut(tween(120)) },
            label = "txn",
        ) { r ->
            Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                when {
                    r == null -> {
                        Shimmer(Modifier.fillMaxWidth().height(150.dp), radius = 20.dp)
                        Shimmer(Modifier.fillMaxWidth().height(220.dp), radius = 20.dp)
                    }
                    r.ok && r.json != null -> {
                        val t = Txn.from(r.json!!)
                        val foreign = myUserId != null && t.userId != myUserId
                        Panel(Modifier.fillMaxWidth(), border = if (foreign && guided) C.Bad.copy(alpha = 0.5f) else C.Line) {
                            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                                IconBubble(if (t.isCredit) Glyph.ArrowDown else Glyph.ArrowUp, if (t.isCredit) C.Good else C.Bad, size = 52.dp)
                                Spacer(Modifier.height(12.dp))
                                Text(
                                    signed(t),
                                    style = T.display.copy(fontSize = 32.sp, color = if (t.isCredit) C.Good else C.Ink),
                                )
                                Spacer(Modifier.height(4.dp))
                                Text(txnTitle(t), style = T.small)
                                if (foreign && guided) {
                                    Spacer(Modifier.height(10.dp))
                                    Pill("Not your receipt: it belongs to user #${t.userId}", C.Bad)
                                }
                            }
                        }
                        Panel(Modifier.fillMaxWidth()) {
                            KeyValue("Receipt", "#${t.id}", mono = true)
                            KeyValue("Type", t.kind.replaceFirstChar { it.uppercase() })
                            KeyValue("Account", "user #${t.userId}", mono = true)
                            KeyValue("Counterparty", t.counterpart.ifBlank { "—" }, mono = true)
                            KeyValue("Reference", t.reference.ifBlank { "—" }, mono = true)
                            KeyValue("Note", t.note.ifBlank { "—" })
                            KeyValue("When", fullTime(t.createdAt))
                        }
                    }
                    else -> ServerSaid(
                        "Could not load receipt · HTTP ${r.code}",
                        listOf(r.error, r.detail).filter { it.isNotBlank() }.joinToString("\n\n"),
                    )
                }
            }
        }
        // The arrows simply ask for the next number up or down.
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            GhostButton("Previous", onClick = { if (id > 1) id -= 1 }, modifier = Modifier.weight(1f), icon = Icons.AutoMirrored.Filled.KeyboardArrowLeft)
            GhostButton("Next", onClick = { id += 1 }, modifier = Modifier.weight(1f), icon = Icons.AutoMirrored.Filled.KeyboardArrowRight)
        }
        Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
            Text("Receipts are numbered in order.", style = T.small.copy(color = C.Muted, fontWeight = FontWeight.Normal))
        }
    }
}
