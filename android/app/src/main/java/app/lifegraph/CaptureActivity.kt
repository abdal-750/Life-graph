package app.lifegraph

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.speech.RecognitionListener
import android.speech.RecognizerIntent
import android.speech.SpeechRecognizer
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast

/**
 * Quick note: type or speak, then save as a new Unsorted note or add to today's journal.
 * Speech is recognised on the phone only (Android 12+ on-device recognizer); audio never goes to a server.
 */
class CaptureActivity : Activity() {
    companion object {
        const val EXTRA_VOICE = "voice"
        const val EXTRA_JOURNAL = "journal"
        private const val MIC = 1
    }
    private lateinit var text: EditText
    private lateinit var mic: Button
    private var recognizer: SpeechRecognizer? = null
    private var prefix = ""
    private var saving = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_capture)
        setFinishOnTouchOutside(false) // a stray tap must not throw the note away
        text = findViewById(R.id.capture_text)
        mic = findViewById(R.id.mic)
        val journalFirst = intent.getBooleanExtra(EXTRA_JOURNAL, false)
        findViewById<TextView>(R.id.capture_title).text = if (journalFirst) "Add to today's journal" else "Quick note"
        mic.setOnClickListener { if (recognizer != null) stopListening() else listen() }
        findViewById<Button>(R.id.save_note).setOnClickListener { save(journal = false) }
        findViewById<Button>(R.id.save_journal).setOnClickListener { save(journal = true) }
        if (savedInstanceState == null && intent.getBooleanExtra(EXTRA_VOICE, false)) listen()
    }

    private fun onDeviceAvailable(): Boolean =
        Build.VERSION.SDK_INT >= 31 && SpeechRecognizer.isOnDeviceRecognitionAvailable(this)

    private fun listen() {
        when (voiceMode(Build.VERSION.SDK_INT, onDeviceAvailable())) {
            Voice.UNSUPPORTED -> return toast("Voice notes need Android 12 or newer (speech stays on the phone).")
            Voice.NEEDS_OFFLINE_PACK -> return toast("Download your language for offline speech: Settings → System → Languages → Speech / On-device recognition.")
            Voice.ON_DEVICE -> {}
        }
        if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(arrayOf(Manifest.permission.RECORD_AUDIO), MIC)
            return
        }
        if (Build.VERSION.SDK_INT < 31) return
        val r = SpeechRecognizer.createOnDeviceSpeechRecognizer(this)
        recognizer = r
        prefix = text.text.toString().trim().let { if (it.isEmpty()) "" else "$it " }
        r.setRecognitionListener(object : RecognitionListener {
            override fun onPartialResults(b: Bundle) = show(b)
            override fun onResults(b: Bundle) { show(b); stopListening() }
            override fun onError(error: Int) { stopListening() }
            override fun onReadyForSpeech(params: Bundle?) {}
            override fun onBeginningOfSpeech() {}
            override fun onRmsChanged(rmsdB: Float) {}
            override fun onBufferReceived(buffer: ByteArray?) {}
            override fun onEndOfSpeech() {}
            override fun onEvent(eventType: Int, params: Bundle?) {}
        })
        r.startListening(Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            .putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true)
            .putExtra(RecognizerIntent.EXTRA_PREFER_OFFLINE, true))
        mic.text = "■ Stop"
    }

    private fun show(b: Bundle) {
        val spoken = b.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION)?.firstOrNull() ?: return
        text.setText(prefix + spoken)
        text.setSelection(text.text.length)
    }

    private fun stopListening() {
        recognizer?.destroy()
        recognizer = null
        mic.text = "🎤"
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        if (requestCode == MIC && grantResults.firstOrNull() == PackageManager.PERMISSION_GRANTED) listen()
    }

    override fun onDestroy() {
        stopListening()
        super.onDestroy()
    }

    private fun toast(msg: String) = Toast.makeText(this, msg, Toast.LENGTH_LONG).show()

    private fun save(journal: Boolean) {
        val t = text.text.toString().trim()
        if (t.isEmpty() || saving) return
        saving = true
        stopListening()
        listOf(R.id.save_note, R.id.save_journal).forEach { findViewById<Button>(it).isEnabled = false }
        val api = Api(Settings(this))
        Thread {
            val result = runCatching { if (journal) { api.journal(t); "Added to today's journal" } else "Saved to Unsorted: " + api.capture(t) }
            runOnUiThread {
                result.onSuccess {
                    Toast.makeText(this, it, Toast.LENGTH_SHORT).show()
                    Widgets.refreshAll(this)
                    finish()
                }.onFailure {
                    saving = false
                    listOf(R.id.save_note, R.id.save_journal).forEach { id -> findViewById<Button>(id).isEnabled = true }
                    toast(it.message ?: "Couldn't save")
                }
            }
        }.start()
    }
}
