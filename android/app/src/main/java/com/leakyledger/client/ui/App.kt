package com.leakyledger.client.ui

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.List
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Menu
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.leakyledger.client.AppViewModel
import com.leakyledger.client.Challenge
import com.leakyledger.client.ToastKind
import kotlinx.coroutines.delay
import kotlin.random.Random

enum class Tab(val label: String, val icon: ImageVector) {
    Home("Home", Icons.Filled.Home),
    Activity("Activity", Icons.AutoMirrored.Filled.List),
    Hack("Hack", Glyph.Terminal),
    Ranks("Ranks", Glyph.Podium),
    More("More", Icons.Filled.Menu),
}

sealed interface Dest {
    data object Send : Dest
    data object Support : Dest
    data object Profile : Dest
    data object Rewards : Dest
    data object Settings : Dest
    data object Account : Dest
    data object Diagnostics : Dest
    data class TxnDetail(val id: Long) : Dest
}

/** A five-tab app with a small stack of pushed screens on top. */
class Nav {
    var tab by mutableStateOf(Tab.Home)
    val stack = mutableStateListOf<Dest>()
    var forward by mutableStateOf(true)
        private set

    val top: Dest? get() = stack.lastOrNull()

    fun push(d: Dest) {
        forward = true
        stack.add(d)
    }

    fun pop(): Boolean {
        if (stack.isEmpty()) return false
        forward = false
        stack.removeAt(stack.lastIndex)
        return true
    }

    fun go(t: Tab) {
        if (stack.isNotEmpty()) {
            forward = false
            stack.clear()
        }
        tab = t
    }
}

@Composable
fun LeakyApp(vm: AppViewModel) {
    LeakyTheme {
        Box(Modifier.fillMaxSize()) {
            AuroraBackground()
            AnimatedContent(
                targetState = vm.signedIn,
                transitionSpec = {
                    (fadeIn(tween(420)) + scaleIn(tween(420), initialScale = 0.96f)) togetherWith fadeOut(tween(220))
                },
                label = "root",
            ) { inApp ->
                if (inApp) Shell(vm) else Onboarding(vm)
            }
            CelebrationHost(vm)
            ToastHost(vm)
        }
    }
}

@Composable
private fun Shell(vm: AppViewModel) {
    val nav = remember { Nav() }
    BackHandler(enabled = nav.top != null || nav.tab != Tab.Home) {
        if (!nav.pop()) nav.tab = Tab.Home
    }
    AnimatedContent(
        targetState = nav.top,
        transitionSpec = {
            if (nav.forward) {
                (slideInHorizontally(tween(320)) { it / 3 } + fadeIn(tween(260))) togetherWith
                    (slideOutHorizontally(tween(320)) { -it / 6 } + fadeOut(tween(180)))
            } else {
                (slideInHorizontally(tween(320)) { -it / 6 } + fadeIn(tween(260))) togetherWith
                    (slideOutHorizontally(tween(320)) { it / 3 } + fadeOut(tween(180)))
            }
        },
        label = "stack",
    ) { dest ->
        when (dest) {
            null -> Tabs(vm, nav)
            Dest.Send -> SendScreen(vm, nav)
            Dest.Support -> SupportScreen(vm, nav)
            Dest.Profile -> ProfileScreen(vm, nav)
            Dest.Rewards -> RewardsScreen(vm, nav)
            Dest.Settings -> SettingsScreen(vm, nav)
            Dest.Account -> AccountScreen(vm, nav)
            Dest.Diagnostics -> DiagnosticsScreen(vm, nav)
            is Dest.TxnDetail -> TxnDetailScreen(vm, nav, dest.id)
        }
    }
}

@Composable
private fun Tabs(vm: AppViewModel, nav: Nav) {
    Box(Modifier.fillMaxSize()) {
        AnimatedContent(
            targetState = nav.tab,
            transitionSpec = {
                (fadeIn(tween(240)) + scaleIn(tween(240), initialScale = 0.985f)) togetherWith fadeOut(tween(120))
            },
            label = "tabs",
        ) { tab ->
            when (tab) {
                Tab.Home -> HomeScreen(vm, nav)
                Tab.Activity -> ActivityScreen(vm, nav)
                Tab.Hack -> ChallengesScreen(vm, nav)
                Tab.Ranks -> LeaderboardScreen(vm)
                Tab.More -> MoreScreen(vm, nav)
            }
        }
        // content fades out before it reaches the floating bar
        Box(
            Modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .height(150.dp)
                .background(Brush.verticalGradient(listOf(Color.Transparent, C.Bg.copy(alpha = 0.92f), C.Bg))),
        )
        BottomBar(vm, nav, Modifier.align(Alignment.BottomCenter))
    }
}

@Composable
private fun BottomBar(vm: AppViewModel, nav: Nav, modifier: Modifier = Modifier) {
    val shape = RoundedCornerShape(26.dp)
    Row(
        modifier
            .navigationBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp)
            .fillMaxWidth()
            .height(68.dp)
            .clip(shape)
            .background(C.Panel2)
            .border(1.dp, C.Line, shape),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        for (t in Tab.entries) {
            val label = if (t == Tab.Hack) vm.board?.let { "${it.solved}/${it.total}" } ?: t.label else t.label
            BarItem(t, label, selected = nav.tab == t, modifier = Modifier.weight(1f)) { nav.go(t) }
        }
    }
}

@Composable
private fun BarItem(tab: Tab, label: String, selected: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val a by animateFloatAsState(
        targetValue = if (selected) 1f else 0f,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMediumLow),
        label = "tab",
    )
    val hack = tab == Tab.Hack
    Column(
        modifier
            .height(68.dp)
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null, onClick = onClick),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Box(
            Modifier
                .graphicsLayer {
                    scaleX = 1f + 0.1f * a
                    scaleY = 1f + 0.1f * a
                }
                .size(width = 52.dp, height = 30.dp)
                .clip(RoundedCornerShape(999.dp))
                .background(
                    if (hack) Brush.horizontalGradient(listOf(C.Accent, C.AccentDeep))
                    else Brush.horizontalGradient(listOf(C.Accent.copy(alpha = 0.16f * a), C.Accent.copy(alpha = 0.16f * a))),
                ),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                tab.icon,
                tab.label,
                tint = if (hack) C.OnAccent else lerp(C.Muted, C.Accent, a),
                modifier = Modifier.size(21.dp),
            )
        }
        Spacer(Modifier.height(4.dp))
        Text(
            label,
            fontSize = 10.5.sp,
            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Medium,
            color = lerp(C.Muted, C.Ink, a),
            maxLines = 1,
        )
    }
}

/** The frame for the five tab screens: pull to refresh, scroll, room for the bar. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TabPage(vm: AppViewModel, content: @Composable ColumnScope.() -> Unit) {
    PullToRefreshBox(
        isRefreshing = vm.refreshing,
        onRefresh = { vm.refresh() },
        modifier = Modifier
            .fillMaxSize()
            .statusBarsPadding(),
    ) {
        Column(
            Modifier
                .fillMaxSize()
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 20.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Spacer(Modifier.height(6.dp))
            content()
            Spacer(
                Modifier
                    .navigationBarsPadding()
                    .height(104.dp),
            )
        }
    }
}

// ---- toast ----

@Composable
private fun ToastHost(vm: AppViewModel) {
    val t = vm.toast
    LaunchedEffect(t?.id) {
        if (t != null) {
            delay(3400)
            vm.clearToast(t.id)
        }
    }
    Box(
        Modifier
            .fillMaxSize()
            .statusBarsPadding()
            .padding(horizontal = 16.dp, vertical = 10.dp),
        contentAlignment = Alignment.TopCenter,
    ) {
        AnimatedVisibility(
            visible = t != null,
            enter = slideInVertically(spring(dampingRatio = 0.7f, stiffness = Spring.StiffnessMediumLow)) { -it * 2 } + fadeIn(),
            exit = slideOutVertically(tween(220)) { -it * 2 } + fadeOut(tween(200)),
        ) {
            // keep the last toast's content while it animates out
            var last by remember { mutableStateOf(t) }
            if (t != null) last = t
            val shown = last ?: return@AnimatedVisibility
            val color = when (shown.kind) {
                ToastKind.Good -> C.Good
                ToastKind.Bad -> C.Bad
                ToastKind.Info -> C.Info
            }
            val icon = when (shown.kind) {
                ToastKind.Good -> Icons.Filled.CheckCircle
                ToastKind.Bad -> Icons.Filled.Warning
                ToastKind.Info -> Icons.Filled.Info
            }
            val shape = RoundedCornerShape(18.dp)
            Row(
                Modifier
                    .fillMaxWidth()
                    .clip(shape)
                    .background(C.Panel2)
                    .border(1.dp, color.copy(alpha = 0.5f), shape)
                    .clickable { vm.clearToast(shown.id) }
                    .padding(horizontal = 14.dp, vertical = 13.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(icon, null, tint = color, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(10.dp))
                Text(shown.msg, style = T.body.copy(fontSize = 14.sp))
            }
        }
    }
}

// ---- solve celebration ----

private class Bit(val x: Float, val delay: Float, val speed: Float, val spin: Float, val size: Float, val color: Color, val sway: Float)

@Composable
private fun CelebrationHost(vm: AppViewModel) {
    val c = vm.celebrate
    AnimatedVisibility(
        visible = c != null,
        enter = fadeIn(tween(200)),
        exit = fadeOut(tween(260)),
    ) {
        var last by remember { mutableStateOf(c) }
        if (c != null) last = c
        val shown = last ?: return@AnimatedVisibility
        Celebration(shown, onDone = { vm.dismissCelebration() })
    }
}

@Composable
private fun Celebration(c: Challenge, onDone: () -> Unit) {
    val haptics = LocalHapticFeedback.current
    val fall = remember(c.id) { Animatable(0f) }
    val pop = remember(c.id) { Animatable(0.6f) }
    val color = categoryColor(c.category)
    val bits = remember(c.id) {
        val palette = listOf(C.Accent, C.Flag, C.Good, C.Info, C.Bad, C.Mobile, Color.White)
        List(90) {
            Bit(
                x = Random.nextFloat(),
                delay = Random.nextFloat() * 0.35f,
                speed = 0.75f + Random.nextFloat() * 0.6f,
                spin = (Random.nextFloat() - 0.5f) * 1400f,
                size = 6f + Random.nextFloat() * 9f,
                color = palette[it % palette.size],
                sway = (Random.nextFloat() - 0.5f) * 0.22f,
            )
        }
    }
    LaunchedEffect(c.id) {
        haptics.performHapticFeedback(HapticFeedbackType.LongPress)
        pop.animateTo(1f, spring(dampingRatio = 0.45f, stiffness = Spring.StiffnessMediumLow))
    }
    LaunchedEffect(c.id) {
        fall.animateTo(1f, tween(3200, easing = LinearEasing))
        delay(500)
        onDone()
    }
    Box(
        Modifier
            .fillMaxSize()
            .background(Color.Black.copy(alpha = 0.72f))
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null, onClick = onDone),
        contentAlignment = Alignment.Center,
    ) {
        Canvas(Modifier.fillMaxSize()) {
            val p = fall.value
            for (b in bits) {
                val t = ((p - b.delay) / (1f - b.delay)).coerceIn(0f, 1f) * b.speed
                if (t <= 0f) continue
                val x = (b.x + b.sway * t) * size.width
                val y = -40f + t * (size.height + 80f)
                val s = b.size * density
                rotate(degrees = b.spin * t, pivot = Offset(x, y)) {
                    drawRect(
                        color = b.color.copy(alpha = (1.15f - t).coerceIn(0f, 1f)),
                        topLeft = Offset(x - s / 2, y - s / 4),
                        size = Size(s, s / 2),
                    )
                }
            }
        }
        val shape = RoundedCornerShape(28.dp)
        Column(
            Modifier
                .padding(horizontal = 36.dp)
                .graphicsLayer {
                    scaleX = pop.value
                    scaleY = pop.value
                }
                .clip(shape)
                .background(Brush.verticalGradient(listOf(C.Panel2, C.Panel)))
                .border(1.5.dp, Brush.linearGradient(listOf(color, C.Accent)), shape)
                .padding(horizontal = 26.dp, vertical = 28.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Box(
                Modifier
                    .size(74.dp)
                    .clip(CircleShape)
                    .background(Brush.linearGradient(listOf(C.Accent, C.AccentDeep))),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Glyph.Flag, null, tint = C.OnAccent, modifier = Modifier.size(36.dp))
            }
            Spacer(Modifier.height(18.dp))
            Text("CHALLENGE SOLVED", style = T.label.copy(color = C.Accent, letterSpacing = 2.4.sp))
            Spacer(Modifier.height(8.dp))
            Text(c.title, style = T.title, textAlign = TextAlign.Center)
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                Pill(categoryLabel(c.category), color)
                Pill("+${c.points} pts", C.Accent)
            }
            Spacer(Modifier.height(16.dp))
            Text("Tap to keep going", style = T.small)
        }
    }
}

/** Used by screens that slide a result in from the bottom of a form. */
@Composable
fun SuccessMark(modifier: Modifier = Modifier, color: Color = C.Good) {
    val s = remember { Animatable(0f) }
    LaunchedEffect(Unit) {
        s.animateTo(1f, spring(dampingRatio = 0.4f, stiffness = Spring.StiffnessMediumLow))
    }
    Box(
        modifier
            .graphicsLayer {
                scaleX = s.value
                scaleY = s.value
            }
            .size(64.dp)
            .clip(CircleShape)
            .background(color.copy(alpha = 0.16f))
            .border(1.5.dp, color.copy(alpha = 0.6f), CircleShape),
        contentAlignment = Alignment.Center,
    ) {
        Icon(Icons.Filled.CheckCircle, null, tint = color, modifier = Modifier.size(34.dp))
    }
}
