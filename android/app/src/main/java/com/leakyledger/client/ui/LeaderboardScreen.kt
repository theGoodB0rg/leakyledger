package com.leakyledger.client.ui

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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.LeaderRow
import com.leakyledger.client.ToastKind
import kotlinx.coroutines.launch

private fun medal(rank: Int): Color = when (rank) {
    1 -> C.Accent
    2 -> Color(0xFFC9D1DC)
    3 -> Color(0xFFD08B5B)
    else -> C.Muted
}

@Composable
fun LeaderboardScreen(vm: AppViewModel) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    val board = vm.board
    var alias by remember(board?.alias) { mutableStateOf(board?.alias.orEmpty()) }
    var saving by remember { mutableStateOf(false) }

    // reload when the tab opens and whenever the score moves
    LaunchedEffect(board?.score) { vm.loadLeaders() }

    fun save() {
        if (saving) return
        focus.clearFocus()
        saving = true
        scope.launch {
            val ok = vm.setAlias(alias.trim())
            saving = false
            vm.say(if (ok) "Handle saved." else "Could not save that handle.", if (ok) ToastKind.Good else ToastKind.Bad)
        }
    }

    TabPage(vm) {
        Enter(0) {
            Column {
                Text("Leaderboard", style = T.title)
                Text("Every sandbox on this lab, ranked by score.", style = T.small)
            }
        }
        Enter(1) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Field(
                    alias,
                    { alias = it.take(24) },
                    "Your handle",
                    modifier = Modifier.weight(1f),
                    placeholder = "pick a name for the board",
                    onIme = { save() },
                )
                Spacer(Modifier.width(10.dp))
                GhostButton(if (saving) "…" else "Save", onClick = { save() }, modifier = Modifier.padding(top = 8.dp), color = C.Accent)
            }
        }
        val rows = vm.leaders
        when {
            rows == null -> repeat(5) { Shimmer(Modifier.fillMaxWidth().height(62.dp)) }
            rows.isEmpty() -> Panel(Modifier.fillMaxWidth()) {
                Text("Nobody has scored yet. The first solve takes first place.", style = T.small)
            }
            else -> {
                val top = rows.maxOf { it.score }.coerceAtLeast(1)
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    rows.forEachIndexed { i, r -> Enter(2 + i.coerceAtMost(10)) { LeaderCard(r, top) } }
                }
            }
        }
    }
}

@Composable
private fun LeaderCard(r: LeaderRow, top: Int) {
    val shape = RoundedCornerShape(18.dp)
    Column(
        Modifier
            .fillMaxWidth()
            .clip(shape)
            .background(if (r.you) C.Accent.copy(alpha = 0.08f) else C.Panel)
            .border(1.dp, if (r.you) C.Accent.copy(alpha = 0.55f) else C.Line, shape)
            .padding(horizontal = 14.dp, vertical = 12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                Modifier
                    .size(34.dp)
                    .clip(CircleShape)
                    .background(medal(r.rank).copy(alpha = 0.16f)),
                contentAlignment = Alignment.Center,
            ) {
                Text("${r.rank}", color = medal(r.rank), fontSize = 14.sp, fontWeight = FontWeight.Bold)
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(
                        r.alias,
                        Modifier.weight(1f, fill = false),
                        style = T.body.copy(fontWeight = FontWeight.SemiBold),
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    if (r.you) {
                        Spacer(Modifier.width(8.dp))
                        Pill("you", C.Accent)
                    }
                }
                Text("${r.solved} solved", style = T.small.copy(fontSize = 12.sp))
            }
            Text("${r.score}", fontSize = 18.sp, fontWeight = FontWeight.Bold, color = C.Ink)
            Text(" pts", style = T.small)
        }
        Spacer(Modifier.height(10.dp))
        Bar(r.score.toFloat() / top, color = medal(r.rank).takeIf { r.rank <= 3 } ?: C.Info, height = 5.dp)
    }
}
