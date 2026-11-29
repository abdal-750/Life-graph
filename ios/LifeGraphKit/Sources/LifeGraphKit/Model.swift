import Foundation

public struct LGTask: Codable, Hashable, Identifiable, Sendable {
    public let page: String
    public let line: Int
    public let text: String
    public var id: String { "\(page)#\(line)" }
    public init(page: String, line: Int, text: String) { self.page = page; self.line = line; self.text = text }
}

public struct Topic: Codable, Hashable, Sendable {
    public let name: String
    public let kind: String
    public let count: Int
    public init(name: String, kind: String, count: Int) { self.name = name; self.kind = kind; self.count = count }
    /// The note itself, or the Life Areas page for an area.
    public var page: String { kind == "note" ? name : "Life Areas" }
    public var label: String { kind == "note" ? "Revisit: \(name)" : "Write about: \(name)" }
}

public struct Journal: Codable, Hashable, Sendable {
    public let page: String
    public let exists: Bool
    public let text: String
}

/// What GET /api/widgets returns (see internal/notes in the Go code).
public struct WidgetData: Codable, Hashable, Sendable {
    public let unsorted: Int
    public let unsortedTitles: [String]
    public let conflicts: Int
    public let journal: Journal
    public let tasks: [LGTask]
    public let roulette: [Topic]
    public let pick: Topic?

    public static let empty = WidgetData(unsorted: 0, unsortedTitles: [], conflicts: 0,
        journal: Journal(page: "", exists: false, text: ""), tasks: [], roulette: [], pick: nil)

    public init(unsorted: Int, unsortedTitles: [String], conflicts: Int, journal: Journal, tasks: [LGTask], roulette: [Topic], pick: Topic?) {
        self.unsorted = unsorted; self.unsortedTitles = unsortedTitles; self.conflicts = conflicts
        self.journal = journal; self.tasks = tasks; self.roulette = roulette; self.pick = pick
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        unsorted = try c.decodeIfPresent(Int.self, forKey: .unsorted) ?? 0
        unsortedTitles = try c.decodeIfPresent([String].self, forKey: .unsortedTitles) ?? []
        conflicts = try c.decodeIfPresent(Int.self, forKey: .conflicts) ?? 0
        journal = try c.decodeIfPresent(Journal.self, forKey: .journal) ?? Journal(page: "", exists: false, text: "")
        tasks = try c.decodeIfPresent([LGTask].self, forKey: .tasks) ?? []
        roulette = try c.decodeIfPresent([Topic].self, forKey: .roulette) ?? []
        pick = try c.decodeIfPresent(Topic.self, forKey: .pick)
    }

    public static func parse(_ data: Data) throws -> WidgetData { try JSONDecoder().decode(WidgetData.self, from: data) }
}

/// URL of a SilverBullet page, every path segment percent-encoded.
public func pageURL(base: String, page: String) -> URL? {
    var allowed = CharacterSet.alphanumerics
    allowed.insert(charactersIn: "-._~")
    let path = page.split(separator: "/", omittingEmptySubsequences: false)
        .map { String($0).addingPercentEncoding(withAllowedCharacters: allowed) ?? "" }
        .joined(separator: "/")
    var b = base
    while b.hasSuffix("/") { b.removeLast() }
    return URL(string: b + "/" + path)
}

public func inboxLine(_ w: WidgetData) -> String {
    if w.unsorted == 0 && w.conflicts == 0 { return "Inbox clear" }
    var parts = ["\(w.unsorted) unsorted"]
    if w.conflicts > 0 { parts.append("\(w.conflicts) conflict" + (w.conflicts > 1 ? "s" : "")) }
    return parts.joined(separator: " · ")
}

public func journalPreview(_ text: String, max: Int) -> String {
    let lines = text.split(separator: "\n").map(String.init)
        .filter { !$0.trimmingCharacters(in: .whitespaces).isEmpty && !$0.hasPrefix("#") && !$0.hasPrefix("${") }
    let s = lines.joined(separator: "\n").trimmingCharacters(in: .whitespacesAndNewlines)
    if s.isEmpty { return "Nothing yet today. Tap + to add." }
    return s.count <= max ? s : String(s.prefix(max)) + "…"
}
