package app.lifegraph

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.os.Bundle
import android.speech.RecognizerIntent
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast

/**
 * Quick note: type or speak, then save as a new Unsorted note or add to today's journal.
 * Speech uses Android's own recognizer, preferring on-device recognition.
 */
class CaptureActivity : Activity() {
    companion object {
        const val EXTRA_VOICE = "voice"
        const val EXTRA_JOURNAL = "journal"
        private const val SPEECH = 1
    }
    private lateinit var text: EditText

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_capture)
        text = findViewById(R.id.capture_text)
        val journalFirst = intent.getBooleanExtra(EXTRA_JOURNAL, false)
        findViewById<TextView>(R.id.capture_title).text = if (journalFirst) "Add to today's journal" else "Quick note"
        findViewById<Button>(R.id.mic).setOnClickListener { listen() }
        findViewById<Button>(R.id.save_note).setOnClickListener { save(journal = false) }
        findViewById<Button>(R.id.save_journal).setOnClickListener { save(journal = true) }
        if (savedInstanceState == null && intent.getBooleanExtra(EXTRA_VOICE, false)) listen()
    }

    private fun listen() {
        val i = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            .putExtra(RecognizerIntent.EXTRA_PREFER_OFFLINE, true)
            .putExtra(RecognizerIntent.EXTRA_PROMPT, "Speak your note")
        try {
            @Suppress("DEPRECATION") startActivityForResult(i, SPEECH)
        } catch (e: ActivityNotFoundException) {
            Toast.makeText(this, "No speech recognizer on this phone", Toast.LENGTH_LONG).show()
        }
    }

    @Deprecated("Activity API")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        @Suppress("DEPRECATION") super.onActivityResult(requestCode, resultCode, data)
        if (requestCode == SPEECH && resultCode == RESULT_OK) {
            val spoken = data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull() ?: return
            val cur = text.text.toString().trim()
            text.setText(if (cur.isEmpty()) spoken else "$cur $spoken")
            text.setSelection(text.text.length)
        }
    }

    private fun save(journal: Boolean) {
        val t = text.text.toString().trim()
        if (t.isEmpty()) return
        val api = Api(Settings(this))
        Thread {
            val result = runCatching { if (journal) { api.journal(t); "Added to today's journal" } else "Saved to Unsorted: " + api.capture(t) }
            runOnUiThread {
                result.onSuccess {
                    Toast.makeText(this, it, Toast.LENGTH_SHORT).show()
                    Widgets.refreshAll(this)
                    finish()
                }.onFailure {
                    Toast.makeText(this, it.message ?: "Couldn't save", Toast.LENGTH_LONG).show()
                }
            }
        }.start()
    }
}
