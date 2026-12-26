package meeting

// The cursors of a meeting (the cursors capability, with the tick on). A reader writes the position it
// got into the hub, which keeps only the last one of each user; the tick takes what changed and
// sends it in the same message as the drawings, after the previews:
//
//	{"t":"cursors","pageId":P,"c":[["<userId>",x,y],...,["<userId>"]]}
//
// An entry without a position is a cursor that left. The text is built once per visibility class (who
// sees every cursor, and the locked viewers under hideViewersCursor) and shared, the user's own
// cursor included: the client skips it. A socket that starts to see a page, or that missed a tick
// (behind a page answer, slow), gets every cursor of its class with "full":true, which replaces what
// it had. A cursor leaves with its socket, its subscription or its user's write access.

import (
	"math"
	"slices"
	"strconv"
	"time"

	"bbb-whiteboard-server/internal/akka"
	"bbb-whiteboard-server/internal/model"
	"bbb-whiteboard-server/internal/tick"
)

type cursor struct {
	user string
	by   *peerState
	x, y float64
	// on is false once it left; it goes with the next tick.
	on bool
	// shown and shownLocked: each class was sent it.
	shown, shownLocked bool
}

// pageCursors are the cursors of a page, in the order they came (hub.mu).
type pageCursors struct {
	list    []*cursor
	changed []*cursor
	since   time.Time
}

func (p *pageCursors) of(user string) *cursor {
	for _, c := range p.list {
		if c.user == user {
			return c
		}
	}
	return nil
}

// cursorMove is one entry of a cursors frame.
type cursorMove struct {
	user string
	x, y float64
	gone bool
}

// cursorTick is what changed on a page since the last tick, per class.
type cursorTick struct {
	since       time.Time
	all, locked []cursorMove
}

// cursorNeed is a socket's need of every cursor of a page.
type cursorNeed uint8

const (
	// needSome: a new reader, which gets nothing when there is no cursor.
	needSome cursorNeed = iota + 1
	// needAlways: a reader that may still show cursors that are gone.
	needAlways
)

// maxCursorCoordinate bounds a position (scene units); farther ones are dropped.
const maxCursorCoordinate = 1e9

// changeCursor marks c changed. Under mu.
func (h *hub) changeCursor(pageID string, p *pageCursors, c *cursor) {
	h.wakeUp()
	for _, x := range p.changed {
		if x == c {
			return
		}
	}
	if len(p.changed) == 0 {
		p.since = h.now()
		h.cursorPages = append(h.cursorPages, pageID)
	}
	p.changed = append(p.changed, c)
}

// moveCursor is the last position of the user's pointer on the page.
func (h *hub) moveCursor(pageID string, x, y float64, ps *peerState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.cursors[pageID]
	if p == nil {
		p = &pageCursors{}
		h.cursors[pageID] = p
	}
	c := p.of(ps.id.UserID)
	if c == nil {
		c = &cursor{user: ps.id.UserID}
		p.list = append(p.list, c)
	} else if c.on && c.by == ps && c.x == x && c.y == y {
		return
	}
	c.by, c.x, c.y, c.on = ps, x, y, true
	h.changeCursor(pageID, p, c)
}

// dropCursors takes away the cursors this socket put on the page, or on every page for "".
func (h *hub) dropCursors(pageID string, ps *peerState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, p := range h.cursors {
		if pageID != "" && id != pageID {
			continue
		}
		if c := p.of(ps.id.UserID); c != nil && c.by == ps && c.on {
			c.on = false
			h.changeCursor(id, p, c)
		}
	}
}

// Cursor is the pointer of the peer's user on the page (cursors writers); on false when it left the
// board. Kept only when the published view shows the peer subscribed to the page with write access.
// Never blocks on the actor.
func (s *Session) Cursor(pageID string, x, y float64, on bool) {
	if s.a.tk == nil {
		return
	}
	if !on {
		s.a.hub.dropCursors(pageID, s.ps)
		return
	}
	if math.Abs(x) > maxCursorCoordinate || math.Abs(y) > maxCursorCoordinate || !s.CanPreview(pageID) {
		return
	}
	s.a.hub.moveCursor(pageID, math.Round(x*10)/10, math.Round(y*10)/10, s.ps)
}

// takeCursors moves the cursor changes of the page into its tick. The rights are read here, on the
// actor, so a position a reader wrote while they were taken away does not stay. Under hub.mu.
func (a *actor) takeCursors(pageID string) *cursorTick {
	p := a.hub.cursors[pageID]
	if p == nil {
		return nil
	}
	t := &cursorTick{since: p.since}
	for _, c := range p.changed {
		ok := c.on && !c.by.left && c.by.subscribed[pageID] && a.access.CanWrite(c.user)
		locked := ok && a.access.CursorShownToLocked(c.user)
		move := cursorMove{user: c.user, x: c.x, y: c.y}
		gone := cursorMove{user: c.user, gone: true}
		if ok {
			t.all = append(t.all, move)
		} else if c.shown {
			t.all = append(t.all, gone)
		}
		if locked {
			t.locked = append(t.locked, move)
		} else if c.shownLocked {
			t.locked = append(t.locked, gone)
		}
		c.on, c.shown, c.shownLocked = ok, ok, locked
	}
	p.changed = nil
	kept := p.list[:0]
	for _, c := range p.list {
		if c.on {
			kept = append(kept, c)
		}
	}
	clear(p.list[len(kept):])
	p.list = kept
	if len(p.list) == 0 {
		delete(a.hub.cursors, pageID)
	}
	if len(t.all) == 0 && len(t.locked) == 0 {
		return nil
	}
	return t
}

// cursorsFrame is the cursors text of a page.
func cursorsFrame(pageID string, list []cursorMove, full bool) []byte {
	b := append(make([]byte, 0, 48+len(pageID)+40*len(list)), `{"t":"cursors","pageId":`...)
	b = model.AppendJSON(b, pageID)
	if full {
		b = append(b, `,"full":true`...)
	}
	b = append(b, `,"c":[`...)
	for i, m := range list {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '[')
		b = model.AppendJSON(b, m.user)
		if !m.gone {
			b = append(b, ',')
			b = strconv.AppendFloat(b, m.x, 'f', -1, 64)
			b = append(b, ',')
			b = strconv.AppendFloat(b, m.y, 'f', -1, 64)
		}
		b = append(b, ']')
	}
	return append(b, ']', '}')
}

// cursorsFor is the page's cursor changes for the socket's class, built once per class.
func (a *actor) cursorsFor(w *tickWork, page *pageWork, ps *peerState) *tItem {
	class, list := 0, page.cursors.all
	if ps.cursorsLocked {
		class, list = 1, page.cursors.locked
	}
	if page.cursorItems[class] == nil && len(list) > 0 {
		start := time.Now()
		page.cursorItems[class] = &tItem{kind: tick.KindCursors, pageID: page.pageID, text: cursorsFrame(page.pageID, list, false),
			at: page.cursors.since, id: a.tk.id(), restricted: class == 1}
		w.built(start)
	}
	return page.cursorItems[class]
}

// needCursors marks that the socket needs every cursor of the page, in the next tick that can carry
// them (not behind a page answer).
func (a *actor) needCursors(ps *peerState, pageID string, need cursorNeed) {
	if a.tk == nil || !ps.caps.Cursors {
		return
	}
	st := a.sock(ps)
	if st.cursorNeeds == nil {
		st.cursorNeeds = map[string]cursorNeed{}
	}
	st.cursorNeeds[pageID] = max(st.cursorNeeds[pageID], need)
	a.tk.personalOf(ps)
}

// fullCursors adds every cursor of the pages the socket needs them of to its personal message.
// Under hub.mu.
func (a *actor) fullCursors(w *tickWork, ps *peerState, st *sockState, personal []*tItem) []*tItem {
	for _, pageID := range ps.subs {
		need, ok := st.cursorNeeds[pageID]
		if !ok || st.answering[pageID] > 0 {
			continue
		}
		if a.skips(ps) {
			a.tk.personalOf(ps) // tried again in the next tick
			continue
		}
		delete(st.cursorNeeds, pageID)
		if ps.hidden[pageID] {
			continue // shown again, it subscribes again
		}
		key := pageID
		if ps.cursorsLocked {
			key += "\x00locked"
		}
		it, built := w.cursorSets[key]
		if !built {
			var list []cursorMove
			if p := a.hub.cursors[pageID]; p != nil {
				for _, c := range p.list {
					if ps.cursorsLocked && !c.shownLocked {
						continue
					}
					list = append(list, cursorMove{user: c.user, x: c.x, y: c.y})
				}
			}
			it = &cursorSet{n: len(list), item: &tItem{kind: tick.KindCursors, pageID: pageID, text: cursorsFrame(pageID, list, true),
				at: a.now(), id: a.tk.id(), restricted: ps.cursorsLocked}}
			if w.cursorSets == nil {
				w.cursorSets = map[string]*cursorSet{}
			}
			w.cursorSets[key] = it
		}
		if it.n > 0 || need == needAlways {
			personal = append(personal, it.item)
		}
	}
	return personal
}

type cursorSet struct {
	item *tItem
	n    int
}

// refreshCursors follows a change of the access rules: the cursors whose user may not write any more
// go, those a locked viewer sees now and did not (or the reverse) are sent again, and a socket whose
// class changed gets the cursors of its new one.
func (a *actor) refreshCursors() {
	if a.tk == nil {
		return
	}
	h := a.hub
	h.mu.Lock()
	for pageID, p := range h.cursors {
		for _, c := range p.list {
			ok := a.access.CanWrite(c.user)
			if !ok || c.shownLocked != a.access.CursorShownToLocked(c.user) {
				h.changeCursor(pageID, p, c)
			}
		}
	}
	h.mu.Unlock()
	for _, ps := range a.peers {
		locked := a.access.HidesCursorsFor(ps.id.UserID)
		if locked == ps.cursorsLocked {
			continue
		}
		ps.cursorsLocked = locked
		for _, pageID := range ps.subs {
			a.needCursors(ps, pageID, needAlways)
		}
	}
}

// recordEvery is how often the cursors go to the recording: its player needs no more, and each move is
// stored.
const recordEvery = 100 * time.Millisecond

// recordedCursors are the last places on a page not reported yet, in the order they came.
type recordedCursors struct {
	pageID string
	list   []akka.CursorBody
}

// keepForRecording keeps the last place of each cursor of a tick for recordCursors.
func (a *actor) keepForRecording(pageID string, moves []cursorMove) {
	at := slices.IndexFunc(a.recCursors, func(r recordedCursors) bool { return r.pageID == pageID })
	if at < 0 {
		at = len(a.recCursors)
		a.recCursors = append(a.recCursors, recordedCursors{pageID: pageID})
	}
	r := &a.recCursors[at]
	for _, m := range moves {
		if m.gone {
			continue
		}
		c := akka.CursorBody{UserID: m.user, X: m.x, Y: m.y}
		if i := slices.IndexFunc(r.list, func(x akka.CursorBody) bool { return x.UserID == m.user }); i >= 0 {
			r.list[i] = c
		} else {
			r.list = append(r.list, c)
		}
	}
}

// recordCursors reports the kept places to akka-apps for the recording, at most every recordEvery: one
// message per page, whatever the number of cursors.
func (a *actor) recordCursors() {
	if len(a.recCursors) == 0 || a.now().Sub(a.recCursorsAt) < recordEvery {
		return
	}
	for _, r := range a.recCursors {
		if len(r.list) > 0 {
			a.reg.deps.Publisher.Publish(akka.CursorsMoved, a.id, akka.CursorsBody{PageID: r.pageID, Cursors: r.list})
		}
	}
	a.recCursors, a.recCursorsAt = nil, a.now()
}
