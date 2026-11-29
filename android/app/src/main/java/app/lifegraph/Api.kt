package app.lifegraph

import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL

/** Calls the lifegraph widget API. Blocking: call from a background thread. */
class Api(private val s: Settings) {
    class ApiException(message: String) : IOException(message)

    private fun call(method: String, path: String, body: JSONObject? = null): String {
        if (s.token.isBlank()) throw ApiException("Add your token in Life Graph settings")
        val c = URL(s.apiUrl.trimEnd('/') + path).openConnection() as HttpURLConnection
        try {
            c.requestMethod = method
            c.connectTimeout = 5000
            c.readTimeout = 10000
            c.setRequestProperty("Authorization", "Bearer ${s.token}")
            if (body != null) {
                c.doOutput = true
                c.setRequestProperty("Content-Type", "application/json")
                c.outputStream.use { it.write(body.toString().toByteArray()) }
            }
            val code = c.responseCode
            val text = (if (code < 400) c.inputStream else c.errorStream)?.bufferedReader()?.use { it.readText() } ?: ""
            if (code >= 400) {
                val msg = runCatching { JSONObject(text).optString("error") }.getOrNull()
                throw ApiException(if (!msg.isNullOrBlank()) msg else "Life Graph answered $code")
            }
            return text
        } finally {
            c.disconnect()
        }
    }

    fun widgets(): WidgetData {
        val json = call("GET", "/api/widgets")
        s.cachedWidgets = json
        return WidgetData.parse(json)
    }

    fun cached(): WidgetData? = s.cachedWidgets?.let { runCatching { WidgetData.parse(it) }.getOrNull() }

    fun capture(text: String): String = JSONObject(call("POST", "/api/capture", JSONObject().put("text", text))).optString("page")

    fun journal(text: String) { call("POST", "/api/journal", JSONObject().put("text", text)) }

    fun toggle(t: Task) {
        call("POST", "/api/tasks/toggle", JSONObject().put("page", t.page).put("line", t.line).put("text", t.text))
    }

    fun ping(): Boolean = runCatching { widgets(); true }.getOrDefault(false)
}
