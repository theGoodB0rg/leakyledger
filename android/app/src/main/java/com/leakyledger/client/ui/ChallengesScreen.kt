package com.leakyledger.client.ui

import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.border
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.Board
import com.leakyledger.client.Challenge
import kotlinx.coroutines.launch

@Composable
fun ChallengesScreen(vm: AppViewModel, nav: Nav) {
    val scope = rememberCoroutineScope()
    val b = vm.board
    var open by rememberSaveable { mutableStateOf<String?>(null) }

    TabPage(vm) {
        Enter(0) {
            Column {
                Text("Hack the wallet", style = T.title)
                Text("Every exploit that lands is detected and scored.", style = T.small)
            }
        }
        if (b == null) {
            Shimmer(Modifier.fillMaxWidth().height(150.dp), radius = 20.dp)
            repeat(4) { Shimmer(Modifier.fillMaxWidth().height(72.dp), radius = 20.dp) }
            return@TabPage
        }
        Enter(1) { ScoreHeader(b) }
        Enter(2) {
            ModeSwitch(b.realistic) { realistic ->
                scope.launch { vm.setMode(if (realistic) "realistic" else "guided") }
            }
        }

        if (b.realistic) {
            Enter(3) { RealisticBoard(vm, b) }
        } else {
            val byId = b.challenges.associateBy { it.id }
            var i = 3
            for (cat in b.challenges.map { it.category }.distinct()) {
                val color = categoryColor(cat)
                val inCat = b.challenges.filter { it.category == cat }
                Enter(i++) {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Box(Modifier.size(8.dp).clip(CircleShape).background(color))
                            Spacer(Modifier.width(8.dp))
                            SectionLabel(categoryLabel(cat), Modifier.weight(1f))
                            Text("${inCat.count { it.solved }}/${inCat.size}", style = T.label)
                        }
                        for (c in inCat) {
                            ChallengeCard(
                                vm = vm,
                                c = c,
                                expanded = open == c.id,
                                needs = c.requires.filter { byId[it]?.solved != true }.mapNotNull { byId[it]?.title },
                                onToggle = { open = if (open == c.id) null else c.id },
                                onGo = { dest -> nav.push(dest) },
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ScoreHeader(b: Board) {
    val frac = if (b.maxScore > 0) b.score.toFloat() / b.maxScore else 0f
    Panel(Modifier.fillMaxWidth(), pad = 18.dp) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            ScoreRing(frac, Modifier.size(104.dp), stroke = 10.dp) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Text("${rollingLong(b.score.toLong(), 800)}", fontSize = 26.sp, fontWeight = FontWeight.Bold, color = C.Ink)
                    Text("of ${b.maxScore}", style = T.small.copy(fontSize = 11.sp))
                }
            }
            Spacer(Modifier.width(18.dp))
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text("${b.solved} of ${b.total} solved", style = T.h)
                Bar(if (b.total > 0) b.solved.toFloat() / b.total else 0f)
                Text(
                    when {
                        b.solved == 0 -> "Nothing broken yet. Start with an easy one."
                        b.solved == b.total -> "Clean sweep. The wallet never stood a chance."
                        else -> "${b.total - b.solved} to go. Solves unlock harder targets."
                    },
                    style = T.small,
                )
            }
        }
    }
}

@Composable
fun ModeSwitch(realistic: Boolean, onChange: (Boolean) -> Unit) {
    val shape = RoundedCornerShape(16.dp)
    Row(
        Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(C.Panel)
            .border(1.dp, C.Line, shape)
            .padding(4.dp),
    ) {
        for ((label, sub, value) in listOf(Triple("Guided", "briefs and hints", false), Triple("Realistic", "no help at all", true))) {
            val on = realistic == value
            val a by animateFloatAsState(if (on) 1f else 0f, spring(stiffness = Spring.StiffnessMediumLow), label = "mode")
            Column(
                Modifier
                    .weight(1f)
                    .clip(RoundedCornerShape(12.dp))
                    .background(C.Accent.copy(alpha = 0.16f * a))
                    .pressable { if (!on) onChange(value) }
                    .padding(vertical = 9.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(label, color = if (on) C.Accent else C.Dim, fontSize = 14.sp, fontWeight = FontWeight.SemiBold)
                Text(sub, style = T.small.copy(fontSize = 11.sp, color = C.Muted))
            }
        }
    }
}

@Composable
private fun StateDot(c: Challenge) {
    val (bg, fg, icon) = when {
        c.solved -> Triple(C.Good.copy(alpha = 0.16f), C.Good, Icons.Filled.Check)
        !c.unlocked -> Triple(C.Line, C.Muted, Icons.Filled.Lock)
        else -> Triple(categoryColor(c.category).copy(alpha = 0.14f), categoryColor(c.category), Glyph.Terminal)
    }
    Box(Modifier.size(40.dp).clip(CircleShape).background(bg), contentAlignment = Alignment.Center) {
        Icon(icon, null, tint = fg, modifier = Modifier.size(19.dp))
    }
}

@Composable
private fun ChallengeCard(
    vm: AppViewModel,
    c: Challenge,
    expanded: Boolean,
    needs: List<String>,
    onToggle: () -> Unit,
    onGo: (Dest) -> Unit,
) {
    val color = categoryColor(c.category)
    val turn by animateFloatAsState(if (expanded) 180f else 0f, label = "chev")
    val shape = RoundedCornerShape(20.dp)
    Column(
        Modifier
            .fillMaxWidth()
            .graphicsLayer { alpha = if (c.unlocked || c.solved) 1f else 0.62f }
            .clip(shape)
            .background(C.Panel)
            .border(1.dp, if (c.solved) C.Good.copy(alpha = 0.4f) else if (expanded) color.copy(alpha = 0.5f) else C.Line, shape)
            .animateContentSize(spring(dampingRatio = 0.85f, stiffness = Spring.StiffnessMediumLow)),
    ) {
        Row(
            Modifier
                .fillMaxWidth()
                .pressable(onClick = onToggle)
                .padding(14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            StateDot(c)
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(c.title, style = T.h.copy(fontSize = 15.5.sp))
                Spacer(Modifier.height(4.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                    Pill(c.difficulty, difficultyColor(c.difficulty))
                    Pill("${c.points} pts", C.Accent)
                    if (c.flag) Pill("flag", C.Flag)
                }
            }
            Icon(
                Icons.Filled.KeyboardArrowDown,
                null,
                tint = C.Muted,
                modifier = Modifier.graphicsLayer { rotationZ = turn },
            )
        }
        if (expanded) {
            Column(Modifier.padding(start = 14.dp, end = 14.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                if (!c.unlocked && !c.solved) {
                    Text("Locked. Solve ${needs.joinToString(" and ")} first.", style = T.small.copy(color = C.Accent))
                }
                Text(c.brief, style = T.body.copy(fontSize = 14.sp, lineHeight = 21.sp))
                Text(
                    c.where,
                    Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(10.dp))
                        .background(C.Bg)
                        .padding(horizontal = 10.dp, vertical = 8.dp),
                    style = T.mono.copy(color = color),
                )
                screenFor(c.id, vm.txns?.minOfOrNull { it.id } ?: 1L)?.let { (label, dest) ->
                    GhostButton(label, onClick = { onGo(dest) }, color = color)
                }
                if (c.solved) {
                    Pill("Solved", C.Good)
                } else {
                    Hints(c)
                    if (c.flag) FlagBox { flag -> vm.submitFlag(c.id, flag) }
                }
            }
        }
    }
}

/** Where in this app a challenge can be worked on, if anywhere. */
private fun screenFor(id: String, myFirstReceipt: Long): Pair<String, Dest>? = when (id) {
    "idor" -> "Open one of my receipts" to Dest.TxnDetail(myFirstReceipt)
    "stored-xss" -> "Open Support" to Dest.Support
    "ssrf" -> "Open Profile" to Dest.Profile
    "promo-reuse" -> "Open Rewards" to Dest.Rewards
    "mass-assign" -> "Open Account" to Dest.Account
    else -> null
}

@Composable
private fun Hints(c: Challenge) {
    var shown by rememberSaveable(c.id) { mutableStateOf(0) }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        c.hints.take(shown).forEachIndexed { i, h ->
            Row(
                Modifier
                    .fillMaxWidth()
                    .clip(RoundedCornerShape(12.dp))
                    .background(C.Accent.copy(alpha = 0.07f))
                    .padding(10.dp),
            ) {
                Text("${i + 1}", style = T.label.copy(color = C.Accent), modifier = Modifier.padding(top = 2.dp))
                Spacer(Modifier.width(10.dp))
                Text(h, style = T.small.copy(color = C.Ink))
            }
        }
        if (shown < c.hints.size) {
            Text(
                if (shown == 0) "Show a hint" else "Show another hint",
                Modifier
                    .clip(RoundedCornerShape(8.dp))
                    .pressable { shown += 1 }
                    .padding(vertical = 4.dp),
                style = T.small.copy(color = C.Accent, fontWeight = FontWeight.SemiBold),
            )
        }
    }
}

@Composable
private fun FlagBox(submit: suspend (String) -> Boolean) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var flag by remember { mutableStateOf("") }
    var wrong by remember { mutableStateOf(false) }
    var busy by remember { mutableStateOf(false) }

    fun go() {
        if (flag.isBlank() || busy) return
        focus.clearFocus()
        busy = true
        scope.launch {
            val ok = submit(flag)
            busy = false
            wrong = !ok
            if (ok) flag = ""
        }
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Field(
            flag,
            {
                flag = it.trim()
                wrong = false
            },
            "Captured flag",
            placeholder = "FLAG{…}",
            mono = true,
            onIme = { go() },
        )
        Reveal(wrong) { Text("That flag is not right for this sandbox.", style = T.small.copy(color = C.Bad)) }
        GhostButton(if (busy) "Checking…" else "Submit flag", onClick = { go() }, color = C.Flag, icon = Glyph.Flag)
    }
}

@Composable
private fun RealisticBoard(vm: AppViewModel, b: Board) {
    Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Panel(Modifier.fillMaxWidth()) {
            Text("No briefs. No hints.", style = T.h)
            Spacer(Modifier.height(6.dp))
            Text(
                "Use the app the way an attacker would: poke every screen, read every response, proxy the traffic, unpack the APK. Solves still register the moment an exploit lands.",
                style = T.small,
            )
            Spacer(Modifier.height(14.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                for (c in b.challenges) {
                    Box(
                        Modifier
                            .weight(1f)
                            .height(8.dp)
                            .clip(RoundedCornerShape(999.dp))
                            .background(if (c.solved) categoryColor(c.category) else C.Line),
                    )
                }
            }
            Spacer(Modifier.height(8.dp))
            Text("${b.solved} of ${b.total} found", style = T.label)
        }
        val solved = b.challenges.filter { it.solved }
        if (solved.isNotEmpty()) {
            SectionLabel("Found so far")
            for (c in solved) {
                Panel(Modifier.fillMaxWidth(), pad = 12.dp, border = C.Good.copy(alpha = 0.35f)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        StateDot(c)
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Text(c.title, style = T.h.copy(fontSize = 15.sp))
                            Text(categoryLabel(c.category), style = T.small.copy(color = categoryColor(c.category)))
                        }
                        Pill("+${c.points}", C.Accent)
                    }
                }
            }
        }
        if (b.challenges.any { it.flag && !it.solved }) {
            SectionLabel("Found a flag?")
            FlagBox { flag -> vm.submitAnyFlag(flag) }
        }
    }
}
