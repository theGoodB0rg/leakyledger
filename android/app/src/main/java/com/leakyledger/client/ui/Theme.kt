package com.leakyledger.client.ui

import androidx.compose.material.icons.materialIcon
import androidx.compose.material.icons.materialPath
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp

/** The palette, shared with the web app. */
object C {
    val Bg = Color(0xFF0B0D12)
    val Panel = Color(0xFF141821)
    val Panel2 = Color(0xFF1A1F2B)
    val Line = Color(0xFF262C38)
    val Ink = Color(0xFFE8EDF4)
    val Dim = Color(0xFF9AA4B2)
    val Muted = Color(0xFF6B7686)
    val Accent = Color(0xFFFFC84A)
    val AccentDeep = Color(0xFFE89B1C)
    val OnAccent = Color(0xFF1A1300)
    val Good = Color(0xFF34D399)
    val Bad = Color(0xFFFB7185)
    val Info = Color(0xFF60A5FA)
    val Flag = Color(0xFFA78BFA)
    val Mobile = Color(0xFF22D3EE)
}

object T {
    val display = TextStyle(fontSize = 34.sp, fontWeight = FontWeight.Bold, letterSpacing = (-0.6).sp, color = C.Ink)
    val title = TextStyle(fontSize = 24.sp, fontWeight = FontWeight.Bold, letterSpacing = (-0.3).sp, color = C.Ink)
    val h = TextStyle(fontSize = 17.sp, fontWeight = FontWeight.SemiBold, color = C.Ink)
    val body = TextStyle(fontSize = 15.sp, lineHeight = 22.sp, color = C.Ink)
    val small = TextStyle(fontSize = 13.sp, lineHeight = 19.sp, color = C.Dim)
    val label = TextStyle(fontSize = 11.sp, fontWeight = FontWeight.SemiBold, letterSpacing = 1.2.sp, color = C.Muted)
    val mono = TextStyle(fontSize = 12.5.sp, lineHeight = 18.sp, fontFamily = FontFamily.Monospace, color = C.Ink)
}

fun categoryColor(cat: String): Color = when (cat) {
    "access-control" -> C.Info
    "injection" -> C.Good
    "business-logic" -> C.Accent
    "auth" -> C.Flag
    "disclosure" -> C.Bad
    "mobile" -> C.Mobile
    else -> C.Dim
}

fun categoryLabel(cat: String): String = when (cat) {
    "access-control" -> "Access control"
    "injection" -> "Injection"
    "business-logic" -> "Business logic"
    "auth" -> "Authentication"
    "disclosure" -> "Disclosure"
    "mobile" -> "Mobile (this app)"
    else -> cat
}

fun difficultyColor(d: String): Color = when (d) {
    "easy" -> C.Good
    "medium" -> C.Accent
    else -> C.Bad
}

@Composable
fun LeakyTheme(content: @Composable () -> Unit) {
    val scheme = darkColorScheme(
        primary = C.Accent,
        onPrimary = C.OnAccent,
        secondary = C.Flag,
        background = C.Bg,
        onBackground = C.Ink,
        surface = C.Panel,
        onSurface = C.Ink,
        surfaceVariant = C.Panel2,
        onSurfaceVariant = C.Dim,
        outline = C.Line,
        error = C.Bad,
    )
    MaterialTheme(colorScheme = scheme, content = content)
}

/** A few glyphs the core icon set does not carry. */
object Glyph {
    val Terminal: ImageVector = materialIcon("Terminal") {
        materialPath {
            moveTo(4f, 6.4f)
            lineTo(5.4f, 5f)
            lineTo(12.4f, 12f)
            lineTo(5.4f, 19f)
            lineTo(4f, 17.6f)
            lineTo(9.6f, 12f)
            close()
            moveTo(12f, 17f)
            horizontalLineToRelative(8f)
            verticalLineToRelative(2f)
            horizontalLineToRelative(-8f)
            close()
        }
    }
    val Podium: ImageVector = materialIcon("Podium") {
        materialPath {
            moveTo(9f, 4f)
            horizontalLineToRelative(6f)
            verticalLineToRelative(16f)
            horizontalLineToRelative(-6f)
            close()
            moveTo(2f, 11f)
            horizontalLineToRelative(5.5f)
            verticalLineToRelative(9f)
            horizontalLineToRelative(-5.5f)
            close()
            moveTo(16.5f, 14f)
            horizontalLineToRelative(5.5f)
            verticalLineToRelative(6f)
            horizontalLineToRelative(-5.5f)
            close()
        }
    }
    val Flag: ImageVector = materialIcon("Flag") {
        materialPath {
            moveTo(14.4f, 6f)
            lineTo(14f, 4f)
            horizontalLineTo(5f)
            verticalLineToRelative(17f)
            horizontalLineToRelative(2f)
            verticalLineToRelative(-7f)
            horizontalLineToRelative(5.6f)
            lineToRelative(0.4f, 2f)
            horizontalLineToRelative(7f)
            verticalLineTo(6f)
            close()
        }
    }
    val Chat: ImageVector = materialIcon("Chat") {
        materialPath {
            moveTo(20f, 2f)
            horizontalLineTo(4f)
            curveToRelative(-1.1f, 0f, -2f, 0.9f, -2f, 2f)
            verticalLineToRelative(18f)
            lineToRelative(4f, -4f)
            horizontalLineToRelative(14f)
            curveToRelative(1.1f, 0f, 2f, -0.9f, 2f, -2f)
            verticalLineTo(4f)
            curveToRelative(0f, -1.1f, -0.9f, -2f, -2f, -2f)
            close()
        }
    }
    val Gift: ImageVector = materialIcon("Gift") {
        materialPath {
            // lid, box, ribbon
            moveTo(3f, 7f)
            horizontalLineToRelative(18f)
            verticalLineToRelative(4f)
            horizontalLineToRelative(-18f)
            close()
            moveTo(4.5f, 12.5f)
            horizontalLineToRelative(6.5f)
            verticalLineToRelative(8.5f)
            horizontalLineToRelative(-6.5f)
            close()
            moveTo(13f, 12.5f)
            horizontalLineToRelative(6.5f)
            verticalLineToRelative(8.5f)
            horizontalLineToRelative(-6.5f)
            close()
            moveTo(12f, 6f)
            lineTo(8.5f, 2.5f)
            lineTo(7f, 4f)
            lineTo(9.5f, 6f)
            close()
            moveTo(12f, 6f)
            lineTo(15.5f, 2.5f)
            lineTo(17f, 4f)
            lineTo(14.5f, 6f)
            close()
        }
    }
    val ArrowDown: ImageVector = materialIcon("ArrowDown") {
        materialPath {
            moveTo(11f, 4f)
            horizontalLineToRelative(2f)
            verticalLineToRelative(12.2f)
            lineToRelative(5.6f, -5.6f)
            lineTo(20f, 12f)
            lineToRelative(-8f, 8f)
            lineToRelative(-8f, -8f)
            lineToRelative(1.4f, -1.4f)
            lineToRelative(5.6f, 5.6f)
            close()
        }
    }
    val ArrowUp: ImageVector = materialIcon("ArrowUp") {
        materialPath {
            moveTo(11f, 20f)
            horizontalLineToRelative(2f)
            verticalLineTo(7.8f)
            lineToRelative(5.6f, 5.6f)
            lineTo(20f, 12f)
            lineToRelative(-8f, -8f)
            lineToRelative(-8f, 8f)
            lineToRelative(1.4f, 1.4f)
            lineTo(11f, 7.8f)
            close()
        }
    }
    val Eye: ImageVector = materialIcon("Eye") {
        materialPath {
            moveTo(12f, 5f)
            curveTo(7f, 5f, 2.7f, 8.1f, 1f, 12f)
            curveToRelative(1.7f, 3.9f, 6f, 7f, 11f, 7f)
            reflectiveCurveToRelative(9.3f, -3.1f, 11f, -7f)
            curveTo(21.3f, 8.1f, 17f, 5f, 12f, 5f)
            close()
            moveTo(12f, 16f)
            curveToRelative(-2.2f, 0f, -4f, -1.8f, -4f, -4f)
            reflectiveCurveToRelative(1.8f, -4f, 4f, -4f)
            reflectiveCurveToRelative(4f, 1.8f, 4f, 4f)
            reflectiveCurveToRelative(-1.8f, 4f, -4f, 4f)
            close()
        }
    }
    val Copy: ImageVector = materialIcon("Copy") {
        materialPath {
            moveTo(8f, 7f)
            horizontalLineToRelative(11f)
            verticalLineToRelative(14f)
            horizontalLineToRelative(-11f)
            close()
            moveTo(4f, 3f)
            horizontalLineToRelative(11f)
            verticalLineToRelative(2f)
            horizontalLineToRelative(-9f)
            verticalLineToRelative(12f)
            horizontalLineToRelative(-2f)
            close()
        }
    }
}
