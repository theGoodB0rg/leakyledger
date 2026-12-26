package com.leakyledger.client.ui

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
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
import androidx.compose.material.icons.filled.Person
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.Txn
import com.leakyledger.client.naira
import com.leakyledger.client.timeAgo
import java.time.LocalTime

private fun greeting(): String = when (LocalTime.now().hour) {
    in 5..11 -> "Good morning"
    in 12..16 -> "Good afternoon"
    else -> "Good evening"
}

@Composable
fun HomeScreen(vm: AppViewModel, nav: Nav) {
    val board = vm.board
    TabPage(vm) {
        Enter(0) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(greeting(), style = T.small)
                    Text(
                        board?.alias?.ifBlank { null } ?: vm.email.substringBefore("@"),
                        style = T.title,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                ScoreChip(board?.score, board?.maxScore) { nav.go(Tab.Hack) }
            }
        }
        Enter(1) { WalletCard(vm) }
        Enter(2) {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                Quick(Icons.AutoMirrored.Filled.Send, "Send", C.Accent) { nav.push(Dest.Send) }
                Quick(Glyph.Gift, "Rewards", C.Good) { nav.push(Dest.Rewards) }
                Quick(Glyph.Chat, "Support", C.Info) { nav.push(Dest.Support) }
                Quick(Icons.Filled.Person, "Profile", C.Flag) { nav.push(Dest.Profile) }
            }
        }
        Enter(3) { MissionCard(vm, nav) }
        Enter(4) {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    SectionLabel("Recent activity", Modifier.weight(1f))
                    Text(
                        "See all",
                        Modifier
                            .clip(RoundedCornerShape(8.dp))
                            .pressable { nav.go(Tab.Activity) }
                            .padding(horizontal = 6.dp, vertical = 4.dp),
                        style = T.small.copy(color = C.Accent, fontWeight = FontWeight.SemiBold),
                    )
                }
                val txns = vm.txns
                when {
                    txns == null -> repeat(3) { Shimmer(Modifier.fillMaxWidth().height(64.dp)) }
                    txns.isEmpty() -> Panel(Modifier.fillMaxWidth()) {
                        Text("Nothing here yet. Send some money to get started.", style = T.small)
                    }
                    else -> txns.take(5).forEach { t -> TxnRow(t) { nav.push(Dest.TxnDetail(t.id)) } }
                }
            }
        }
    }
}

@Composable
private fun ScoreChip(score: Int?, max: Int?, onClick: () -> Unit) {
    val shape = RoundedCornerShape(999.dp)
    Row(
        Modifier
            .clip(shape)
            .background(C.Flag.copy(alpha = 0.12f))
            .border(1.dp, C.Flag.copy(alpha = 0.4f), shape)
            .pressable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Glyph.Flag, null, tint = C.Flag, modifier = Modifier.size(15.dp))
        Spacer(Modifier.width(6.dp))
        val shown = rollingLong((score ?: 0).toLong(), 700)
        Text(
            if (score == null) "—" else "$shown / ${max ?: 0}",
            color = C.Ink,
            fontSize = 13.sp,
            fontWeight = FontWeight.SemiBold,
        )
    }
}

@Composable
private fun WalletCard(vm: AppViewModel) {
    val shape = RoundedCornerShape(28.dp)
    val inf = rememberInfiniteTransition(label = "sheen")
    val sheen by inf.animateFloat(
        initialValue = -0.6f,
        targetValue = 1.8f,
        animationSpec = infiniteRepeatable(tween(5200, easing = LinearEasing), RepeatMode.Restart),
        label = "x",
    )
    val balance = vm.balance
    val shown = rollingLong(balance ?: 0L)
    Box(
        Modifier
            .fillMaxWidth()
            .height(200.dp)
            .clip(shape)
            .background(Brush.linearGradient(listOf(Color(0xFF33246A), Color(0xFF161A29), Color(0xFF45330C))))
            .border(1.dp, Brush.linearGradient(listOf(C.Flag.copy(alpha = 0.55f), Color.Transparent, C.Accent.copy(alpha = 0.55f))), shape)
            .drawBehind {
                val w = size.width
                drawRect(
                    brush = Brush.linearGradient(
                        listOf(Color.Transparent, Color.White.copy(alpha = 0.07f), Color.Transparent),
                        start = Offset(w * sheen - w * 0.25f, 0f),
                        end = Offset(w * sheen + w * 0.25f, size.height),
                    ),
                )
                // faint rings, like a card's guilloche
                drawCircle(Color.White.copy(alpha = 0.035f), radius = w * 0.42f, center = Offset(w * 0.95f, size.height * 0.05f))
                drawCircle(Color.White.copy(alpha = 0.03f), radius = w * 0.26f, center = Offset(w * 0.95f, size.height * 0.05f))
            },
    ) {
        Column(Modifier.fillMaxSize().padding(22.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("AVAILABLE BALANCE", style = T.label.copy(color = C.Dim), modifier = Modifier.weight(1f))
                Box(
                    Modifier
                        .size(36.dp)
                        .clip(CircleShape)
                        .background(Color.White.copy(alpha = 0.06f))
                        .pressable { vm.toggleHideBalance() },
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(Glyph.Eye, "Show or hide balance", tint = if (vm.hideBalance) C.Muted else C.Ink, modifier = Modifier.size(18.dp))
                }
            }
            Spacer(Modifier.height(6.dp))
            if (balance == null) {
                Shimmer(Modifier.width(190.dp).height(44.dp))
            } else {
                Text(
                    if (vm.hideBalance) "₦ ••••••" else naira(shown),
                    style = T.display.copy(fontSize = 38.sp),
                    maxLines = 1,
                )
            }
            Spacer(Modifier.weight(1f))
            Row(verticalAlignment = Alignment.Bottom) {
                Column(Modifier.weight(1f)) {
                    Text("LeakyLedger Wallet", style = T.h.copy(fontSize = 14.sp))
                    Text(vm.email, style = T.mono.copy(color = C.Dim, fontSize = 12.sp), maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                LeakyMark(34.dp)
            }
        }
    }
}

@Composable
private fun Quick(icon: ImageVector, label: String, tint: Color, onClick: () -> Unit) {
    Column(
        Modifier
            .clip(RoundedCornerShape(18.dp))
            .pressable(onClick = onClick)
            .padding(horizontal = 6.dp, vertical = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(
            Modifier
                .size(60.dp)
                .clip(RoundedCornerShape(20.dp))
                .background(C.Panel)
                .border(1.dp, C.Line, RoundedCornerShape(20.dp)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, null, tint = tint, modifier = Modifier.size(25.dp))
        }
        Spacer(Modifier.height(7.dp))
        Text(label, style = T.small.copy(color = C.Ink, fontSize = 12.5.sp))
    }
}

@Composable
private fun MissionCard(vm: AppViewModel, nav: Nav) {
    val b = vm.board
    if (b == null) {
        Shimmer(Modifier.fillMaxWidth().height(108.dp), radius = 20.dp)
        return
    }
    val frac = if (b.maxScore > 0) b.score.toFloat() / b.maxScore else 0f
    val next = b.challenges.firstOrNull { !it.solved && it.unlocked }
    Panel(Modifier.fillMaxWidth(), onClick = { nav.go(Tab.Hack) }) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            ScoreRing(frac, Modifier.size(66.dp), stroke = 7.dp) {
                Text("${(frac * 100).toInt()}%", fontSize = 14.sp, fontWeight = FontWeight.Bold, color = C.Ink)
            }
            Spacer(Modifier.width(16.dp))
            Column(Modifier.weight(1f)) {
                Text("Mission progress", style = T.h)
                Text("${b.solved} of ${b.total} solved · ${b.score} pts", style = T.small)
                Spacer(Modifier.height(8.dp))
                when {
                    b.solved == b.total -> Pill("All clear. Nice work.", C.Good)
                    b.realistic || next == null -> Pill("Realistic mode: no hints", C.Muted)
                    else -> Row(verticalAlignment = Alignment.CenterVertically) {
                        Text("Next: ", style = T.small)
                        Text(
                            next.title,
                            style = T.small.copy(color = categoryColor(next.category), fontWeight = FontWeight.SemiBold),
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
            }
            Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, null, tint = C.Muted)
        }
    }
}

/** "user:2" -> "user #2" */
private fun who(counterpart: String): String =
    if (counterpart.startsWith("user:")) "user #" + counterpart.removePrefix("user:") else counterpart.ifBlank { "wallet" }

fun txnTitle(t: Txn): String = when {
    t.note.isNotBlank() && t.note != "payment link" -> t.note.replaceFirstChar { it.uppercase() }
    t.isCredit -> "From ${who(t.counterpart)}"
    else -> "To ${who(t.counterpart)}"
}

/** "+ ₦500.00" / "− ₦125.50": a thin space keeps the sign off the currency mark. */
fun signed(t: Txn): String = (if (t.isCredit) "+" else "−") + "\u2009" + naira(t.amountKobo)

@Composable
fun TxnRow(t: Txn, onClick: () -> Unit) {
    Panel(Modifier.fillMaxWidth(), onClick = onClick, pad = 12.dp) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconBubble(if (t.isCredit) Glyph.ArrowDown else Glyph.ArrowUp, if (t.isCredit) C.Good else C.Bad)
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(txnTitle(t), style = T.body.copy(fontWeight = FontWeight.Medium), maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(
                    listOf("#${t.id}", who(t.counterpart), timeAgo(t.createdAt)).filter { it.isNotBlank() }.joinToString(" · "),
                    style = T.small.copy(fontSize = 12.sp),
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Spacer(Modifier.width(8.dp))
            Text(
                signed(t),
                color = if (t.isCredit) C.Good else C.Ink,
                fontSize = 15.sp,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
            )
        }
    }
}
