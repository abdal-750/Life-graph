package app.lifegraph

import android.content.Context

/** Where the notes and the widget API are, the device token, and the last widget data (shown when offline). */
class Settings(context: Context) {
    private val p = context.applicationContext.getSharedPreferences("lifegraph", Context.MODE_PRIVATE)
    var notesUrl: String
        get() = p.getString("notesUrl", "http://127.0.0.1:3000")!!
        set(v) = p.edit().putString("notesUrl", v.trim()).apply()
    var apiUrl: String
        get() = p.getString("apiUrl", "http://127.0.0.1:3001")!!
        set(v) = p.edit().putString("apiUrl", v.trim()).apply()
    var token: String
        get() = p.getString("token", "")!!
        set(v) = p.edit().putString("token", v.trim()).apply()
    var cachedWidgets: String?
        get() = p.getString("cachedWidgets", null)
        set(v) = p.edit().putString("cachedWidgets", v).apply()
}
