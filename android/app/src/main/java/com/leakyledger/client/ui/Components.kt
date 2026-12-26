package com.leakyledger.client.ui

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.delay

/** Scales the element down a touch while pressed. */
fun Modifier.pressable(enabled: Boolean = true, onClick: () -> Unit): Modifier = composed {
    val src = remember { MutableInteractionSource() }
    val pressed by src.collectIsPressedAsState()
    val s by animateFloatAsState(
        targetValue = if (pressed) 0.96f else 1f,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium),
        label = "press",
    )
    this
        .graphicsLayer {
            scaleX = s
            scaleY = s
        }
        .clickable(interactionSource = src, indication = null, enabled = enabled, onClick = onClick)
}

/** A slow, drifting glow behind every screen. */
@Composable
fun AuroraBackground(modifier: Modifier = Modifier) {
    val inf = rememberInfiniteTransition(label = "aurora")
    val drift by inf.animateFloat(
        initialValue = 0f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(tween(14000, easing = LinearEasing), RepeatMode.Reverse),
        label = "drift",
    )
    Box(
        modifier
            .fillMaxSize()
            .background(C.Bg)
            .drawBehind {
                val w = size.width
                val h = size.height
                drawCircle(
                    brush = Brush.radialGradient(
                        listOf(Color(0xFF2A1B52).copy(alpha = 0.55f), Color.Transparent),
                        center = Offset(w * (0.05f + 0.2f * drift), h * 0.06f),
                        radius = w * 0.95f,
                    ),
                    radius = w * 0.95f,
                    center = Offset(w * (0.05f + 0.2f * drift), h * 0.06f),
                )
                drawCircle(
                    brush = Brush.radialGradient(
                        listOf(Color(0xFF3A2A08).copy(alpha = 0.45f), Color.Transparent),
                        center = Offset(w * (1f - 0.25f * drift), h * 0.2f),
                        radius = w * 0.8f,
                    ),
                    radius = w * 0.8f,
                    center = Offset(w * (1f - 0.25f * drift), h * 0.2f),
                )
                drawCircle(
                    brush = Brush.radialGradient(
                        listOf(Color(0xFF0B2A33).copy(alpha = 0.5f), Color.Transparent),
                        center = Offset(w * (0.3f + 0.4f * drift), h * 1.02f),
                        radius = w * 0.9f,
                    ),
                    radius = w * 0.9f,
                    center = Offset(w * (0.3f + 0.4f * drift), h * 1.02f),
                )
            },
    )
}

/** Fades and lifts its content in; [index] staggers a list. */
@Composable
fun Enter(index: Int = 0, modifier: Modifier = Modifier, content: @Composable BoxScope.() -> Unit) {
    val a = remember { Animatable(0f) }
    LaunchedEffect(Unit) {
        delay(index * 55L)
        a.animateTo(1f, tween(460, easing = FastOutSlowInEasing))
    }
    Box(
        modifier.graphicsLayer {
            alpha = a.value
            translationY = (1f - a.value) * 26.dp.toPx()
        },
        content = content,
    )
}

@Composable
fun Panel(
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    border: Color = C.Line,
    fill: Color = C.Panel,
    pad: Dp = 16.dp,
    content: @Composable ColumnScope.() -> Unit,
) {
    val shape = RoundedCornerShape(20.dp)
    var m = modifier
        .clip(shape)
        .background(fill)
        .border(1.dp, border, shape)
    if (onClick != null) m = m.pressable(onClick = onClick)
    Column(m.padding(pad), content = content)
}

@Composable
fun PrimaryButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    loading: Boolean = false,
    enabled: Boolean = true,
    icon: ImageVector? = null,
) {
    val active = enabled && !loading
    val shape = RoundedCornerShape(16.dp)
    Box(
        modifier
            .fillMaxWidth()
            .height(54.dp)
            .graphicsLayer { alpha = if (enabled) 1f else 0.45f }
            .clip(shape)
            .background(Brush.horizontalGradient(listOf(C.Accent, C.AccentDeep)))
            .pressable(enabled = active, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        if (loading) {
            CircularProgressIndicator(Modifier.size(22.dp), color = C.OnAccent, strokeWidth = 2.5.dp)
        } else {
            Row(verticalAlignment = Alignment.CenterVertically) {
                if (icon != null) {
                    Icon(icon, null, tint = C.OnAccent, modifier = Modifier.size(19.dp))
                    Spacer(Modifier.width(8.dp))
                }
                Text(text, color = C.OnAccent, fontSize = 16.sp, fontWeight = FontWeight.Bold)
            }
        }
    }
}

@Composable
fun GhostButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    color: Color = C.Ink,
    icon: ImageVector? = null,
) {
    val shape = RoundedCornerShape(16.dp)
    Row(
        modifier
            .height(50.dp)
            .clip(shape)
            .background(C.Panel2.copy(alpha = 0.7f))
            .border(1.dp, C.Line, shape)
            .pressable(onClick = onClick)
            .padding(horizontal = 18.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.Center,
    ) {
        if (icon != null) {
            Icon(icon, null, tint = color, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(8.dp))
        }
        Text(text, color = color, fontSize = 15.sp, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
fun Pill(text: String, color: Color, modifier: Modifier = Modifier) {
    Text(
        text,
        modifier
            .clip(RoundedCornerShape(999.dp))
            .background(color.copy(alpha = 0.14f))
            .padding(horizontal = 9.dp, vertical = 3.dp),
        color = color,
        fontSize = 11.sp,
        fontWeight = FontWeight.SemiBold,
        maxLines = 1,
    )
}

@Composable
fun Field(
    value: String,
    onChange: (String) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    placeholder: String = "",
    keyboard: KeyboardType = KeyboardType.Text,
    ime: ImeAction = ImeAction.Done,
    onIme: (() -> Unit)? = null,
    mono: Boolean = false,
    singleLine: Boolean = true,
    transform: VisualTransformation = VisualTransformation.None,
    trailing: (@Composable () -> Unit)? = null,
    leading: (@Composable () -> Unit)? = null,
) {
    OutlinedTextField(
        value = value,
        onValueChange = onChange,
        modifier = modifier
            .fillMaxWidth()
            .onPreviewKeyEvent { e ->
                // A hardware Enter (emulator, Bluetooth keyboard) runs the action on
                // key-up and stops there, so the key never reaches the next screen.
                if (singleLine && onIme != null && (e.key == Key.Enter || e.key == Key.NumPadEnter)) {
                    if (e.type == KeyEventType.KeyUp) onIme()
                    true
                } else {
                    false
                }
            },
        label = { Text(label, maxLines = 1, overflow = TextOverflow.Ellipsis) },
        placeholder = if (placeholder.isNotEmpty()) {
            { Text(placeholder, color = C.Muted, style = if (mono) T.mono else T.body, maxLines = 1) }
        } else null,
        singleLine = singleLine,
        textStyle = if (mono) T.mono.copy(fontSize = 14.sp) else T.body,
        visualTransformation = transform,
        trailingIcon = trailing,
        leadingIcon = leading,
        keyboardOptions = KeyboardOptions(keyboardType = keyboard, imeAction = ime, autoCorrectEnabled = false),
        keyboardActions = KeyboardActions(onAny = { onIme?.invoke() }),
        shape = RoundedCornerShape(14.dp),
        colors = OutlinedTextFieldDefaults.colors(
            focusedTextColor = C.Ink,
            unfocusedTextColor = C.Ink,
            focusedContainerColor = C.Panel2,
            unfocusedContainerColor = C.Panel2.copy(alpha = 0.6f),
            cursorColor = C.Accent,
            focusedBorderColor = C.Accent,
            unfocusedBorderColor = C.Line,
            focusedLabelColor = C.Accent,
            unfocusedLabelColor = C.Dim,
        ),
    )
}

/** Counts from the old value to the new one whenever [target] changes. */
@Composable
fun rollingLong(target: Long, millis: Int = 900): Long {
    var from by remember { mutableStateOf(target) }
    var to by remember { mutableStateOf(target) }
    val p = remember { Animatable(1f) }
    LaunchedEffect(target) {
        if (target != to) {
            from = from + ((to - from) * p.value.toDouble()).toLong()
            to = target
            p.snapTo(0f)
            p.animateTo(1f, tween(millis, easing = FastOutSlowInEasing))
        }
    }
    return if (p.value >= 1f) to else from + ((to - from) * p.value.toDouble()).toLong()
}

/** A loading placeholder with a moving sheen. */
@Composable
fun Shimmer(modifier: Modifier = Modifier, radius: Dp = 14.dp) {
    val inf = rememberInfiniteTransition(label = "shimmer")
    val x by inf.animateFloat(
        initialValue = -1f,
        targetValue = 2f,
        animationSpec = infiniteRepeatable(tween(1300, easing = LinearEasing), RepeatMode.Restart),
        label = "x",
    )
    Box(
        modifier
            .clip(RoundedCornerShape(radius))
            .background(C.Panel2)
            .drawBehind {
                val w = size.width
                drawRect(
                    brush = Brush.horizontalGradient(
                        listOf(Color.Transparent, Color.White.copy(alpha = 0.07f), Color.Transparent),
                        startX = w * x - w * 0.5f,
                        endX = w * x + w * 0.5f,
                    ),
                )
            },
    )
}

/** A circular progress ring that sweeps to [progress] (0..1). */
@Composable
fun ScoreRing(
    progress: Float,
    modifier: Modifier = Modifier,
    stroke: Dp = 10.dp,
    colors: List<Color> = listOf(C.Flag, C.Accent, C.Flag),
    content: @Composable BoxScope.() -> Unit = {},
) {
    val p by animateFloatAsState(
        targetValue = progress.coerceIn(0f, 1f),
        animationSpec = tween(1100, easing = FastOutSlowInEasing),
        label = "ring",
    )
    Box(modifier, contentAlignment = Alignment.Center) {
        Canvas(Modifier.fillMaxSize()) {
            val sw = stroke.toPx()
            val inset = sw / 2
            val arcSize = Size(size.width - sw, size.height - sw)
            drawArc(
                color = C.Line,
                startAngle = 0f,
                sweepAngle = 360f,
                useCenter = false,
                topLeft = Offset(inset, inset),
                size = arcSize,
                style = Stroke(sw),
            )
            if (p > 0f) {
                drawArc(
                    brush = Brush.sweepGradient(colors),
                    startAngle = -90f,
                    sweepAngle = 360f * p,
                    useCenter = false,
                    topLeft = Offset(inset, inset),
                    size = arcSize,
                    style = Stroke(sw, cap = StrokeCap.Round),
                )
            }
        }
        content()
    }
}

/** A thin animated progress bar. */
@Composable
fun Bar(progress: Float, modifier: Modifier = Modifier, color: Color = C.Accent, height: Dp = 8.dp) {
    val p by animateFloatAsState(
        targetValue = progress.coerceIn(0f, 1f),
        animationSpec = tween(900, easing = FastOutSlowInEasing),
        label = "bar",
    )
    Box(
        modifier
            .fillMaxWidth()
            .height(height)
            .clip(RoundedCornerShape(999.dp))
            .background(C.Line),
    ) {
        Box(
            Modifier
                .fillMaxWidth(p)
                .height(height)
                .clip(RoundedCornerShape(999.dp))
                .background(Brush.horizontalGradient(listOf(color, C.Flag))),
        )
    }
}

@Composable
fun IconBubble(icon: ImageVector, tint: Color, modifier: Modifier = Modifier, size: Dp = 42.dp) {
    Box(
        modifier
            .size(size)
            .clip(CircleShape)
            .background(tint.copy(alpha = 0.14f)),
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, null, tint = tint, modifier = Modifier.size(size * 0.48f))
    }
}

@Composable
fun SectionLabel(text: String, modifier: Modifier = Modifier) {
    Text(text.uppercase(), modifier, style = T.label)
}

/** What the server answered, verbatim. Vulnerable apps love to show this. */
@Composable
fun ServerSaid(title: String, body: String, color: Color = C.Bad, modifier: Modifier = Modifier) {
    Panel(modifier.fillMaxWidth(), border = color.copy(alpha = 0.45f), fill = color.copy(alpha = 0.06f), pad = 14.dp) {
        Text(title.uppercase(), style = T.label.copy(color = color))
        Spacer(Modifier.height(8.dp))
        Text(body, style = T.mono, maxLines = 40, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
fun Reveal(visible: Boolean, content: @Composable () -> Unit) {
    AnimatedVisibility(
        visible = visible,
        enter = fadeIn(tween(220)) + expandVertically(tween(260)),
        exit = fadeOut(tween(140)) + shrinkVertically(tween(200)),
    ) { content() }
}

/** The frame for every pushed screen: back arrow, title, scrolling body. */
@Composable
fun SubScreen(
    title: String,
    onBack: () -> Unit,
    subtitle: String? = null,
    scroll: Boolean = true,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(
        Modifier
            .fillMaxSize()
            .statusBarsPadding()
            .navigationBarsPadding()
            .imePadding(),
    ) {
        Row(
            Modifier
                .fillMaxWidth()
                .padding(start = 8.dp, end = 20.dp, top = 6.dp, bottom = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Box(
                Modifier
                    .size(44.dp)
                    .clip(CircleShape)
                    .pressable(onClick = onBack),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.AutoMirrored.Filled.ArrowBack, "Back", tint = C.Ink)
            }
            Spacer(Modifier.width(4.dp))
            Column(Modifier.weight(1f)) {
                Text(title, style = T.h.copy(fontSize = 19.sp))
                if (subtitle != null) Text(subtitle, style = T.small, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        val body = Modifier
            .fillMaxSize()
            .padding(horizontal = 20.dp)
        Column(
            if (scroll) body.verticalScroll(rememberScrollState()) else body,
            verticalArrangement = Arrangement.spacedBy(14.dp),
        ) {
            Spacer(Modifier.height(2.dp))
            content()
            Spacer(Modifier.height(20.dp))
        }
    }
}

/** In guided mode, a small marker on screens that hide a challenge. */
@Composable
fun TargetHint(text: String, color: Color = C.Flag) {
    Row(
        Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(14.dp))
            .background(color.copy(alpha = 0.08f))
            .border(1.dp, color.copy(alpha = 0.35f), RoundedCornerShape(14.dp))
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Glyph.Flag, null, tint = color, modifier = Modifier.size(16.dp))
        Spacer(Modifier.width(10.dp))
        Text(text, style = T.small.copy(color = C.Ink))
    }
}

@Composable
fun KeyValue(key: String, value: String, mono: Boolean = false, valueColor: Color = C.Ink) {
    Row(Modifier.fillMaxWidth().padding(vertical = 7.dp), verticalAlignment = Alignment.Top) {
        Text(key, Modifier.width(112.dp), style = T.small)
        Text(
            value,
            Modifier.weight(1f),
            style = (if (mono) T.mono else T.body.copy(fontSize = 14.sp)).merge(TextStyle(color = valueColor)),
        )
    }
}
