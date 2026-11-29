import Foundation

/// Settings and the last widget data, shared between the app and the widgets through an App Group.
public final class Store: @unchecked Sendable {
    public static let appGroup = "group.app.lifegraph"
    public static let shared = Store()
    private let d: UserDefaults

    public init(defaults: UserDefaults? = UserDefaults(suiteName: Store.appGroup)) { d = defaults ?? .standard }

    /// Your laptop or home base, e.g. https://base.your-tailnet.ts.net (tailscale serve).
    public var notesURL: String {
        get { d.string(forKey: "notesURL") ?? "" }
        set { d.set(newValue.trimmingCharacters(in: .whitespaces), forKey: "notesURL") }
    }
    /// The widget API, e.g. https://base.your-tailnet.ts.net:8443
    public var apiURL: String {
        get { d.string(forKey: "apiURL") ?? "" }
        set { d.set(newValue.trimmingCharacters(in: .whitespaces), forKey: "apiURL") }
    }
    public var token: String {
        get { d.string(forKey: "token") ?? "" }
        set { d.set(newValue.trimmingCharacters(in: .whitespacesAndNewlines), forKey: "token") }
    }
    public var cached: WidgetData? {
        get { d.data(forKey: "cached").flatMap { try? WidgetData.parse($0) } }
        set { d.set(newValue.flatMap { try? JSONEncoder().encode($0) }, forKey: "cached") }
    }
}
