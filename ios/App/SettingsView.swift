import SwiftUI
import LifeGraphKit
import WidgetKit

struct SettingsView: View {
    @Environment(\.dismiss) private var dismiss
    @State private var notes = Store.shared.notesURL
    @State private var api = Store.shared.apiURL
    @State private var token = Store.shared.token
    @State private var status = ""

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    TextField("https://base.your-tailnet.ts.net", text: $notes).textInputAutocapitalization(.never).keyboardType(.URL)
                } header: { Text("Notes address") } footer: { Text("Your laptop or home base, reached through Tailscale.") }
                Section {
                    TextField("https://base.your-tailnet.ts.net:8443", text: $api).textInputAutocapitalization(.never).keyboardType(.URL)
                } header: { Text("Widget address") }
                Section {
                    SecureField("token", text: $token)
                } header: { Text("Token") } footer: { Text("On that computer run: lifegraph token") }
                Section {
                    Button("Save and test") { Task { await save() } }
                    if !status.isEmpty { Text(status).font(.footnote) }
                }
            }
            .navigationTitle("Settings")
            .toolbar { ToolbarItem(placement: .confirmationAction) { Button("Done") { dismiss() } } }
        }
    }

    private func save() async {
        let s = Store.shared
        s.notesURL = notes; s.apiURL = api; s.token = token
        status = "Checking…"
        do {
            _ = try await API().widgets()
            status = "Connected. Widgets will update."
            WidgetCenter.shared.reloadAllTimelines()
        } catch {
            status = error.localizedDescription
        }
    }
}
