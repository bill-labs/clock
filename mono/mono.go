// SPDX-License-Identifier: LGPL-3.0-or-later

// Package mono is the monotonic time source: elapsed durations, latency timers,
// back-off windows, and network deadlines. It is the deliberate counterpart to
// the parent clock package, which owns time of day.
//
// Why this exists. Go's time.Now() returns a value carrying both a wall reading
// and a monotonic reading, and a single call serves both purposes depending on
// how the result is used (serialized → wall; subtracted → monotonic). Product
// code must not read wall time from time.Now() — it reads the disciplined clock
// so a clock step or a corrected offset is honoured everywhere. But durations
// must NOT move when the wall clock steps, so they stay on the kernel's
// monotonic tick. This package and clock itself are the only two here allowed
// to read the host clock and the host timer directly — clock for System, mono
// for everything below; timeguard forbids it everywhere else. The kind of time
// in use is then legible from the call site: mono.Deadline(idle) is a duration,
// clock.Now() is a wall reading.
//
// Network deadlines belong here, not on the wall clock: SetReadDeadline takes an
// absolute time.Time, but Go's runtime immediately converts it to nanotime()+d
// and stores it monotonically, so a deadline is really a disguised duration that
// a wall-clock step must never disturb.
package mono

import "time"

// Mark returns the current instant for measuring elapsed time: stamp a struct
// field with it, then later read the age with Since. The returned Time carries a
// monotonic reading, so an age computed from it is immune to wall-clock steps.
//
// Never format or serialize the result as a time of day, and never compare it to
// a wall instant: it is a duration anchor, not a calendar reading. For time of
// day read the disciplined clock.
//
// It is called Mark rather than Now on purpose. Now is the name this module
// exists to forbid, and a mono.Now() sitting one import away from the rule
// would be the one call site the rule could never make legible: the reader
// would have to know which Now it was looking at. Mark says what the value is
// for — a mark to measure from — and cannot be mistaken for a reading of the
// time.
func Mark() time.Time { return time.Now() }

// Deadline returns an absolute instant d in the future, suitable for the
// net.Conn Set{Read,Write,}Deadline family. The returned Time keeps its
// monotonic reading, so the deadline is immune to wall-clock steps.
func Deadline(d time.Duration) time.Time { return time.Now().Add(d) }

// Since reports the monotonic duration elapsed since t, where t was produced by
// this package (Timer.start, or a Time that still carries its monotonic
// reading). Equivalent to time.Since but routed through the sanctioned source.
func Since(t time.Time) time.Duration { return time.Since(t) }

// Until reports the monotonic duration until t (negative once t has passed).
func Until(t time.Time) time.Duration { return time.Until(t) }

// Passed reports whether the deadline t (e.g. from Deadline) has elapsed.
func Passed(t time.Time) bool { return !time.Now().Before(t) }

// After returns a channel that receives once d has elapsed. It is the monotonic
// counterpart to a wall deadline: use it in a select where the alternative is a
// context or a piece of work finishing first.
//
// The timer keeps running until it fires, so a select that leaves through
// another branch leaks it until then. Prefer NewTimer with a deferred Stop when
// d is long or the loop is hot.
func After(d time.Duration) <-chan time.Time { return time.After(d) }

// AfterFunc runs f in its own goroutine once d has elapsed, and returns the
// Timer whose Stop cancels the run.
func AfterFunc(d time.Duration, f func()) *time.Timer { return time.AfterFunc(d, f) }

// NewTimer returns a Timer that fires once, d from now. Stop it when the work
// it bounds finishes first; that is the difference between this and After.
func NewTimer(d time.Duration) *time.Timer { return time.NewTimer(d) }

// NewTicker returns a Ticker firing every d until it is stopped. Its period is
// monotonic, so a wall-clock correction never skips or doubles a tick — which
// is exactly why a poll interval belongs here and not on the wall clock.
func NewTicker(d time.Duration) *time.Ticker { return time.NewTicker(d) }

// Sleep blocks the calling goroutine for d.
//
// Prefer a select over ctx.Done() and After in anything that must stay
// cancellable; an uncancellable sleep in a request path is a hang waiting for a
// reason. This exists for the cases that genuinely have no context, such as a
// back-off between retries in a command-line tool.
func Sleep(d time.Duration) { time.Sleep(d) }

// There is deliberately no wrapper for time.Tick: it has no Stop, so every call
// leaks its timer for the life of the process. Use NewTicker and stop it.

// Timer measures an elapsed interval on the monotonic tick. The zero Timer is
// not ready; use Start.
type Timer struct{ start time.Time }

// Start begins a Timer at the current monotonic instant.
func Start() Timer { return Timer{start: time.Now()} }

// Elapsed reports how long since the Timer started.
func (t Timer) Elapsed() time.Duration { return time.Since(t.start) }
