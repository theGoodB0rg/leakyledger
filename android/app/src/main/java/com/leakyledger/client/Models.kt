package com.leakyledger.client

import org.json.JSONArray
import org.json.JSONObject
import java.time.Duration
import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter

const val DEMO_EMAIL = "you@leakyledger.lab"
const val DEMO_PASSWORD = "password"

data class Txn(
    val id: Long,
    val userId: Long,
    val kind: String,
    val amountKobo: Long,
    val counterpart: String,
    val reference: String,
    val note: String,
    val createdAt: String,
) {
    val isCredit: Boolean get() = kind == "credit"

    companion object {
        fun from(o: JSONObject) = Txn(
            id = o.optLong("ID"),
            userId = o.optLong("UserID"),
            kind = o.optString("Kind"),
            amountKobo = o.optLong("AmountKobo"),
            counterpart = o.optString("Counterpart"),
            reference = o.optString("Reference"),
            note = o.optString("Note"),
            createdAt = o.optString("CreatedAt"),
        )
    }
}

data class Challenge(
    val id: String,
    val title: String,
    val category: String,
    val difficulty: String,
    val points: Int,
    val brief: String,
    val where: String,
    val hints: List<String>,
    val flag: Boolean,
    val requires: List<String>,
    val solved: Boolean,
    val unlocked: Boolean,
) {
    companion object {
        fun from(o: JSONObject) = Challenge(
            id = o.optString("id"),
            title = o.optString("title"),
            category = o.optString("category"),
            difficulty = o.optString("difficulty"),
            points = o.optInt("points"),
            brief = o.optString("brief"),
            where = o.optString("where"),
            hints = o.optJSONArray("hints").strings(),
            flag = o.optBoolean("flag"),
            requires = o.optJSONArray("requires").strings(),
            solved = o.optBoolean("solved"),
            unlocked = o.optBoolean("unlocked", true),
        )
    }
}

data class Board(
    val tenant: String,
    val alias: String,
    val mode: String,
    val score: Int,
    val maxScore: Int,
    val solved: Int,
    val total: Int,
    val challenges: List<Challenge>,
) {
    val realistic: Boolean get() = mode == "realistic"

    companion object {
        fun from(o: JSONObject): Board? {
            val p = o.optJSONObject("progress") ?: return null
            return Board(
                tenant = o.optString("tenant"),
                alias = o.optString("alias"),
                mode = o.optString("mode", "guided"),
                score = p.optInt("score"),
                maxScore = p.optInt("max_score"),
                solved = p.optInt("solved"),
                total = p.optInt("total"),
                challenges = p.optJSONArray("challenges").objects().map(Challenge::from),
            )
        }
    }
}

data class LeaderRow(val rank: Int, val alias: String, val score: Int, val solved: Int, val you: Boolean) {
    companion object {
        fun from(o: JSONObject) = LeaderRow(
            rank = o.optInt("rank"),
            alias = o.optString("alias"),
            score = o.optInt("score"),
            solved = o.optInt("solved"),
            you = o.optBoolean("you"),
        )
    }
}

data class Msg(val id: Long, val author: String, val body: String, val createdAt: String) {
    companion object {
        fun from(o: JSONObject) = Msg(o.optLong("id"), o.optString("author"), o.optString("body"), o.optString("created_at"))
    }
}

fun JSONArray?.objects(): List<JSONObject> {
    if (this == null) return emptyList()
    return (0 until length()).mapNotNull { optJSONObject(it) }
}

fun JSONArray?.strings(): List<String> {
    if (this == null) return emptyList()
    return (0 until length()).map { optString(it) }
}

/** Kobo to a naira string: 50000 -> ₦500.00 */
fun naira(kobo: Long): String {
    val neg = kobo < 0
    val k = if (neg) -kobo else kobo
    val whole = (k / 100).toString().reversed().chunked(3).joinToString(",").reversed()
    return (if (neg) "-" else "") + "₦" + whole + "." + (k % 100).toString().padStart(2, '0')
}

private fun parseInstant(iso: String): Instant? = try {
    OffsetDateTime.parse(iso).toInstant()
} catch (_: Exception) {
    try {
        Instant.parse(iso)
    } catch (_: Exception) {
        null
    }
}

private val dayFmt: DateTimeFormatter = DateTimeFormatter.ofPattern("d MMM, HH:mm")
private val fullFmt: DateTimeFormatter = DateTimeFormatter.ofPattern("EEE d MMM yyyy, HH:mm:ss")

/** "just now", "5 min ago", "3 h ago", then a date. */
fun timeAgo(iso: String): String {
    val t = parseInstant(iso) ?: return iso
    val d = Duration.between(t, Instant.now())
    return when {
        d.seconds < 45 -> "just now"
        d.toMinutes() < 60 -> "${d.toMinutes().coerceAtLeast(1)} min ago"
        d.toHours() < 24 -> "${d.toHours()} h ago"
        else -> dayFmt.format(t.atZone(ZoneId.systemDefault()))
    }
}

fun fullTime(iso: String): String {
    val t = parseInstant(iso) ?: return iso
    return fullFmt.format(t.atZone(ZoneId.systemDefault()))
}
