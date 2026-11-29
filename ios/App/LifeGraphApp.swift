import SwiftUI
import LifeGraphKit
import WidgetKit

@main
struct LifeGraphApp: App {
    @State private var route = Route()
    var body: some Scene {
        WindowGroup {
            ContentView(route: route)
                .onOpenURL { route.handle($0) }
        }
    }
}

/// lifegraph://capture, lifegraph://capture?voice=1, lifegraph://journal, lifegraph://page/<name>
@Observable final class Route {
    var page: String?
    var capture: CaptureMode?
    func handle(_ url: URL) {
        let items = URLComponents(url: url, resolvingAgainstBaseURL: false)?.queryItems ?? []
        switch url.host() {
        case "capture": capture = CaptureMode(journal: false, voice: items.contains { $0.name == "voice" })
        case "journal": capture = CaptureMode(journal: true, voice: items.contains { $0.name == "voice" })
        case "page": page = url.path().removingPercentEncoding.map { String($0.dropFirst()) }
        default: break
        }
    }
}

struct CaptureMode: Identifiable, Equatable {
    let journal: Bool
    let voice: Bool
    var id: String { "\(journal)-\(voice)" }
}
