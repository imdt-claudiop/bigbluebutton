package meeting

import "time"

// Sending when quiet (tick.sendWhenQuiet). The clock of the registry makes a change wait half a tick on
// average, also when it is the only one. With this on, a change goes at once while the meeting sends
// no more than one message per tick on average; above that the changes wait and share a message. So
// one person drawing is relayed as it comes, and many people still cost one message per tick.

// quietGather is how long the first change waits for what its writer sent with it: a stroke and the
// cursor that draws it are two messages, and must leave in one.
const quietGather = 2 * time.Millisecond

func (a *actor) initQuiet() {
	if t := a.reg.opts.Protocol.Tick; a.tk == nil || (!t.SendWhenQuiet && t.MinMs > 0) {
		return
	}
	a.quietSig = make(chan struct{}, 1)
	a.hub.wake = func() {
		select {
		case a.quietSig <- struct{}{}:
		default:
		}
	}
}

func (a *actor) quietC() <-chan time.Time {
	if a.quietTimer == nil {
		return nil
	}
	return a.quietTimer.C()
}

// sendIfQuiet sends what the actor itself left for the tick (drawings, acks).
func (a *actor) sendIfQuiet() {
	if a.quietSig != nil && !a.tk.empty() {
		a.sendPaced()
	}
}

// sendPaced arms the timer of the next message: right away, or when the meeting may send again.
func (a *actor) sendPaced() {
	if a.quietTimer != nil {
		return
	}
	// One message may go early: a writer sends once per tick too, and without it a change that waited
	// once would leave every later one of its writer waiting as long.
	a.quietTimer = a.reg.deps.Clock.NewTimer(max(quietGather, a.nextFree.Add(-a.tickPeriod()).Sub(a.now())))
}

func (a *actor) tickPeriod() time.Duration { return time.Duration(a.reg.TickMs()) * time.Millisecond }

// sendNow is the meeting's tick, off the clock.
func (a *actor) sendNow() {
	a.beforeTick()
	now := a.reg.tickNo.Load()
	if a.onTick(dueTickNo(a.lastTickNo, now, a.reg.opts.Protocol.Tiers.ViewerPreviewEvery)) {
		if now := a.now(); a.nextFree.Before(now) {
			a.nextFree = now
		}
		a.nextFree = a.nextFree.Add(a.tickPeriod())
	}
	a.lastTickNo = now
}

// quietTick is the clock's tick: it ends the streams without input and sends what no change woke.
func (a *actor) quietTick() {
	if a.quietTimer == nil && !a.now().Before(a.nextFree) {
		a.sendNow()
	}
}
