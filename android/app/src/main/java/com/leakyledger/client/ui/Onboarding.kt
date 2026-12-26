package com.leakyledger.client.ui

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel

/** The brand mark: a gold wallet with a drop falling out of it. */
@Composable
fun LeakyMark(size: Dp, modifier: Modifier = Modifier) {
    val inf = rememberInfiniteTransition(label = "mark")
    val drop by inf.animateFloat(
        initialValue = 0f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(tween(1700, easing = LinearEasing), RepeatMode.Restart),
        label = "drop",
    )
    Canvas(modifier.size(size)) {
        val w = this.size.width
        val h = this.size.height
        // wallet body
        drawRoundRect(
            brush = Brush.linearGradient(listOf(C.Accent, C.AccentDeep)),
            topLeft = Offset(w * 0.12f, h * 0.16f),
            size = Size(w * 0.76f, h * 0.52f),
            cornerRadius = CornerRadius(w * 0.12f, w * 0.12f),
        )
        // clasp
        drawRoundRect(
            color = C.Bg,
            topLeft = Offset(w * 0.6f, h * 0.34f),
            size = Size(w * 0.34f, h * 0.16f),
            cornerRadius = CornerRadius(w * 0.08f, w * 0.08f),
        )
        drawCircle(C.Accent, radius = w * 0.035f, center = Offset(w * 0.69f, h * 0.42f))
        // the leak
        val t = drop
        val cx = w * 0.36f
        val top = h * (0.7f + 0.2f * t * t)
        val r = w * 0.065f * (1f - 0.35f * t)
        val alpha = (1f - t * t).coerceIn(0f, 1f)
        val p = Path().apply {
            moveTo(cx, top)
            cubicTo(cx - r * 1.4f, top + r * 1.6f, cx - r, top + r * 3f, cx, top + r * 3f)
            cubicTo(cx + r, top + r * 3f, cx + r * 1.4f, top + r * 1.6f, cx, top)
            close()
        }
        drawPath(p, C.Flag.copy(alpha = alpha))
    }
}

@Composable
fun Onboarding(vm: AppViewModel) {
    var joining by remember { mutableStateOf(false) }
    var code by remember { mutableStateOf("") }
    val focus = LocalFocusManager.current

    Column(
        Modifier
            .fillMaxSize()
            .statusBarsPadding()
            .navigationBarsPadding()
            .imePadding()
            .padding(horizontal = 26.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
      // The pitch scrolls; the buttons below it stay on screen at any size.
      Column(
          Modifier
              .weight(1f)
              .fillMaxWidth()
              .verticalScroll(rememberScrollState()),
          horizontalAlignment = Alignment.CenterHorizontally,
      ) {
        Spacer(Modifier.height(40.dp))
        Enter(0) { LeakyMark(112.dp) }
        Spacer(Modifier.height(22.dp))
        Enter(1) { Text("LeakyLedger", style = T.display) }
        Spacer(Modifier.height(8.dp))
        Enter(2) {
            Text(
                "A wallet app that leaks on purpose.\nFind the holes. Score every one.",
                style = T.body.copy(color = C.Dim, fontSize = 16.sp, lineHeight = 24.sp),
                textAlign = TextAlign.Center,
            )
        }
        Spacer(Modifier.height(34.dp))

        Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Enter(3) { Feature(Icons.Filled.Lock, C.Info, "Your own sandbox", "Private accounts, money and data. Break anything.") }
            Enter(4) { Feature(Glyph.Terminal, C.Good, "Real vulnerability classes", "IDOR, SQL injection, forged tokens, and flaws in this very app.") }
            Enter(5) { Feature(Glyph.Podium, C.Accent, "Scored and ranked", "Every exploit that lands is detected and put on the board.") }
        }

        Spacer(Modifier.height(18.dp))
        Text(
            "A security lab. No real money, no real data.\nEverything here is built to be attacked.",
            style = T.small.copy(color = C.Muted),
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(16.dp))
      }
        Spacer(Modifier.height(10.dp))
        Enter(6) {
            Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                PrimaryButton(
                    "Spin up my sandbox",
                    onClick = {
                        focus.clearFocus()
                        vm.createSandbox()
                    },
                    loading = vm.working && !joining,
                    icon = Icons.Filled.PlayArrow,
                )
                Reveal(!joining) {
                    GhostButton(
                        "I already have a sandbox code",
                        onClick = {
                            joining = true
                            vm.bootError = null
                        },
                        modifier = Modifier.fillMaxWidth(),
                        color = C.Dim,
                    )
                }
                Reveal(joining) {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Field(
                            code,
                            { code = it },
                            "Sandbox code or web link",
                            placeholder = "e.g. 3fa9c21b7d",
                            mono = true,
                            onIme = {
                                focus.clearFocus()
                                vm.joinSandbox(code)
                            },
                        )
                        GhostButton(
                            if (vm.working) "Opening…" else "Open this sandbox",
                            onClick = {
                                focus.clearFocus()
                                vm.joinSandbox(code)
                            },
                            modifier = Modifier.fillMaxWidth(),
                            color = C.Accent,
                        )
                        Text(
                            "The code is the last part of your sandbox address on the web: …/t/CODE. Progress is shared between the two.",
                            style = T.small,
                        )
                    }
                }
                val err = vm.bootError
                Reveal(err != null) {
                    Text(err ?: "", style = T.small.copy(color = C.Bad), modifier = Modifier.fillMaxWidth(), textAlign = TextAlign.Center)
                }
            }
        }
        Spacer(Modifier.height(18.dp))
    }
}

@Composable
private fun Feature(icon: ImageVector, tint: Color, title: String, body: String) {
    Panel(Modifier.fillMaxWidth(), pad = 14.dp) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            IconBubble(icon, tint)
            Spacer(Modifier.width(14.dp))
            Column {
                Text(title, style = T.h.copy(fontSize = 15.5.sp))
                Text(body, style = T.small)
            }
        }
    }
}
