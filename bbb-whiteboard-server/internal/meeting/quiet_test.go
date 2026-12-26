package meeting_test

// tick.sendWhenQuiet: a change goes without waiting for the clock while the meeting sends little,
// what comes above one message per tick waits and leaves as one message.

import (
	"reflect"
	"testing"
	"time"

	"bbb-whiteboard-server/internal/meeting"
	"bbb-whiteboard-server/internal/meeting/meetingtest"
)

func TestSendWhenQuietSendsAtOnceAndGroupsWhatIsTooMuch(t *testing.T) {
	h := cursorHarness(t, func(o *meeting.Options) {
		o.Protocol.Tick.SendWhenQuiet = true
		o.Protocol.Tiers.ViewerPreviewEvery = 1
	})
	a := h.stConnect("writer", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	got := func() []string {
		out := []string{}
		for {
			tk, ok := viewer.peer.TryNextTick(meetingtest.Quiet)
			if !ok {
				return out
			}
			out = append(out, cursorsIn(stPartsOf(t, []stTick{tk}))...)
		}
	}
	for i := 0; i < 3; i++ {
		h.advance()
	}
	got()
	// One message per tick on average, one of them early.
	for i, want := range []string{`[["writer",1,1]]`, `[["writer",2,1]]`} {
		a.point(float64(i+1), 1)
		h.settle()
		h.clk.Advance(2 * time.Millisecond)
		if c := got(); !reflect.DeepEqual(c, []string{want}) {
			t.Fatalf("move %d, without the clock: %v, want %v", i+1, c, want)
		}
	}
	a.point(3, 3)
	a.point(4, 4)
	h.settle()
	h.clk.Advance(2 * time.Millisecond)
	if c := got(); len(c) != 0 {
		t.Fatalf("right behind them: %v, want nothing yet", c)
	}
	h.advance()
	if c, want := got(), []string{`[["writer",4,4]]`}; !reflect.DeepEqual(c, want) {
		t.Fatalf("after the tick: %v, want %v", c, want)
	}
}

// TestSendWhenQuietSendsTheStrokeWithItsCursor: two messages of one writer leave in one.
func TestSendWhenQuietSendsTheStrokeWithItsCursor(t *testing.T) {
	h := cursorHarness(t, func(o *meeting.Options) {
		o.Protocol.Tick.SendWhenQuiet = true
		o.Protocol.Tiers.ViewerPreviewEvery = 1
	})
	a := h.stConnect("writer", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	for i := 0; i < 3; i++ {
		h.advance()
	}
	viewer.peer.Ticks()
	a.point(1, 1)
	a.keyframe("f1", stBase)
	h.settle()
	h.clk.Advance(2 * time.Millisecond)
	parts := viewer.parts()
	if c, want := cursorsIn(parts), []string{`[["writer",1,1]]`}; !reflect.DeepEqual(c, want) || len(stPreviewItems(parts)) != 1 {
		t.Fatalf("the message has cursors %v and %d strokes, want %v and 1", c, len(stPreviewItems(parts)), want)
	}
}

// TestMinMsZeroNeverWaitsForTheTick: with tick.minMs 0 a change right behind another goes at once too.
func TestMinMsZeroNeverWaitsForTheTick(t *testing.T) {
	h := cursorHarness(t, func(o *meeting.Options) { o.Protocol.Tick.MinMs = 0 })
	a := h.stConnect("writer", cursorCaps())
	viewer := h.stConnect("viewer", cursorCaps())
	for i := 0; i < 3; i++ {
		h.advance()
	}
	viewer.peer.Ticks()
	for i, want := range []string{`[["writer",1,1]]`, `[["writer",2,1]]`} {
		a.point(float64(i+1), 1)
		h.settle()
		h.clk.Advance(2 * time.Millisecond)
		if c := cursorsIn(viewer.parts()); !reflect.DeepEqual(c, []string{want}) {
			t.Fatalf("move %d: %v, want %v", i+1, c, want)
		}
	}
}
