// SPDX-License-Identifier: LGPL-3.0-or-later

// Package clock is the wall-clock boundary: the one-method interface product
// code reads time of day from, the trust state that comes with a reading, and
// the host clock for programs that have nothing better.
//
// Time of day means anything persisted or compared across a restart —
// timestamps, validity windows, last-seen records. It is read through Clock so
// that a clock step or a corrected offset is honoured everywhere the clock was
// injected, at once. Elapsed time is a different thing and is not here: it
// belongs to clock/mono, on the monotonic tick, where a wall-clock step cannot
// reach it. Which zone a reading is displayed in is a third thing again, and is
// clock/timezone. clock/timeguard is the rule that keeps all three apart and
// keeps every one of them away from the ambient time.Now.
//
// A disciplined implementation — one that corrects its reading against real
// time sources — belongs to a separate time synchronization module. Applications
// inject it as a Clock, or as an Authority when they need synchronization
// quality, and otherwise use System(). This package uses only the standard
// library and opens no sockets or configuration files.
package clock

import "time"

// UnsyncedStratum is NTP's marker for a clock that is not synchronized to an
// authoritative source. It is the value Quality.Stratum carries whenever
// Quality.Synced is false.
const UnsyncedStratum uint8 = 16

// Quality is what a reading is worth: whether the clock is disciplined right
// now, by how many sources, and how far from true time it may be. It lives
// beside Clock so that a page labelling its own timestamps, or a server
// declaring its stratum, depends on the narrow boundary and not on whatever
// implementation happens to be behind it.
//
// Every field except Stratum is zero when Synced is false, and Stratum is
// UnsyncedStratum then. A consumer therefore has to read one field to know
// whether the rest mean anything.
type Quality struct {
	// Synced reports whether a real (non-bootstrap) source is live and the
	// last accepted authoritative sample is still fresh.
	Synced bool
	// Sources is the number of live authoritative sources contributing.
	Sources int
	// Stratum is the stratum an NTP server should advertise: the best
	// upstream sample's stratum + 1, capped to 1..15; UnsyncedStratum when
	// !Synced.
	Stratum uint8
	// RootDelay is the best sample's round-trip delay (zero when !Synced).
	RootDelay time.Duration
	// Uncertainty is the error bound on the reading: how far from true time
	// the best sample may be (zero when !Synced). It is the figure a display
	// quotes beside a timestamp, and the one an NTP server sends as its root
	// dispersion.
	Uncertainty time.Duration
	// Reference is when the reference was last refreshed, in UTC (zero when
	// !Synced).
	Reference time.Time
}

// Clock is the wall-clock reading product code depends on for time of day. A
// clock step or a corrected offset is reflected through this interface
// everywhere it is injected.
type Clock interface {
	Now() time.Time
}

// Authority is a Clock that can also say what its reading is worth. Take it
// wherever the honesty of the time matters as much as the time — a page that
// labels its own timestamp, a server that has to declare a stratum it can
// defend — and take a plain Clock everywhere else.
//
// The distinction is deliberate: most code has no business asking, and a
// consumer that only reads Now stays satisfiable by a two-line fake.
type Authority interface {
	Clock
	Quality() Quality
}

// Func adapts a plain function to a Clock.
type Func func() time.Time

// Now implements Clock.
func (f Func) Now() time.Time { return f() }
