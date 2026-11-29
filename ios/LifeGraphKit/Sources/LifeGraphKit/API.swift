import Foundation

public struct APIError: LocalizedError, Sendable {
    public let message: String
    public var errorDescription: String? { message }
}

/// Client for the lifegraph widget API.
public struct API: Sendable {
    let base: String
    let token: String
    public init(store: Store = .shared) { base = store.apiURL; token = store.token }
    public init(base: String, token: String) { self.base = base; self.token = token }

    private func call(_ method: String, _ path: String, body: [String: Any]? = nil) async throws -> Data {
        guard !token.isEmpty, let url = URL(string: base.trimmingCharacters(in: CharacterSet(charactersIn: "/")) + path) else {
            throw APIError(message: "Add the address and token in Life Graph settings")
        }
        var req = URLRequest(url: url, timeoutInterval: 10)
        req.httpMethod = method
        req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        if let body {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        let (data, res) = try await URLSession.shared.data(for: req)
        let code = (res as? HTTPURLResponse)?.statusCode ?? 0
        if code >= 400 {
            let msg = (try? JSONSerialization.jsonObject(with: data) as? [String: Any])?["error"] as? String
            throw APIError(message: msg ?? "Life Graph answered \(code)")
        }
        return data
    }

    public func widgets(store: Store = .shared) async throws -> WidgetData {
        let w = try WidgetData.parse(try await call("GET", "/api/widgets"))
        store.cached = w
        return w
    }

    @discardableResult
    public func capture(_ text: String) async throws -> String {
        let d = try await call("POST", "/api/capture", body: ["text": text])
        return ((try? JSONSerialization.jsonObject(with: d) as? [String: Any])?["page"] as? String) ?? ""
    }

    public func journal(_ text: String) async throws { _ = try await call("POST", "/api/journal", body: ["text": text]) }

    /// Widgets only ever tick, so a double tap can't undo it.
    public func tick(_ t: LGTask) async throws {
        _ = try await call("POST", "/api/tasks/toggle", body: tickBody(t))
    }
}

public func tickBody(_ t: LGTask) -> [String: Any] { ["page": t.page, "line": t.line, "text": t.text, "done": true] }

/// Dictation adds to what was already typed instead of replacing it.
public func dictated(prefix: String, spoken: String) -> String {
    let p = prefix.trimmingCharacters(in: .whitespacesAndNewlines)
    return p.isEmpty ? spoken : p + " " + spoken
}
