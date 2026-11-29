import XCTest
@testable import LifeGraphKit

final class ModelTests: XCTestCase {
    let json = """
    {"unsorted":3,"unsortedTitles":["A","B","C"],"conflicts":1,"unknownAreas":0,
     "journal":{"page":"Journal/2026-11-29","exists":true,"text":"## Notes\\n- slept well"},
     "tasks":[{"page":"Todo","line":2,"text":"water plants"},{"page":"مذكرة","line":1,"text":"مهمة"}],
     "roulette":[{"name":"Work","kind":"area","count":5},{"name":"Plan","kind":"note","count":2}],
     "pick":{"name":"Plan","kind":"note","count":2}}
    """

    func testParsesWidgetData() throws {
        let w = try WidgetData.parse(Data(json.utf8))
        XCTAssertEqual(w.unsorted, 3)
        XCTAssertEqual(w.conflicts, 1)
        XCTAssertEqual(w.journal.page, "Journal/2026-11-29")
        XCTAssertEqual(w.tasks[1], LGTask(page: "مذكرة", line: 1, text: "مهمة"))
        XCTAssertEqual(w.pick, Topic(name: "Plan", kind: "note", count: 2))
    }

    func testMissingFieldsAreEmpty() throws {
        let w = try WidgetData.parse(Data("{}".utf8))
        XCTAssertEqual(w.unsorted, 0)
        XCTAssertTrue(w.tasks.isEmpty)
        XCTAssertNil(w.pick)
    }

    func testPageURLEncodesEachSegment() {
        XCTAssertEqual(pageURL(base: "https://h.ts.net/", page: "Journal/2026-11-29")?.absoluteString, "https://h.ts.net/Journal/2026-11-29")
        XCTAssertEqual(pageURL(base: "https://h", page: "Life Areas")?.absoluteString, "https://h/Life%20Areas")
        XCTAssertEqual(pageURL(base: "https://h", page: "a?b#c")?.absoluteString, "https://h/a%3Fb%23c")
        XCTAssertEqual(pageURL(base: "https://h", page: "مذكرة")?.absoluteString, "https://h/%D9%85%D8%B0%D9%83%D8%B1%D8%A9")
    }

    func testLabels() throws {
        XCTAssertEqual(Topic(name: "Work", kind: "area", count: 5).label, "Write about: Work")
        XCTAssertEqual(Topic(name: "Plan", kind: "note", count: 2).page, "Plan")
        XCTAssertEqual(Topic(name: "Work", kind: "area", count: 5).page, "Life Areas")
        XCTAssertEqual(inboxLine(try WidgetData.parse(Data(json.utf8))), "3 unsorted · 1 conflict")
        XCTAssertEqual(inboxLine(try WidgetData.parse(Data("{}".utf8))), "Inbox clear")
        XCTAssertEqual(journalPreview("## Notes\n- slept well", max: 200), "- slept well")
        XCTAssertEqual(journalPreview("", max: 10), "Nothing yet today. Tap + to add.")
    }
}

final class PolicyTests: XCTestCase {
    func testTickAlwaysAsksForDone() {
        let b = tickBody(LGTask(page: "Todo", line: 2, text: "water"))
        XCTAssertEqual(b["page"] as? String, "Todo")
        XCTAssertEqual(b["line"] as? Int, 2)
        XCTAssertEqual(b["done"] as? Bool, true)
    }
    func testDictationAppendsToTypedText() {
        XCTAssertEqual(dictated(prefix: "", spoken: "hello"), "hello")
        XCTAssertEqual(dictated(prefix: "typed", spoken: "hello"), "typed hello")
        XCTAssertEqual(dictated(prefix: "typed ", spoken: "hello"), "typed hello")
    }
}
