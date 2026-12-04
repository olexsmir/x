// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE.go-bsd file at the module root.
// This file is derived from the Go project and has been modified.

package semver

import (
	"slices"
	"strings"
)

// IsValid reports whether s is a valid semantic version string.
func IsValid(s string) bool {
	_, ok := parse(s)
	return ok
}

// Canonical returns the canonical formatting of the semantic version s.
// It fills in any missing .MINOR or .PATCH and discards build metadata.
// Two semantic versions compare equal only if their canonical formatting
// is an identical string.
// The canonical invalid semantic version is the empty string.
func Canonical(s string) string {
	p, ok := parse(s)
	if !ok {
		return ""
	}
	if p.build != "" {
		return s[:len(s)-len(p.build)]
	}
	if p.short != "" {
		return s + p.short
	}
	return s
}

// Major returns the major version prefix of the semantic version s.
// For example, Major("v2.1.0") == "v2".
// If s is an invalid semantic version string, Major returns the empty string.
func Major(s string) string {
	pv, ok := parse(s)
	if !ok {
		return ""
	}
	return s[:1+len(pv.major)]
}

// MajorMinor returns the major.minor version prefix of the semantic version s.
// For example, MajorMinor("v2.1.0") == "v2.1".
// If s is an invalid semantic version string, MajorMinor returns the empty string.
func MajorMinor(s string) string {
	pv, ok := parse(s)
	if !ok {
		return ""
	}
	i := 1 + len(pv.major)
	if j := i + 1 + len(pv.minor); j <= len(s) && s[i] == '.' && s[i+1:j] == pv.minor {
		return s[:j]
	}
	return s[:i] + "." + pv.minor
}

// Prerelease returns the prerelease suffix of the semantic version s.
// For example, Prerelease("v2.1.0-pre+meta") == "-pre".
// If s is an invalid semantic version string, Prerelease returns the empty string.
func Prerelease(s string) string {
	pv, ok := parse(s)
	if !ok {
		return ""
	}
	return pv.prerelease
}

// Build returns the build suffix of the semantic version s.
// For example, Build("v2.1.0+meta") == "+meta".
// If s is an invalid semantic version string, Build returns the empty string.
func Build(s string) string {
	pv, ok := parse(s)
	if !ok {
		return ""
	}
	return pv.build
}

// Compare returns an integer comparing two versions according to
// semantic version precedence.
// The result will be 0 if a == b, -1 if a < b, or +1 if a > b.
//
// An invalid semantic version string is considered less than a valid one.
// All invalid semantic version strings compare equal to each other.
func Compare(a, b string) int {
	pa, ok1 := parse(a)
	pb, ok2 := parse(b)
	if !ok1 && !ok2 {
		return 0
	}
	if !ok1 {
		return -1
	}
	if !ok2 {
		return +1
	}
	if c := compareInt(pa.major, pb.major); c != 0 {
		return c
	}
	if c := compareInt(pa.minor, pb.minor); c != 0 {
		return c
	}
	if c := compareInt(pa.patch, pb.patch); c != 0 {
		return c
	}
	return comparePrerelease(pa.prerelease, pb.prerelease)
}

// ByVersion implements [sort.Interface] for sorting semantic version strings.
type ByVersion []string

func (v ByVersion) Len() int           { return len(v) }
func (v ByVersion) Swap(a, b int)      { v[a], v[b] = v[b], v[a] }
func (v ByVersion) Less(a, b int) bool { return compareVersion(v[a], v[b]) < 0 }

// Sort sorts a list of semantic version strings using [Compare] and falls back
// to use [strings.Compare] if both versions are considered equal.
func Sort(s []string) { slices.SortFunc(s, compareVersion) }

func compareVersion(a, b string) int {
	c := Compare(a, b)
	if c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

type parsed struct {
	major, minor, patch      string
	short, prerelease, build string
}

func parse(s string) (p parsed, ok bool) {
	if s == "" || s[0] != 'v' {
		return
	}
	p.major, s, ok = parseInt(s[1:])
	if !ok {
		return
	}
	if s == "" {
		p.minor = "0"
		p.patch = "0"
		p.short = ".0.0"
		return
	}
	if s[0] != '.' {
		ok = false
		return
	}
	p.minor, s, ok = parseInt(s[1:])
	if !ok {
		return
	}
	if s == "" {
		p.patch = "0"
		p.short = ".0"
		return
	}
	if s[0] != '.' {
		ok = false
		return
	}
	p.patch, s, ok = parseInt(s[1:])
	if !ok {
		return
	}
	if len(s) > 0 && s[0] == '-' {
		p.prerelease, s, ok = parsePrerelease(s)
		if !ok {
			return
		}
	}
	if len(s) > 0 && s[0] == '+' {
		p.build, s, ok = parseBuild(s)
		if !ok {
			return
		}
	}
	if s != "" {
		ok = false
		return
	}
	ok = true
	return
}

func parseInt(s string) (r, rest string, ok bool) {
	if s == "" {
		return
	}
	if s[0] < '0' || '9' < s[0] {
		return
	}
	i := 1
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	if s[0] == '0' && i != 1 {
		return
	}
	return s[:i], s[i:], true
}

func parseBuild(v string) (t, rest string, ok bool) {
	if v == "" || v[0] != '+' {
		return
	}
	i := 1
	start := 1
	for i < len(v) {
		if !isIdentChar(v[i]) && v[i] != '.' {
			return
		}
		if v[i] == '.' {
			if start == i {
				return
			}
			start = i + 1
		}
		i++
	}
	if start == i {
		return
	}
	return v[:i], v[i:], true
}

func parsePrerelease(s string) (t, rest string, ok bool) {
	// "A pre-release version MAY be denoted by appending a hyphen and
	// a series of dot separated identifiers immediately following the patch version.
	// Identifiers MUST comprise only ASCII alphanumerics and hyphen [0-9A-Za-z-].
	// Identifiers MUST NOT be empty. Numeric identifiers MUST NOT include leading zeroes."

	if s == "" || s[0] != '-' {
		return
	}
	i := 1
	start := 1
	for i < len(s) && s[i] != '+' {
		if !isIdentChar(s[i]) && s[i] != '.' {
			return
		}
		if s[i] == '.' {
			if start == i || isBadNum(s[start:i]) {
				return
			}
			start = i + 1
		}
		i++
	}
	if start == i || isBadNum(s[start:i]) {
		return
	}
	return s[:i], s[i:], true
}

func isIdentChar(b byte) bool {
	return 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z' || '0' <= b && b <= '9' || b == '-'
}

func isBadNum(s string) bool {
	i := 0
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	return i == len(s) && i > 1 && s[0] == '0'
}

func isNum(s string) bool {
	i := 0
	for i < len(s) && '0' <= s[i] && s[i] <= '9' {
		i++
	}
	return i == len(s)
}

func compareInt(x, y string) int {
	if x == y {
		return 0
	}
	if len(x) < len(y) {
		return -1
	}
	if len(x) > len(y) {
		return +1
	}
	if x < y {
		return -1
	} else {
		return +1
	}
}

func comparePrerelease(a, b string) int {
	// "When major, minor, and patch are equal, a pre-release version has
	// lower precedence than a normal version.
	// Example: 1.0.0-alpha < 1.0.0.
	// Precedence for two pre-release versions with the same major, minor,
	// and patch version MUST be determined by comparing each dot separated
	// identifier from left to right until a difference is found as follows:
	// identifiers consisting of only digits are compared numerically and
	// identifiers with letters or hyphens are compared lexically in ASCII
	// sort order. Numeric identifiers always have lower precedence than
	// non-numeric identifiers. A larger set of pre-release fields has a
	// higher precedence than a smaller set, if all of the preceding
	// identifiers are equal.
	// Example: 1.0.0-alpha < 1.0.0-alpha.1 < 1.0.0-alpha.beta <
	// 1.0.0-beta < 1.0.0-beta.2 < 1.0.0-beta.11 < 1.0.0-rc.1 < 1.0.0."

	if a == b {
		return 0
	}
	if a == "" {
		return +1
	}
	if b == "" {
		return -1
	}
	for a != "" && b != "" {
		a = a[1:] // skip - or .
		b = b[1:] // skip - or .
		var dx, dy string
		dx, a = nextIdent(a)
		dy, b = nextIdent(b)
		if dx != dy {
			ix := isNum(dx)
			iy := isNum(dy)
			if ix != iy {
				if ix {
					return -1
				} else {
					return +1
				}
			}
			if ix {
				if len(dx) < len(dy) {
					return -1
				}
				if len(dx) > len(dy) {
					return +1
				}
			}
			if dx < dy {
				return -1
			} else {
				return +1
			}
		}
	}
	if a == "" {
		return -1
	} else {
		return +1
	}
}

func nextIdent(x string) (dx, rest string) {
	i := 0
	for i < len(x) && x[i] != '.' {
		i++
	}
	return x[:i], x[i:]
}
