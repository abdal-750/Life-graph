package app.lifegraph

import android.annotation.SuppressLint
import android.app.Activity
import android.content.Intent
import android.os.Bundle
import android.view.Menu
import android.view.MenuItem
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient

/** SilverBullet in the app. Opens a page when started with EXTRA_PAGE (from a widget). */
class MainActivity : Activity() {
    companion object { const val EXTRA_PAGE = "page" }
    private lateinit var web: WebView
    private lateinit var settings: Settings

    @SuppressLint("SetJavaScriptEnabled")
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        settings = Settings(this)
        web = WebView(this)
        web.settings.javaScriptEnabled = true
        web.settings.domStorageEnabled = true
        web.settings.databaseEnabled = true
        web.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val url = request.url.toString()
                if (staysInApp(settings.notesUrl, url)) return false
                runCatching { startActivity(Intent(Intent.ACTION_VIEW, request.url)) }
                return true
            }
            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame) {
                    view.loadData(
                        "<body style='font-family:sans-serif;padding:24px'><h3>Life Graph isn't running</h3>" +
                            "<p>Start it in Termux (<code>bash ~/Life-graph/scripts/start.sh</code>), then pull to refresh " +
                            "or reopen the app. Check the address in Settings (menu ⋮).</p></body>", "text/html", "utf-8")
                }
            }
        }
        setContentView(web)
        open(intent)
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        open(intent)
    }

    private fun open(intent: Intent?) {
        val page = intent?.getStringExtra(EXTRA_PAGE)
        web.loadUrl(if (page.isNullOrBlank()) settings.notesUrl else pageUrl(settings.notesUrl, page))
    }

    @Deprecated("Activity API")
    override fun onBackPressed() {
        if (web.canGoBack()) web.goBack() else @Suppress("DEPRECATION") super.onBackPressed()
    }

    override fun onCreateOptionsMenu(menu: Menu): Boolean {
        menu.add(0, 1, 0, "Quick note")
        menu.add(0, 2, 1, "Reload")
        menu.add(0, 3, 2, "Settings")
        return true
    }

    override fun onOptionsItemSelected(item: MenuItem): Boolean {
        when (item.itemId) {
            1 -> startActivity(Intent(this, CaptureActivity::class.java))
            2 -> web.reload()
            3 -> startActivity(Intent(this, SettingsActivity::class.java))
        }
        return true
    }

    override fun onResume() {
        super.onResume()
        Widgets.refreshAll(this)
    }
}
