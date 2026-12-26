package meeting_test

// The cursors at the meeting actor: the last position of each user per tick, in the message of the
// drawings, for the readers granted the capability; who sees whom under hideViewersCursor; the full
// set for a reader that comes late; and every way a cursor leaves.

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"bbb-whiteboard-server/internal/akka"
	"bbb-whiteboard-server/internal/meeting"
	"bbb-whiteboard-server/internal/meeting/meetingtest"
	"bbb-whiteboard-server/internal/model"
)

func cursorHarness(t *testing.T, mods ...func(*meeting.Options)) *harness {
	t.Helper()
	return newHarness(t, append([]func(*meeting.Options){func(o *meeting.Options) {
		o.Protocol = stProtocol("batch", "preview-delta", "view", "cursors")
		o.Protocol.Tiers = stTiersOn()
		o.DeliverBeforeCommit = true
		o.SeqGap = 1000
	}}, mods...)...)
}

func cursorCaps() *meeting.Caps { return stCaps("batch", "preview-delta", "view", "cursors") }

// cursorsIn is the cursors frames of parts as JSON of their list, with "full:" before a full one.
func cursorsIn(parts []stPart) []string {
	out := []string{}
	for _, p := range stOfType(parts, "cursors") {
		b, _ := json.Marshal(p.m["c"])
		s := string(b)
		if p.m["full"] == true {
			s = "full:" + s
		}
		out = append(out, s)
	}
	return out
}

func (c *stClient) wantCursors(why string, want ...string) {
	c.t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := cursorsIn(c.parts()); !reflect.DeepEqual(got, want) {
		c.t.Fatalf("%s: %s got cursors %v, want %v", why, c.user, got, want)
	}
}

func (c *stClient) point(x, y float64) {
	c.t.Helper()
	c.canPreview(page1)
	c.sess.Cursor(page1, x, y, true)
}

func TestCursorsLastPositionOncePerTickWithTheDrawings(t *testing.T) {
	h := cursorHarness(t)
	a, b := h.stConnect("writer", cursorCaps()), h.stConnect("writer2", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	legacy := h.stConnect("mod", stCaps("batch", "preview-delta", "view"))
	a.point(1, 2)
	a.point(3.14159, -2.55)
	b.point(1e6, 0)
	a.commit("t1", "r1")
	h.settle()
	h.advance()
	want := `[["writer",3.1,-2.6],["writer2",1000000,0]]`
	parts := viewer.parts()
	if got := cursorsIn(parts); !reflect.DeepEqual(got, []string{want}) {
		t.Fatalf("viewer: cursors %v, want %s", got, want)
	}
	if ids := stElementIDsOf(stOfType(parts, "elements")); !reflect.DeepEqual(ids, []string{"r1"}) {
		t.Fatalf("the drawing did not come in the same tick: %v", stTypesOf(parts))
	}
	b.wantCursors("a writer", want)
	if got := cursorsIn(legacy.parts()); len(got) != 0 {
		t.Fatalf("a socket without the capability got %v", got)
	}
	a.forget()
	// The same place again is no change, and a quiet board sends nothing.
	b.sess.Cursor(page1, 1e6, 0, true)
	h.advance()
	viewer.noTick("nothing moved")
}

func TestCursorsOnlyOfWhoMayDrawOnASubscribedPage(t *testing.T) {
	h := cursorHarness(t)
	a, viewer := h.stConnect("writer", cursorCaps()), h.stConnect("viewer", cursorCaps())
	a.canPreview(page1)
	viewer.sess.Cursor(page1, 1, 1, true)
	a.sess.Cursor(page2, 1, 1, true)
	a.sess.Cursor(page1, 1e10, 1, true)
	h.advance()
	a.noTick("a reader's, an unsubscribed page's and an absurd position")
}

func TestCursorsLeave(t *testing.T) {
	for name, leave := range map[string]func(h *harness, a *stClient){
		"the pointer left the board": func(_ *harness, a *stClient) { a.sess.Cursor(page1, 0, 0, false) },
		"the page was left":          func(_ *harness, a *stClient) { a.send(`{"t":"unsubscribe","pageId":"` + page1 + `"}`) },
		"the socket closed":          func(_ *harness, a *stClient) { a.sess.Leave() },
		"write access was taken away": func(h *harness, _ *stClient) {
			h.route(akka.WriteAccess, map[string]any{"userId": "writer", "whiteboardWriteAccess": false})
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := cursorHarness(t)
			a, viewer := h.stConnect("writer", cursorCaps()), h.stConnect("viewer", cursorCaps())
			a.point(5, 5)
			h.advance()
			viewer.wantCursors("the move", `[["writer",5,5]]`)
			leave(h, a)
			h.settle()
			h.advance()
			viewer.wantCursors(name, `[["writer"]]`)
			h.stConnect("mod", cursorCaps())
			h.advance()
			viewer.noTick("told once")
		})
	}
}

// TestCursorsThatCameAndWentInOneTickAreNotSent also covers a position written while the right went.
func TestCursorsThatCameAndWentInOneTickAreNotSent(t *testing.T) {
	h := cursorHarness(t)
	a, viewer := h.stConnect("writer", cursorCaps()), h.stConnect("viewer", cursorCaps())
	a.point(5, 5)
	a.sess.Cursor(page1, 0, 0, false)
	h.advance()
	viewer.noTick("nobody saw it")
}

func TestCursorsOfAReaderThatComesLater(t *testing.T) {
	h := cursorHarness(t)
	a, b := h.stConnect("writer", cursorCaps()), h.stConnect("writer2", cursorCaps())
	a.point(1, 1)
	b.point(2, 2)
	h.advance()
	h.settle()
	late := h.stJoin("viewer", cursorCaps())
	late.hello()
	late.send(`{"t":"subscribe","pageId":"` + page1 + `"}`)
	var got []string
	for i := 0; i < 5; i++ {
		h.advance()
		h.settle()
	}
	got = cursorsIn(stPartsOf(t, late.peer.Ticks()))
	if want := []string{`full:[["writer",1,1],["writer2",2,2]]`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a late reader got %v, want %v", got, want)
	}
	late.forget()
	a.point(3, 3)
	h.advance()
	late.wantCursors("then the changes", `[["writer",3,3]]`)
}

// TestCursorsOfASlowReader: what a congested socket misses comes back whole.
func TestCursorsOfASlowReader(t *testing.T) {
	h := cursorHarness(t)
	a, b := h.stConnect("writer", cursorCaps()), h.stConnect("writer2", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	a.point(1, 1)
	b.point(2, 2)
	h.advance()
	viewer.wantCursors("before", `[["writer",1,1],["writer2",2,2]]`)
	viewer.peer.SetSkips(true)
	a.point(9, 9)
	b.sess.Cursor(page1, 0, 0, false)
	h.advance()
	h.advance()
	viewer.noTick("congested")
	viewer.peer.SetSkips(false)
	h.advance()
	viewer.wantCursors("caught up", `full:[["writer",9,9]]`)
}

func TestCursorsUnderHideViewersCursor(t *testing.T) {
	h := cursorHarness(t)
	stWithViewers(h, "viewer2")
	a, mod := h.stConnect("writer", cursorCaps()), h.stConnect("mod", cursorCaps())
	pres := h.stConnect("presenter", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	a.point(1, 1)
	mod.point(2, 2)
	pres.point(3, 3)
	h.advance()
	all := `[["writer",1,1],["mod",2,2],["presenter",3,3]]`
	viewer.wantCursors("without the lock", all)
	mod.forget()

	h.route(akka.LockSettings, map[string]any{"hideViewersCursor": true})
	h.settle()
	h.advance()
	viewer.wantCursors("the lock takes the viewers' cursors away", `full:[["mod",2,2],["presenter",3,3]]`)
	mod.forget()

	a.point(4, 4)
	h.advance()
	mod.wantCursors("a moderator sees every cursor", `[["writer",4,4]]`)
	viewer.noTick("a locked viewer does not")
	mod.point(5, 5)
	h.advance()
	viewer.wantCursors("a moderator's is always visible", `[["mod",5,5]]`)

	// A locked viewer who comes now is told only those.
	late := h.stJoin("viewer2", cursorCaps())
	late.hello()
	late.send(`{"t":"subscribe","pageId":"` + page1 + `"}`)
	for i := 0; i < 5; i++ {
		h.advance()
		h.settle()
	}
	if got, want := cursorsIn(stPartsOf(t, late.peer.Ticks())), []string{`full:[["mod",5,5],["presenter",3,3]]`}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a locked viewer who joins got %v, want %v", got, want)
	}

	viewer.forget()
	h.route(akka.LockSettings, map[string]any{"hideViewersCursor": false})
	h.settle()
	h.advance()
	viewer.wantCursors("the lock lifted", `full:[["writer",4,4],["mod",5,5],["presenter",3,3]]`)
}

// TestCursorsReportedForTheRecording: one message per page and tick, only for a recorded meeting.
func TestCursorsReportedForTheRecording(t *testing.T) {
	for _, recorded := range []bool{true, false} {
		h := cursorHarness(t)
		snap := baseSnapshot()
		snap.Recorded = recorded
		h.snaps.Set(mID, snap)
		a, b := h.stConnect("writer", cursorCaps()), h.stConnect("writer2", cursorCaps())
		a.point(1, 1)
		a.point(1.5, 1)
		b.point(2, 2)
		h.advance()
		h.settle()
		b.sess.Cursor(page1, 0, 0, false)
		h.advance()
		h.settle()
		got := []string{}
		for _, m := range h.pub.Named(akka.CursorsMoved) {
			got = append(got, strings.TrimSpace(string(m.Body)))
		}
		want := []string{}
		if recorded {
			want = append(want, `{"pageId":"`+page1+`","cursors":[{"userId":"writer","x":1.5,"y":1},{"userId":"writer2","x":2,"y":2}]}`)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("recorded %v: published %v, want %v", recorded, got, want)
		}
	}
}

// ---------------------------------------------------------------------------------------------
// Delivery before the COMMIT (Options.DeliverBeforeCommit).

func TestDeliverBeforeCommit(t *testing.T) {
	h := cursorHarness(t)
	a, viewer := h.stConnect("writer", cursorCaps()), h.stConnect("viewer", cursorCaps())
	a.commit("t1", "r1")
	h.settle()
	h.advance()
	if ids := stElementIDsOf(stOfType(viewer.parts(), "elements")); !reflect.DeepEqual(ids, []string{"r1"}) {
		t.Fatalf("the viewer got %v before the COMMIT, want r1", ids)
	}
	if acks := stOfType(a.parts(), "ack"); len(acks) != 1 || acks[0].seq() != 1 {
		t.Fatalf("the writer's ack before the COMMIT: %v", acks)
	}
	if n := len(h.st.Pending()); n != 1 {
		t.Fatalf("%d writes queued for Postgres, want 1", n)
	}
	// A reader who joins before the COMMIT gets the board of the memory.
	late := h.stJoin("mod", cursorCaps())
	late.hello()
	if ids := stElementIDsOf(late.subscribed(page1)); !reflect.DeepEqual(ids, []string{"r1"}) {
		t.Fatalf("a late reader got %v, want r1", ids)
	}
	// The COMMIT sends nothing again.
	a.forget()
	viewer.forget()
	h.flush()
	h.advance()
	viewer.noTick("the COMMIT")
}

// TestLoadAfterACrash: the process lost what it had sent and not saved. The seqs go on past the gap,
// committed before anyone is served, and a client that saw a lost seq gets a full page below its own
// seq (its "behind" rule), one that did not the usual catch-up.
func TestLoadAfterACrash(t *testing.T) {
	h := cursorHarness(t)
	h.st.Seed(mID, 7, storedRect("kept", page1, "writer", 7, "a1", false))
	a := h.stJoin("writer", cursorCaps())
	a.hello()
	if n := h.st.Calls("AdvanceSeq"); n != 1 {
		t.Fatalf("AdvanceSeq ran %d times before the first answer, want 1", n)
	}
	ask := func(user string, since string) stPart {
		c := h.stJoin(user, cursorCaps())
		c.hello()
		c.send(`{"t":"subscribe","pageId":"` + page1 + `"` + since + `}`)
		return c.pageAnswer()[0]
	}
	if p := ask("viewer", `,"sinceSeq":9`); p.m["full"] != true || p.seq() != 7 || !reflect.DeepEqual(stElementIDs(p), []string{"kept"}) {
		t.Fatalf("a client ahead of Postgres got %v, want a full page at 7", p.m)
	}
	if p := ask("mod", `,"sinceSeq":7`); p.m["full"] == true || len(stElementIDs(p)) != 0 || p.seq() != 1007 {
		t.Fatalf("a client that saw nothing lost got %v, want an empty catch-up at 1007", p.m)
	}
	if p := ask("writer2", ""); p.m["full"] != true || p.seq() != 1007 {
		t.Fatalf("a new client got %v, want a full page at 1007", p.m)
	}
	a.commit("t1", "r1")
	h.settle()
	h.advance()
	if w := h.st.Pending(); len(w) != 1 || w[0].Seq != 1008 {
		t.Fatalf("the first write after the load: %v, want seq 1008", w)
	}
}

// TestANewMeetingHasNoGap: nothing was ever sent, so the seqs start at 1.
func TestANewMeetingHasNoGap(t *testing.T) {
	h := cursorHarness(t)
	h.stConnect("writer", cursorCaps())
	if n := h.st.Calls("AdvanceSeq"); n != 0 {
		t.Fatalf("AdvanceSeq ran %d times for a new meeting", n)
	}
}

// TestTheEndSavesFirst: the end of a meeting asks for the flush and still marks it ended only after.
func TestTheEndSavesFirst(t *testing.T) {
	h := cursorHarness(t)
	a := h.stConnect("writer", cursorCaps())
	a.commit("t1", "r1")
	h.settle()
	h.route(akka.MeetingEnding, map[string]any{})
	meetingtest.Eventually(t, "the flush asked for", func() bool { return h.st.Calls("Hurry") > 0 })
	if e := h.st.Ended(); len(e) != 0 {
		t.Fatalf("marked ended before the COMMIT: %v", e)
	}
	h.st.PersistAll()
	meetingtest.Eventually(t, "the end", func() bool { return len(h.st.Ended()) == 1 })
}

func TestCursorAccessRules(t *testing.T) {
	a := model.NewAccess()
	meeting.ApplySnapshot(a, baseSnapshot())
	if a.HidesCursorsFor("viewer") {
		t.Fatal("hidden without the lock")
	}
	a.HideViewersCursor = true
	for user, want := range map[string]bool{"viewer": true, "writer": false, "mod": false, "presenter": false, "nobody": false} {
		if got := a.HidesCursorsFor(user); got != want {
			t.Errorf("HidesCursorsFor(%s) = %v, want %v", user, got, want)
		}
	}
	for user, want := range map[string]bool{"viewer": false, "writer": false, "mod": true, "presenter": true, "nobody": false} {
		if got := a.CursorShownToLocked(user); got != want {
			t.Errorf("CursorShownToLocked(%s) = %v, want %v", user, got, want)
		}
	}
}
