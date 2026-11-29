package app.lifegraph

import org.json.JSONObject
import java.net.URLEncoder

data class Task(val page: String, val line: Int, val text: String)

data class Topic(val name: String, val kind: String, val count: Int) {
    /** The page to open for this topic: the note itself, or the Life Areas page for an area. */
    fun page(): String = if (kind == "note") name else "Life Areas"
    fun label(): String = if (kind == "note") "Revisit: $name" else "Write about: $name"
}

data class Journal(val page: String, val exists: Boolean, val text: String)

/** What GET /api/widgets returns (see internal/notes in the Go code). */
data class WidgetData(
    val unsorted: Int,
    val unsortedTitles: List<String>,
    val conflicts: Int,
    val journal: Journal,
    val tasks: List<Task>,
    val roulette: List<Topic>,
    val pick: Topic?,
) {
    companion object {
        private fun topic(o: JSONObject?): Topic? =
            o?.let { Topic(it.optString("name"), it.optString("kind"), it.optInt("count")) }

        fun parse(json: String): WidgetData {
            val o = JSONObject(json)
            val j = o.optJSONObject("journal")
            val tasks = o.optJSONArray("tasks")
            val roulette = o.optJSONArray("roulette")
            val titles = o.optJSONArray("unsortedTitles")
            return WidgetData(
                unsorted = o.optInt("unsorted"),
                unsortedTitles = List(titles?.length() ?: 0) { titles!!.optString(it) },
                conflicts = o.optInt("conflicts"),
                journal = Journal(j?.optString("page") ?: "", j?.optBoolean("exists") ?: false, j?.optString("text") ?: ""),
                tasks = List(tasks?.length() ?: 0) {
                    val t = tasks!!.getJSONObject(it)
                    Task(t.optString("page"), t.optInt("line"), t.optString("text"))
                },
                roulette = List(roulette?.length() ?: 0) { topic(roulette!!.getJSONObject(it))!! },
                pick = topic(o.optJSONObject("pick")),
            )
        }
    }
}

/** URL of a SilverBullet page: every path segment encoded (spaces as %20, Arabic as UTF-8). */
fun pageUrl(base: String, page: String): String =
    base.trimEnd('/') + "/" + page.split("/").joinToString("/") {
        URLEncoder.encode(it, "UTF-8").replace("+", "%20")
    }

fun inboxLine(w: WidgetData): String {
    if (w.unsorted == 0 && w.conflicts == 0) return "Inbox clear"
    val parts = mutableListOf("${w.unsorted} unsorted")
    if (w.conflicts > 0) parts += "${w.conflicts} conflict" + if (w.conflicts > 1) "s" else ""
    return parts.joinToString(" · ")
}

fun journalPreview(text: String, max: Int): String {
    val lines = text.lines().filter { it.isNotBlank() && !it.startsWith("#") && !it.startsWith("\${") }
    val s = lines.joinToString("\n").trim()
    if (s.isEmpty()) return "Nothing yet today. Tap + to add."
    return if (s.length <= max) s else s.take(max) + "…"
}
