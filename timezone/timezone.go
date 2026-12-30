// SPDX-License-Identifier: LGPL-3.0-or-later

// Package timezone is where a time zone comes from.
//
// The rule this module enforces names three ambient reads, and the zone
// database is the third of them. Unlike the other two it had no replacement
// to point at: timeguard's entry for time.LoadLocation used to say only that
// an assembly is allowed to make the call, which is a permission slip and not
// an answer, because there was nothing to name. This package is that answer.
//
// The shape follows the root package's exactly, and for the same reasons.
// Zones is the seam product code loads a zone through, one method wide so a
// fake is a one-liner. System is the host database handed out under its own
// name, so a program that reads the host says so at the call site rather than
// doing it by accident. Everything else here is a pure function of its
// arguments and may be called from anywhere.
//
// # The three places a zone can come from
//
// A zone is a name, an offset, or a database, and only the last of those is
// hard to obtain:
//
//   - An offset is arithmetic. Offset reads "+03:00" and its spellings without
//     consulting anything, which is what makes it work on a machine that has no
//     zone database at all — a container, an embedded target, a test.
//   - The host database is what an operating system already ships. System asks
//     it. An assembly may; a subsystem is given the result.
//   - A carried database is bytes somebody keeps up to date. FromTZif turns
//     those bytes into a Location, and it is pure, because
//     time.LoadLocationFromTZData reads nothing that was not handed to it.
//
// The third case is why this package holds no zone data of its own and never
// will. tzdata is a file that goes stale — IANA publishes several revisions a
// year — so carrying a copy means owning a store and a way to refresh it, and
// this module's whole claim is that it needs neither. An assembly that keeps
// tzdata implements Zones over its own copy with FromTZif and hands that down;
// nothing here changes when the database does, and nothing that merely wanted a
// clock grows half a megabyte of frozen zone tables to get one.
//
// That is also the argument against importing time/tzdata here. It would be
// free of dependencies, being standard library, but it registers a fallback
// loader for the whole process — a decision about the program that belongs to
// the program, not to a library it happens to link.
package timezone

import (
	"fmt"
	"strings"
	"time"
)

// Zones is the seam product code loads a named time zone through.
//
// One method, deliberately: that is what a caller needs, and it is what makes
// a stand-in a single line in a test or an application that has decided zones
// come from somewhere else entirely.
//
// The names it accepts are its own business. The host database answers IANA
// names, "UTC", "Local" and "" — see System. A carried database answers
// whatever it carries, and is free to refuse "Local", which is a question
// about a host it may not have.
type Zones interface {
	Load(name string) (*time.Location, error)
}

// Func adapts an ordinary function to Zones, the way clock.Func does for a
// Clock.
type Func func(name string) (*time.Location, error)

// Load calls f.
func (f Func) Load(name string) (*time.Location, error) { return f(name) }

// systemZones is the host zone database as Zones.
type systemZones struct{}

// Load asks the host database, which is the same thing time.LoadLocation asks:
// $ZONEINFO, then the system zone directories, then the copy inside the Go
// installation.
func (systemZones) Load(name string) (*time.Location, error) { return time.LoadLocation(name) }

// System returns the host time zone database as Zones: whatever the operating
// system has installed, at whatever revision it was last updated to.
//
// It is the honest answer for an assembly — a command-line tool turning a --tz
// flag into a location, a server given an operator's zone name — and it is the
// wrong answer for a library, which should be handed a Zones rather than
// reaching for one. That distinction is the reason this is a named function
// instead of a bare time.LoadLocation: the read still happens, but it happens
// somewhere a reader can see it and a reviewer can ask about it.
//
// Two names are worth knowing because they do not look like the rest. "Local"
// resolves to the host's own zone, from $TZ or the system default, and "" and
// "UTC" both resolve to UTC. All three are the host database's conventions,
// not this package's, and a Zones that is not the host is under no obligation
// to honour them.
//
// What System does not do is promise the database exists. A container without
// tzdata answers every name with an error, which is why Offset is separate and
// pure: an offset needs no database, and a program that only ever displays one
// zone can be built to need nothing else.
func System() Zones { return systemZones{} }

// Local returns the host's own time zone.
//
// It exists to give the read a name. time.Local is a variable rather than a
// call, so no lint catches it and it is the one ambient read that can be made
// by accident, from a package that would never have written time.LoadLocation.
// Naming it here means the same rule covers it: a library takes a Zones, and a
// program that means the host's zone says Local and can be seen saying it.
func Local() *time.Location { return time.Local }

// UTC is the one zone that needs neither a database nor a host, offered here so
// that a caller working entirely through this package never has to reach into
// time for it.
var UTC = time.UTC

// FromTZif builds a Location from IANA time zone database bytes -- one zone's
// worth, the contents of a single file such as /usr/share/zoneinfo/Europe/Rome,
// in the TZif format RFC 8536 describes.
//
// It reads nothing but its arguments, so it is legal under the rule in every
// package, including the subsystems that may not go looking for a database.
// This is what lets an assembly that carries and refreshes its own tzdata build
// a Zones out of it and hand that down: the going-and-looking happens once, in
// the tier allowed to do it, and the parsing happens wherever it likes.
//
// name is what the resulting Location will call itself. It is not looked up
// anywhere -- the bytes decide the offsets and the abbreviations, and the name
// only decides what %Z-style formatting and Location.String report.
func FromTZif(name string, data []byte) (*time.Location, error) {
	return time.LoadLocationFromTZData(name, data)
}

// Offset reads a zone written as a fixed offset from UTC, in the spellings
// ISO 8601 and RFC 3339 use: "Z", "+03", "+0300", "+03:00" and their negatives,
// plus "UTC" and "GMT" for the zero offset. The comparison is case-insensitive;
// everything else is exact, because an offset that is guessed at is worse than
// an offset that is refused.
//
// It is pure and it is separate from Resolve on purpose. An offset is the one
// kind of zone that always resolves -- no database, no host, no error that
// depends on how the machine was built -- so a program that only needs to show
// one zone can be built to need nothing else, and a test can name a zone
// without depending on what the machine running it has installed.
//
// What an offset cannot express is a rule. "+02:00" is Rome in July and not in
// January, so an offset is the right answer for an instant already pinned to
// one and the wrong answer for a zone somebody lives in. Resolve is where the
// two meet.
func Offset(spec string) (*time.Location, bool) {
	switch strings.ToUpper(spec) {
	case "Z", "UTC", "GMT":
		return time.UTC, true
	}
	if len(spec) < 3 || (spec[0] != '+' && spec[0] != '-') {
		return nil, false
	}
	body := spec[1:]
	var hh, mm string
	switch {
	case len(body) == 2:
		hh, mm = body, "00"
	case len(body) == 4:
		hh, mm = body[:2], body[2:]
	case len(body) == 5 && body[2] == ':':
		hh, mm = body[:2], body[3:]
	default:
		return nil, false
	}
	h, ok := twoDigits(hh)
	if !ok {
		return nil, false
	}
	m, ok := twoDigits(mm)
	if !ok {
		return nil, false
	}
	// A real zone offset is bounded: the widest in current use is +14:00
	// (Kiritimati) and the widest ever is +15:00 or so. An unbounded one
	// would let "+99:00" name an instant four days from the date it was
	// written beside, which is not a zone but a typo.
	if h > 14 || m > 59 {
		return nil, false
	}
	secs := h*3600 + m*60
	if spec[0] == '-' {
		secs = -secs
	}
	if secs == 0 {
		return time.UTC, true
	}
	return time.FixedZone(spec, secs), true
}

func twoDigits(s string) (int, bool) {
	if len(s) != 2 || s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' {
		return 0, false
	}
	return int(s[0]-'0')*10 + int(s[1]-'0'), true
}

// Resolve turns one string into a Location, trying the readings that need
// nothing before the one that needs a database.
//
// This is the rule an operator-facing setting wants, and every consumer that
// takes a zone from a person was about to write it: --tz, a -timezone flag, a
// TZ field in a configuration file. Accepting "+03:00" beside "Europe/Rome"
// costs one branch and means the same setting works on a machine with no zone
// database, where the name alone would be a startup failure with nothing the
// operator can do about it.
//
// The order matters in one direction only. An offset spelling is never an IANA
// name, so trying it first can shadow nothing; trying the database first would
// make the answer depend on what the machine has installed.
//
// Resolve is pure with respect to this package: whatever ambient reading
// happens, happens inside z, which the caller chose.
func Resolve(z Zones, spec string) (*time.Location, error) {
	if loc, ok := Offset(spec); ok {
		return loc, nil
	}
	if z == nil {
		return nil, fmt.Errorf("timezone: %q is not an offset and no zone database was given", spec)
	}
	return z.Load(spec)
}
