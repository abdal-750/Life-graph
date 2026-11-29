package app.lifegraph

import android.app.Activity
import android.os.Bundle
import android.widget.Button
import android.widget.EditText
import android.widget.TextView

class SettingsActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_settings)
        val s = Settings(this)
        val notes = findViewById<EditText>(R.id.notes_url)
        val api = findViewById<EditText>(R.id.api_url)
        val token = findViewById<EditText>(R.id.token)
        val status = findViewById<TextView>(R.id.status)
        notes.setText(s.notesUrl)
        api.setText(s.apiUrl)
        token.setText(s.token)
        findViewById<Button>(R.id.save).setOnClickListener {
            s.notesUrl = notes.text.toString()
            s.apiUrl = api.text.toString()
            s.token = token.text.toString()
            status.text = "Checking…"
            Thread {
                val ok = Api(s).ping()
                runOnUiThread {
                    status.text = if (ok) "Connected. Widgets will update." else "Can't reach Life Graph with this address and token."
                    if (ok) Widgets.refreshAll(this)
                }
            }.start()
        }
    }
}
