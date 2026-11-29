package app.lifegraph

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.view.View
import android.widget.RemoteViews
import android.widget.RemoteViewsService
import android.widget.Toast

/** Shared widget plumbing: show the last data at once, then fetch fresh data in the background. */
abstract class LgWidget : AppWidgetProvider() {
    abstract fun render(ctx: Context, data: WidgetData?, error: String?): RemoteViews

    override fun onUpdate(ctx: Context, mgr: AppWidgetManager, ids: IntArray) {
        val api = Api(Settings(ctx))
        draw(ctx, mgr, ids, api.cached(), null)
        val pending = goAsync()
        Thread {
            try {
                val fresh = runCatching { api.widgets() }
                draw(ctx, mgr, ids, fresh.getOrNull() ?: api.cached(), fresh.exceptionOrNull()?.message)
            } finally {
                pending.finish()
            }
        }.start()
    }

    private fun draw(ctx: Context, mgr: AppWidgetManager, ids: IntArray, data: WidgetData?, error: String?) {
        for (id in ids) mgr.updateAppWidget(id, render(ctx, data, error))
        if (this is TasksWidget) mgr.notifyAppWidgetViewDataChanged(ids, R.id.task_list)
    }

    override fun onReceive(ctx: Context, intent: Intent) {
        super.onReceive(ctx, intent)
        if (intent.action == Widgets.ACTION_REFRESH) Widgets.refresh(ctx, this::class.java)
    }
}

object Widgets {
    const val ACTION_REFRESH = "app.lifegraph.REFRESH"
    const val ACTION_TOGGLE = "app.lifegraph.TOGGLE"
    private val all = listOf(CaptureWidget::class.java, JournalWidget::class.java, InboxWidget::class.java,
        TasksWidget::class.java, RouletteWidget::class.java)

    fun refresh(ctx: Context, cls: Class<out AppWidgetProvider>) {
        val mgr = AppWidgetManager.getInstance(ctx)
        val ids = mgr.getAppWidgetIds(ComponentName(ctx, cls))
        if (ids.isEmpty()) return
        ctx.sendBroadcast(Intent(ctx, cls).setAction(AppWidgetManager.ACTION_APPWIDGET_UPDATE)
            .putExtra(AppWidgetManager.EXTRA_APPWIDGET_IDS, ids))
    }

    fun refreshAll(ctx: Context) = all.forEach { refresh(ctx, it) }

    fun openPage(ctx: Context, page: String?, req: Int): PendingIntent {
        val i = Intent(ctx, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
            .setData(Uri.parse("lifegraph://page/$req/${page ?: ""}"))
        if (page != null) i.putExtra(MainActivity.EXTRA_PAGE, page)
        return PendingIntent.getActivity(ctx, req, i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }

    fun capture(ctx: Context, req: Int, voice: Boolean = false, journal: Boolean = false): PendingIntent {
        val i = Intent(ctx, CaptureActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            .putExtra(CaptureActivity.EXTRA_VOICE, voice).putExtra(CaptureActivity.EXTRA_JOURNAL, journal)
        return PendingIntent.getActivity(ctx, req, i, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }

    fun refreshIntent(ctx: Context, cls: Class<out AppWidgetProvider>, req: Int): PendingIntent =
        PendingIntent.getBroadcast(ctx, req, Intent(ctx, cls).setAction(ACTION_REFRESH),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)

    fun status(views: RemoteViews, error: String?) {
        views.setViewVisibility(R.id.status, if (error == null) View.GONE else View.VISIBLE)
        views.setTextViewText(R.id.status, error ?: "")
    }
}

/** 1. Quick note: type or speak a note into Unsorted. */
class CaptureWidget : LgWidget() {
    override fun render(ctx: Context, data: WidgetData?, error: String?) = RemoteViews(ctx.packageName, R.layout.widget_capture).apply {
        setOnClickPendingIntent(R.id.btn_note, Widgets.capture(ctx, 10))
        setOnClickPendingIntent(R.id.btn_voice, Widgets.capture(ctx, 11, voice = true))
    }

    override fun onUpdate(ctx: Context, mgr: AppWidgetManager, ids: IntArray) {
        for (id in ids) mgr.updateAppWidget(id, render(ctx, null, null)) // needs no data
    }
}

/** 2. Today's journal: preview, tap to open, + to add. */
class JournalWidget : LgWidget() {
    override fun render(ctx: Context, data: WidgetData?, error: String?) = RemoteViews(ctx.packageName, R.layout.widget_journal).apply {
        setTextViewText(R.id.journal_text, journalPreview(data?.journal?.text ?: "", 400))
        setOnClickPendingIntent(R.id.journal_text, Widgets.openPage(ctx, data?.journal?.page?.ifBlank { null }, 20))
        setOnClickPendingIntent(R.id.journal_add, Widgets.capture(ctx, 21, journal = true))
        Widgets.status(this, error)
    }
}

/** 3. Inbox: unsorted notes and sync conflicts. */
class InboxWidget : LgWidget() {
    override fun render(ctx: Context, data: WidgetData?, error: String?) = RemoteViews(ctx.packageName, R.layout.widget_inbox).apply {
        setTextViewText(R.id.inbox_count, (data?.unsorted ?: 0).toString())
        setTextViewText(R.id.inbox_line, data?.let { inboxLine(it) } ?: "Open settings to connect")
        setOnClickPendingIntent(R.id.inbox_root, Widgets.openPage(ctx, "Unsorted", 30))
        Widgets.status(this, error)
    }
}

/** 4. To-do: open tasks from all notes; tick one to check it off in its note. */
class TasksWidget : LgWidget() {
    override fun render(ctx: Context, data: WidgetData?, error: String?) = RemoteViews(ctx.packageName, R.layout.widget_tasks).apply {
        val svc = Intent(ctx, TasksService::class.java).setData(Uri.parse("lifegraph://tasks"))
        @Suppress("DEPRECATION") setRemoteAdapter(R.id.task_list, svc)
        setEmptyView(R.id.task_list, R.id.task_empty)
        setPendingIntentTemplate(R.id.task_list, PendingIntent.getBroadcast(ctx, 40,
            Intent(ctx, TasksWidget::class.java).setAction(Widgets.ACTION_TOGGLE),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_MUTABLE))
        setOnClickPendingIntent(R.id.tasks_refresh, Widgets.refreshIntent(ctx, TasksWidget::class.java, 41))
        Widgets.status(this, error)
    }

    override fun onReceive(ctx: Context, intent: Intent) {
        super.onReceive(ctx, intent)
        if (intent.action != Widgets.ACTION_TOGGLE) return
        val task = Task(intent.getStringExtra("page") ?: return, intent.getIntExtra("line", 0), intent.getStringExtra("text") ?: return)
        val pending = goAsync()
        Thread {
            val r = runCatching { Api(Settings(ctx)).toggle(task) }
            android.os.Handler(ctx.mainLooper).post {
                if (r.isFailure) Toast.makeText(ctx, r.exceptionOrNull()?.message ?: "Couldn't update", Toast.LENGTH_LONG).show()
                Widgets.refreshAll(ctx)
                pending.finish()
            }
        }.start()
    }
}

class TasksService : RemoteViewsService() {
    override fun onGetViewFactory(intent: Intent): RemoteViewsFactory = object : RemoteViewsFactory {
        private var tasks = emptyList<Task>()
        override fun onCreate() {}
        override fun onDataSetChanged() { tasks = Api(Settings(applicationContext)).cached()?.tasks ?: emptyList() }
        override fun onDestroy() {}
        override fun getCount() = tasks.size
        override fun getViewAt(position: Int): RemoteViews {
            val t = tasks[position]
            return RemoteViews(packageName, R.layout.widget_task_item).apply {
                setTextViewText(R.id.task_text, t.text)
                setTextViewText(R.id.task_page, t.page)
                setOnClickFillInIntent(R.id.task_row, Intent().putExtra("page", t.page).putExtra("line", t.line).putExtra("text", t.text))
            }
        }
        override fun getLoadingView(): RemoteViews? = null
        override fun getViewTypeCount() = 1
        override fun getItemId(position: Int) = position.toLong()
        override fun hasStableIds() = false
    }
}

/** 5. Roulette: spins through what you write about most and suggests one. */
class RouletteWidget : LgWidget() {
    override fun render(ctx: Context, data: WidgetData?, error: String?) = RemoteViews(ctx.packageName, R.layout.widget_roulette).apply {
        val pick = data?.pick
        setTextViewText(R.id.roulette_pick, pick?.label() ?: "Write a few notes first")
        setTextViewText(R.id.roulette_options, data?.roulette?.joinToString(" · ") { it.name } ?: "")
        setOnClickPendingIntent(R.id.roulette_pick, Widgets.openPage(ctx, pick?.page(), 50))
        setOnClickPendingIntent(R.id.roulette_spin, Widgets.refreshIntent(ctx, RouletteWidget::class.java, 51))
        Widgets.status(this, error)
    }
}
