// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE.go-bsd file at the module root.
// This file is derived from the Go project and has been modified.

package semver

import (
	"math/rand"
	"slices"
	"sort"
	"strings"
	"testing"

	"olexsmir.xyz/x/is"
)

var tests = []struct{ in, out string }{
	{"bad", ""},
	{"v1-alpha.beta.gamma", ""},
	{"v1-pre", ""},
	{"v1+meta", ""},
	{"v1-pre+meta", ""},
	{"v1.2-pre", ""},
	{"v1.2+meta", ""},
	{"v1.2-pre+meta", ""},
	{"v1.0.0-alpha", "v1.0.0-alpha"},
	{"v1.0.0-alpha.1", "v1.0.0-alpha.1"},
	{"v1.0.0-alpha.beta", "v1.0.0-alpha.beta"},
	{"v1.0.0-beta", "v1.0.0-beta"},
	{"v1.0.0-beta.2", "v1.0.0-beta.2"},
	{"v1.0.0-beta.11", "v1.0.0-beta.11"},
	{"v1.0.0-rc.1", "v1.0.0-rc.1"},
	{"v1", "v1.0.0"},
	{"v1.0", "v1.0.0"},
	{"v1.0.0", "v1.0.0"},
	{"v1.2", "v1.2.0"},
	{"v1.2.0", "v1.2.0"},
	{"v1.2.3-456", "v1.2.3-456"},
	{"v1.2.3-456.789", "v1.2.3-456.789"},
	{"v1.2.3-456-789", "v1.2.3-456-789"},
	{"v1.2.3-456a", "v1.2.3-456a"},
	{"v1.2.3-pre", "v1.2.3-pre"},
	{"v1.2.3-pre+meta", "v1.2.3-pre"},
	{"v1.2.3-pre.1", "v1.2.3-pre.1"},
	{"v1.2.3-zzz", "v1.2.3-zzz"},
	{"v1.2.3", "v1.2.3"},
	{"v1.2.3+meta", "v1.2.3"},
	{"v1.2.3+meta-pre", "v1.2.3"},
	{"v1.2.3+meta-pre.sha.256a", "v1.2.3"},
}

func TestIsValid(t *testing.T) {
	for _, tt := range tests {
		ok := IsValid(tt.in)
		is.Equal(t, tt.out != "", ok)
	}
}

func TestCanonical(t *testing.T) {
	for _, tt := range tests {
		out := Canonical(tt.in)
		is.Equal(t, tt.out, out)
	}
}

func TestMajor(t *testing.T) {
	for _, tt := range tests {
		want := ""
		if i := strings.Index(tt.out, "."); i >= 0 {
			want = tt.out[:i]
		}
		out := Major(tt.in)
		is.Equal(t, want, out)
	}
}

func TestMajorMinor(t *testing.T) {
	for _, tt := range tests {
		out := MajorMinor(tt.in)
		var want string
		if tt.out != "" {
			want = tt.in
			if i := strings.Index(want, "+"); i >= 0 {
				want = want[:i]
			}
			if i := strings.Index(want, "-"); i >= 0 {
				want = want[:i]
			}
			switch strings.Count(want, ".") {
			case 0:
				want += ".0"
			case 1: // ok
			case 2:
				want = want[:strings.LastIndex(want, ".")]
			}
		}
		is.Equal(t, want, out)
	}
}

func TestPrerelease(t *testing.T) {
	for _, tt := range tests {
		out := Prerelease(tt.in)
		var want string
		if tt.out != "" {
			if i := strings.Index(tt.out, "-"); i >= 0 {
				want = tt.out[i:]
			}
		}
		is.Equal(t, want, out)
	}
}

func TestBuild(t *testing.T) {
	for _, tt := range tests {
		out := Build(tt.in)
		var want string
		if tt.out != "" {
			if i := strings.Index(tt.in, "+"); i >= 0 {
				want = tt.in[i:]
			}
		}
		is.Equal(t, want, out)
	}
}

func TestCompare(t *testing.T) {
	for i, ti := range tests {
		for j, tj := range tests {
			out := Compare(ti.in, tj.in)
			var want int
			if ti.out == tj.out {
				want = 0
			} else if i < j {
				want = -1
			} else {
				want = +1
			}
			is.Equal(t, want, out)
		}
	}
}

func TestSort(t *testing.T) {
	versions := make([]string, len(tests))
	for i, test := range tests {
		versions[i] = test.in
	}
	rand.Shuffle(len(versions), func(i, j int) { versions[i], versions[j] = versions[j], versions[i] })

	Sort(versions)
	is.Equal(t, true, sort.IsSorted(ByVersion(versions)))
	is.Equal(t, true, slices.Equal(versions, []string{
		"bad",
		"v1+meta",
		"v1-alpha.beta.gamma",
		"v1-pre",
		"v1-pre+meta",
		"v1.2+meta",
		"v1.2-pre",
		"v1.2-pre+meta",
		"v1.0.0-alpha",
		"v1.0.0-alpha.1",
		"v1.0.0-alpha.beta",
		"v1.0.0-beta",
		"v1.0.0-beta.2",
		"v1.0.0-beta.11",
		"v1.0.0-rc.1",
		"v1",
		"v1.0",
		"v1.0.0",
		"v1.2",
		"v1.2.0",
		"v1.2.3-456",
		"v1.2.3-456.789",
		"v1.2.3-456-789",
		"v1.2.3-456a",
		"v1.2.3-pre",
		"v1.2.3-pre+meta",
		"v1.2.3-pre.1",
		"v1.2.3-zzz",
		"v1.2.3",
		"v1.2.3+meta",
		"v1.2.3+meta-pre",
		"v1.2.3+meta-pre.sha.256a",
	}))
}

func BenchmarkCompare(b *testing.B) {
	x := "v1.0.0+metadata-dash"
	y := "v1.0.0+metadata-dash1"
	for b.Loop() {
		if Compare(x, y) != 0 {
			b.Fatalf("bad compare")
		}
	}
}
