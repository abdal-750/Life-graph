import SwiftUI
import Speech
import AVFoundation
import LifeGraphKit
import WidgetKit

/// Quick note: type or dictate (on-device speech when the phone supports it), save to Unsorted or the journal.
struct CaptureView: View {
    let mode: CaptureMode
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @State private var saving = false
    @State private var error: String?
    @State private var listener = Listener()

    var body: some View {
        NavigationStack {
            VStack(alignment: .leading, spacing: 12) {
                TextEditor(text: $text).frame(minHeight: 140).padding(6)
                    .overlay(RoundedRectangle(cornerRadius: 10).stroke(.quaternary))
                if let error { Text(error).font(.footnote).foregroundStyle(.red) }
                HStack {
                    Button { listener.isListening ? listener.stop() : startListening() } label: {
                        Label(listener.isListening ? "Stop" : "Speak", systemImage: listener.isListening ? "stop.circle" : "mic")
                    }.buttonStyle(.bordered)
                    Spacer()
                    Button("Journal") { Task { await save(journal: true) } }.buttonStyle(.bordered)
                    Button("Save note") { Task { await save(journal: false) } }.buttonStyle(.borderedProminent)
                }.disabled(saving)
            }
            .padding()
            .navigationTitle(mode.journal ? "Add to today" : "Quick note")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar { ToolbarItem(placement: .cancellationAction) { Button("Cancel") { listener.stop(); dismiss() } } }
            .onAppear { if mode.voice { startListening() } }
            .onChange(of: listener.problem) { _, p in if let p { error = p } }
        }
        .presentationDetents([.medium, .large])
    }

    private func startListening() {
        let prefix = text
        listener.start { text = dictated(prefix: prefix, spoken: $0) }
    }

    private func save(journal: Bool) async {
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !t.isEmpty else { return }
        listener.stop()
        saving = true
        defer { saving = false }
        do {
            if journal { try await API().journal(t) } else { try await API().capture(t) }
            WidgetCenter.shared.reloadAllTimelines()
            dismiss()
        } catch {
            self.error = error.localizedDescription
        }
    }
}

@Observable final class Listener {
    var isListening = false
    var problem: String?
    private let engine = AVAudioEngine()
    private var task: SFSpeechRecognitionTask?
    private var request: SFSpeechAudioBufferRecognitionRequest?

    func start(_ onText: @escaping (String) -> Void) {
        SFSpeechRecognizer.requestAuthorization { status in
            guard status == .authorized else { return }
            AVAudioApplication.requestRecordPermission { ok in
                guard ok else { return }
                DispatchQueue.main.async { self.begin(onText) }
            }
        }
    }

    private func begin(_ onText: @escaping (String) -> Void) {
        guard let rec = SFSpeechRecognizer(), rec.isAvailable else { problem = "Speech recognition isn't available."; return }
        // Speech must stay on the iPhone: refuse rather than send audio to a server.
        guard rec.supportsOnDeviceRecognition else {
            problem = "On-device dictation isn't available for this language on this iPhone, so voice notes are off."
            return
        }
        let req = SFSpeechAudioBufferRecognitionRequest()
        req.shouldReportPartialResults = true
        req.requiresOnDeviceRecognition = true
        do {
            let session = AVAudioSession.sharedInstance()
            try session.setCategory(.record, mode: .measurement, options: .duckOthers)
            try session.setActive(true, options: .notifyOthersOnDeactivation)
            let input = engine.inputNode
            input.installTap(onBus: 0, bufferSize: 1024, format: input.outputFormat(forBus: 0)) { buf, _ in req.append(buf) }
            engine.prepare()
            try engine.start()
        } catch { return }
        request = req
        isListening = true
        task = rec.recognitionTask(with: req) { [weak self] result, err in
            if let result { DispatchQueue.main.async { onText(result.bestTranscription.formattedString) } }
            if err != nil || result?.isFinal == true { DispatchQueue.main.async { self?.stop() } }
        }
    }

    func stop() {
        guard isListening else { return }
        engine.stop()
        engine.inputNode.removeTap(onBus: 0)
        request?.endAudio()
        task?.cancel()
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        isListening = false
    }
}
