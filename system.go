// SPDX-License-Identifier: LGPL-3.0-or-later

package clock

import "time"

// systemClock is the host wall clock, undisciplined, as a Clock.
type systemClock struct{}

// Now reports the host wall clock.
func (systemClock) Now() time.Time { return time.Now() }

// System returns the host wall clock as a Clock: whatever the operating system
// believes the time to be, uncorrected and unmeasured.
//
// It is the honest answer for a program that has no discipline running — a
// command-line tool that prints a calendar, a test that needs a plausible
// timestamp. It is the wrong answer for anything that persists a time or
// compares one across machines; that wants a disciplined Clock injected from
// outside.
//
// System deliberately returns Clock and not Authority. There is no quality to
// report here: the host clock cannot say how far it has drifted, which is the
// entire reason the timekeeper exists. A caller that has to display something
// anyway builds the unsynced Quality itself, in the open, and it is one
// composite literal: Quality{Stratum: UnsyncedStratum}.
func System() Clock { return systemClock{} }
