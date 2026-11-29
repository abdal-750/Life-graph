import WidgetKit
import SwiftUI
import AppIntents
import LifeGraphKit

// MARK: - Data

struct Entry: TimelineEntry {
    let date: Date
    let data: WidgetData
    let error: String?
}

struct Provider: TimelineProvider {
    func placeholder(in context: Context) -> Entry { Entry(date: .now, data: .empty, error: nil) }
    func getSnapshot(in context: Context, completion: @escaping (Entry) -> Void) {
        completion(Entry(date: .now, data: Store.shared.cached ?? .empty, error: nil))
    }
    func getTimeline(in context: Context, completion: @escaping (Timeline<Entry>) -> Void) {
        Task {
            var entry: Entry
            do { entry = Entry(date: .now, data: try await API().widgets(), error: nil) }
            catch { entry = Entry(date: .now, data: Store.shared.cached ?? .empty, error: error.localizedDescription) }
            completion(Timeline(entries: [entry], policy: .after(.now.addingTimeInterval(30 * 60))))
        }
    }
}

// MARK: - Intents (buttons inside widgets, iOS 17+)

struct ToggleTaskIntent: AppIntent {
    static let title: LocalizedStringResource = "Tick a task"
    @Parameter(title: "Page") var page: String
    @Parameter(title: "Line") var line: Int
    @Parameter(title: "Text") var text: String
    init() {}
    init(_ t: LGTask) { page = t.page; line = t.line; text = t.text }
    func perform() async throws -> some IntentResult {
        try await API().tick(LGTask(page: page, line: line, text: text))
        return .result()
    }
}

/// The widget reloads after any intent; the server picks a new roulette topic each time.
struct SpinIntent: AppIntent {
    static let title: LocalizedStringResource = "Spin the roulette"
    func perform() async throws -> some IntentResult { .result() }
}

// MARK: - Views

private func pageLink(_ page: String?) -> URL {
    guard let page, !page.isEmpty else { return URL(string: "lifegraph://home")! }
    return pageURL(base: "lifegraph://page", page: page) ?? URL(string: "lifegraph://home")!
}

struct Card<Content: View>: View {
    let title: String
    let error: String?
    @ViewBuilder var content: Content
    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(.headline)
            content
            if let error { Text(error).font(.caption2).foregroundStyle(.secondary).lineLimit(1) }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .containerBackground(.fill.tertiary, for: .widget)
    }
}

struct QuickNoteView: View {
    @Environment(\.widgetFamily) var family
    var body: some View {
        if family == .systemSmall {
            // Small widgets can't hold separate links: the whole widget opens a quick note.
            VStack(spacing: 6) {
                Image(systemName: "square.and.pencil").font(.title)
                Text("Quick note").font(.headline)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .containerBackground(.fill.tertiary, for: .widget)
            .widgetURL(URL(string: "lifegraph://capture")!)
        } else {
            buttons
        }
    }
    var buttons: some View {
        HStack(spacing: 8) {
            Link(destination: URL(string: "lifegraph://capture")!) {
                Label("Note", systemImage: "square.and.pencil").frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(.quaternary, in: RoundedRectangle(cornerRadius: 14))
            }
            Link(destination: URL(string: "lifegraph://capture?voice=1")!) {
                Label("Voice", systemImage: "mic").frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(.quaternary, in: RoundedRectangle(cornerRadius: 14))
            }
        }
        .font(.headline)
        .containerBackground(.fill.tertiary, for: .widget)
    }
}

struct TodayView: View {
    let entry: Entry
    @Environment(\.widgetFamily) var family
    var body: some View {
        Card(title: "Today", error: entry.error) {
            Text(journalPreview(entry.data.journal.text, max: 300)).font(.caption).frame(maxHeight: .infinity, alignment: .topLeading)
            if family != .systemSmall {
                Link(destination: URL(string: "lifegraph://journal")!) { Label("Add", systemImage: "plus.circle.fill").font(.caption) }
            }
        }
        // Small: the whole widget adds to the journal (links inside small widgets are ignored by iOS).
        .widgetURL(family == .systemSmall ? URL(string: "lifegraph://journal")! : pageLink(entry.data.journal.page))
    }
}

struct InboxView: View {
    let entry: Entry
    var body: some View {
        Card(title: "Inbox", error: entry.error) {
            Text("\(entry.data.unsorted)").font(.system(size: 34, weight: .bold))
            Text(inboxLine(entry.data)).font(.caption).foregroundStyle(.secondary)
        }
        .widgetURL(pageLink("Unsorted"))
    }
}

struct TodoView: View {
    let entry: Entry
    @Environment(\.widgetFamily) var family
    var body: some View {
        Card(title: "To-do", error: entry.error) {
            if entry.data.tasks.isEmpty {
                Text("Nothing to do 🎉").font(.caption).foregroundStyle(.secondary)
            }
            ForEach(entry.data.tasks.prefix(family == .systemLarge ? 9 : 4)) { t in
                Button(intent: ToggleTaskIntent(t)) {
                    HStack(alignment: .top) {
                        Image(systemName: "circle")
                        VStack(alignment: .leading) {
                            Text(t.text).font(.caption).lineLimit(2)
                            Text(t.page).font(.caption2).foregroundStyle(.secondary).lineLimit(1)
                        }
                    }
                }.buttonStyle(.plain)
            }
        }
    }
}

struct RouletteView: View {
    let entry: Entry
    @Environment(\.widgetFamily) var family
    var body: some View {
        Card(title: "Roulette", error: entry.error) {
            if let pick = entry.data.pick {
                Link(destination: pageLink(pick.page)) { Text(pick.label).font(.title3.bold()).lineLimit(2) }
            } else {
                Text("Write a few notes first").font(.caption).foregroundStyle(.secondary)
            }
            Text(entry.data.roulette.map(\.name).joined(separator: " · ")).font(.caption2).foregroundStyle(.secondary).lineLimit(2)
            Button(intent: SpinIntent()) { Label("Spin", systemImage: "dice") }.font(.caption)
        }
        .widgetURL(family == .systemSmall ? pageLink(entry.data.pick?.page) : nil)
    }
}

// MARK: - Widgets

struct QuickNoteWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "quicknote", provider: Provider()) { _ in QuickNoteView() }
            .configurationDisplayName("Quick note").description("Type or speak a note into Unsorted.")
            .supportedFamilies([.systemSmall, .systemMedium])
    }
}
struct TodayWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "today", provider: Provider()) { TodayView(entry: $0) }
            .configurationDisplayName("Today").description("Today's journal.")
            .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}
struct InboxWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "inbox", provider: Provider()) { InboxView(entry: $0) }
            .configurationDisplayName("Inbox").description("Unsorted notes and sync conflicts.")
            .supportedFamilies([.systemSmall])
    }
}
struct TodoWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "todo", provider: Provider()) { TodoView(entry: $0) }
            .configurationDisplayName("To-do").description("Open tasks from your notes. Tap to tick.")
            .supportedFamilies([.systemMedium, .systemLarge])
    }
}
struct RouletteWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: "roulette", provider: Provider()) { RouletteView(entry: $0) }
            .configurationDisplayName("Roulette").description("Suggests something you write about to revisit.")
            .supportedFamilies([.systemSmall, .systemMedium])
    }
}

@main
struct LifeGraphWidgets: WidgetBundle {
    var body: some Widget {
        QuickNoteWidget()
        TodayWidget()
        InboxWidget()
        TodoWidget()
        RouletteWidget()
    }
}
