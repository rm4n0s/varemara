import SwiftUI
import applib

// The library calls this function synchronously. Copy each borrowed string
// before returning to Varemara, which frees it immediately afterwards.
private final class Words {
    var values: [String] = []
}

private let receive: @convention(c) (UnsafeMutableRawPointer?, UnsafePointer<CChar>?, Int32) -> Void = {
    context, word, index in
    guard let context, let word else { return }
    let words = Unmanaged<Words>.fromOpaque(context).takeUnretainedValue()
    precondition(Int(index) == words.values.count)
    words.values.append(String(cString: word))
}

private struct Reading {
    let count: Int32
    let value: Int32
    let route: String
    let words: [String]

    init(_ text: String) {
        var input = Array(text.utf8) + [UInt8(0)]
        var buffer = [UInt8](repeating: 0, count: 160)
        let result = Words()
        count = applib_count(&input)
        value = applib_check(&input, &buffer, Int32(buffer.count))
        route = String(decoding: buffer.prefix { $0 != 0 }, as: UTF8.self)
        let callback = unsafeBitCast(receive, to: UnsafeMutableRawPointer.self)
        let n = applib_each(&input, callback, Unmanaged.passUnretained(result).toOpaque())
        precondition(n == count && result.values.count == Int(n))
        words = result.values
    }
}

// Exercise delivery on the UI thread, including a late post after teardown.
private func activation() -> Bool {
    let handle = applib_start()
    guard handle > 0 else { return false }
    var data: UInt8 = 1
    let posted = applib_post(handle, &data, 1)
    data = 0
    let taken = applib_take(handle, &data, 1)
    let stopped = applib_stop(handle)
    return posted == 1 && taken == 1 && data == 1 && stopped == 1 &&
        applib_post(handle, &data, 1) == -1
}

private struct SettingView: View {
    @State private var input = "width = 80"
    @State private var started = false
    private let ink = Color(red: 0.06, green: 0.19, blue: 0.19)
    private let teal = Color(red: 0.01, green: 0.42, blue: 0.36)
    private let paper = Color(red: 0.95, green: 0.97, blue: 0.95)

    private func labels(_ reading: Reading) -> [String] {
        let valid = reading.value >= 0
        return ["Varemara", "Setting inspector", "Input", input,
                valid ? "Parsed value" : "Error route",
                valid ? String(reading.value) : reading.route,
                "Words (\(reading.count))"] + reading.words +
                [valid ? "Try invalid input" : "Restore example"]
    }

    private func report(_ text: String) {
        for label in labels(Reading(text)) {
            print("screen: \(label)")
        }
        fflush(stdout)
    }

    var body: some View {
        let reading = Reading(input)
        let lines = labels(reading)
        let valid = reading.value >= 0
        return ZStack {
            paper.ignoresSafeArea()
            ScrollView {
                VStack(alignment: .leading, spacing: 26) {
                    VStack(alignment: .leading, spacing: 12) {
                        Label(lines[0], systemImage: "chevron.left.forwardslash.chevron.right")
                            .font(.headline).foregroundColor(teal)
                        Text(lines[1]).font(.largeTitle.bold())
                    }
                    VStack(alignment: .leading, spacing: 10) {
                        Text(lines[2]).font(.headline)
                        TextField("", text: $input)
                            .accessibilityLabel(lines[2])
                            .autocapitalization(.none).disableAutocorrection(true)
                            .font(.system(.title3, design: .monospaced))
                            .padding(18).background(Color.white)
                            .cornerRadius(14).overlay(RoundedRectangle(cornerRadius: 14)
                                .stroke(teal.opacity(0.35), lineWidth: 1))
                    }
                    VStack(alignment: .leading, spacing: 12) {
                        Label(lines[4], systemImage: valid ? "checkmark.circle.fill" : "exclamationmark.triangle.fill")
                            .font(.headline).foregroundColor(valid ? .mint : .orange)
                        Text(lines[5].replacingOccurrences(of: "->", with: "\n->"))
                            .font(valid ? .system(size: 54, weight: .semibold, design: .rounded)
                                        : .system(.body, design: .monospaced))
                            .fixedSize(horizontal: false, vertical: true)
                    }
                    .padding(22).frame(maxWidth: .infinity, alignment: .leading)
                    .foregroundColor(.white).background(ink).cornerRadius(20)
                    VStack(alignment: .leading, spacing: 12) {
                        Text(lines[6]).font(.headline)
                        ScrollView(.horizontal, showsIndicators: false) {
                            HStack {
                                ForEach(reading.words.indices, id: \.self) { i in
                                    Text(reading.words[i]).font(.system(.body, design: .monospaced))
                                        .padding(.horizontal, 15).padding(.vertical, 10)
                                        .background(teal.opacity(0.10)).clipShape(Capsule())
                                }
                            }
                        }
                    }
                    Button {
                        input = valid ? "width = wide" : "width = 80"
                    } label: {
                        Label(lines.last!, systemImage: "arrow.triangle.2.circlepath")
                            .font(.headline).frame(maxWidth: .infinity).padding(.vertical, 10)
                    }
                    .buttonStyle(.borderedProminent).tint(teal).foregroundColor(.white)
                }
                .foregroundColor(ink).padding(24).padding(.top, 14)
            }
        }
        .preferredColorScheme(.light)
        .onChange(of: input) { text in report(text) }
        .onAppear {
            guard !started else { return }
            precondition(activation())
            started = true
            report(input)
            if CommandLine.arguments.contains("--screen-test") {
                DispatchQueue.main.asyncAfter(deadline: .now() + 2) { input = "width = wide" }
                DispatchQueue.main.asyncAfter(deadline: .now() + 4) { exit(0) }
            }
        }
    }
}

@main
struct VaremaraApp: App {
    var body: some Scene {
        WindowGroup { SettingView() }
    }
}
