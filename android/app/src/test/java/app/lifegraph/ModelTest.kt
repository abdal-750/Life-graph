package app.lifegraph

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ModelTest {
    private val json = """
        {"unsorted":3,"unsortedTitles":["A","B","C"],"conflicts":1,"unknownAreas":0,
         "journal":{"page":"Journal/2026-11-29","exists":true,"text":"## Notes\n- slept well"},
         "tasks":[{"page":"Todo","line":2,"text":"water plants"},{"page":"مذكرة","line":1,"text":"مهمة"}],
         "roulette":[{"name":"Work","kind":"area","count":5},{"name":"Plan","kind":"note","count":2}],
         "pick":{"name":"Plan","kind":"note","count":2}}
    """.trimIndent()

    @Test fun parsesWidgetData() {
        val w = WidgetData.parse(json)
        assertEquals(3, w.unsorted)
        assertEquals(1, w.conflicts)
        assertEquals("Journal/2026-11-29", w.journal.page)
        assertTrue(w.journal.exists)
        assertEquals(2, w.tasks.size)
        assertEquals(Task("مذكرة", 1, "مهمة"), w.tasks[1])
        assertEquals(Topic("Plan", "note", 2), w.pick)
        assertEquals(2, w.roulette.size)
    }

    @Test fun missingFieldsAreEmptyNotCrashes() {
        val w = WidgetData.parse("{}")
        assertEquals(0, w.unsorted)
        assertEquals(0, w.tasks.size)
        assertNull(w.pick)
        assertEquals("", w.journal.page)
    }

    @Test fun pageUrlsEncodeEachSegment() {
        assertEquals("http://127.0.0.1:3000/Journal/2026-11-29", pageUrl("http://127.0.0.1:3000/", "Journal/2026-11-29"))
        assertEquals("http://127.0.0.1:3000/Life%20Areas", pageUrl("http://127.0.0.1:3000", "Life Areas"))
        assertEquals("http://h/%D9%85%D8%B0%D9%83%D8%B1%D8%A9", pageUrl("http://h", "مذكرة"))
        assertEquals("http://h/a%3Fb%23c", pageUrl("http://h", "a?b#c"))
    }

    @Test fun topicPageAndLabel() {
        assertEquals("Plan", Topic("Plan", "note", 2).page())
        assertEquals("Life Areas", Topic("Work", "area", 5).page())
        assertEquals("Write about: Work", Topic("Work", "area", 5).label())
        assertEquals("Revisit: Plan", Topic("Plan", "note", 2).label())
    }

    @Test fun inboxLine() {
        assertEquals("3 unsorted · 1 conflict", inboxLine(WidgetData.parse(json)))
        assertEquals("Inbox clear", inboxLine(WidgetData.parse("{}")))
    }

    @Test fun journalPreviewDropsHeadingsAndLimitsLength() {
        assertEquals("- slept well", journalPreview("## Notes\n- slept well", 200))
        assertEquals("abc…", journalPreview("abcdef", 3))
        assertEquals("Nothing yet today. Tap + to add.", journalPreview("", 100))
    }
}

class PolicyTest {
    @Test fun linksOnTheNotesServerStayInTheApp() {
        assertTrue(staysInApp("http://127.0.0.1:3000", "http://127.0.0.1:3000/Journal/x"))
        assertTrue(!staysInApp("http://127.0.0.1:3000", "https://example.com/page"))
        assertTrue(!staysInApp("http://127.0.0.1:3000", "http://127.0.0.1:8384/"))
    }

    @Test fun voiceOnlyOnDevice() {
        assertEquals(Voice.ON_DEVICE, voiceMode(sdk = 33, onDeviceAvailable = true))
        assertEquals(Voice.NEEDS_OFFLINE_PACK, voiceMode(sdk = 33, onDeviceAvailable = false))
        assertEquals(Voice.UNSUPPORTED, voiceMode(sdk = 30, onDeviceAvailable = false))
    }

    @Test fun tickRequestAlwaysAsksForDone() {
        val b = tickBody(Task("Todo", 2, "water"))
        assertEquals("Todo", b.getString("page"))
        assertEquals(2, b.getInt("line"))
        assertEquals("water", b.getString("text"))
        assertEquals(true, b.getBoolean("done"))
    }
}
