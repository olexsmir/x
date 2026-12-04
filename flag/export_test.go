// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE.go-bsd file at the module root.
// This file is derived from the Go project and has been modified.

package flag

import (
	"io"
	"os"
)

var DefaultUsage = Usage

func ResetForTesting(usage func()) {
	CommandLine = NewFlagSet(os.Args[0], ContinueOnError)
	CommandLine.SetOutput(io.Discard)
	CommandLine.Usage = commandLineUsage
	Usage = usage
}

func (f *FlagSet) SetExitForTesting(exit func(int)) {
	f.exitFunc = exit
}
