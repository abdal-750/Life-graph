import SwiftUI
import WebKit
import LifeGraphKit
import WidgetKit

struct ContentView: View {
    @Bindable var route: Route
    @State private var showSettings = Store.shared.notesURL.isEmpty
    @State private var reloadToken = 0

    var body: some View {
        NavigationStack {
            Group {
                if let url = currentURL {
                    NotesWebView(url: url, reloadToken: reloadToken)
                } else {
                    ContentUnavailableView("Connect Life Graph", systemImage: "point.3.connected.trianglepath.dotted",
                        description: Text("Add your laptop or home base address in Settings."))
                }
            }
            .navigationTitle("Life Graph")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItemGroup(placement: .topBarTrailing) {
                    Button { route.capture = CaptureMode(journal: false, voice: false) } label: { Image(systemName: "square.and.pencil") }
                    Button { reloadToken += 1 } label: { Image(systemName: "arrow.clockwise") }
                    Button { showSettings = true } label: { Image(systemName: "gearshape") }
                }
            }
        }
        .sheet(isPresented: $showSettings) { SettingsView() }
        .sheet(item: $route.capture) { CaptureView(mode: $0) }
        .task { WidgetCenter.shared.reloadAllTimelines() }
    }

    private var currentURL: URL? {
        let base = Store.shared.notesURL
        guard !base.isEmpty else { return nil }
        if let p = route.page, !p.isEmpty { return pageURL(base: base, page: p) }
        return URL(string: base)
    }
}

struct NotesWebView: UIViewRepresentable {
    let url: URL
    let reloadToken: Int
    func makeUIView(context: Context) -> WKWebView {
        let w = WKWebView(frame: .zero, configuration: WKWebViewConfiguration())
        w.allowsBackForwardNavigationGestures = true
        w.load(URLRequest(url: url))
        context.coordinator.last = (url, reloadToken)
        return w
    }
    func updateUIView(_ w: WKWebView, context: Context) {
        if context.coordinator.last?.0 != url { w.load(URLRequest(url: url)) }
        else if context.coordinator.last?.1 != reloadToken { w.reload() }
        context.coordinator.last = (url, reloadToken)
    }
    func makeCoordinator() -> Coordinator { Coordinator() }
    final class Coordinator { var last: (URL, Int)? }
}
