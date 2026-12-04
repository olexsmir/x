// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE.go-bsd file at the module root.
// This file is derived from the Go project and has been modified.

package flag_test

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	. "olexsmir.xyz/x/flag"

	"olexsmir.xyz/x/is"
)

func TestEverything(t *testing.T) {
	ResetForTesting(nil)
	Bool("test_bool", false, "bool value")
	Int("test_int", 0, "int value")
	Int64("test_int64", 0, "int64 value")
	Uint("test_uint", 0, "uint value")
	Uint64("test_uint64", 0, "uint64 value")
	String("test_string", "0", "string value")
	Float64("test_float64", 0, "float64 value")
	Duration("test_duration", 0, "time.Duration value")
	Func("test_func", "func value", func(string) error { return nil })
	BoolFunc("test_boolfunc", "func", func(string) error { return nil })

	m := make(map[string]*Flag)
	desired := "0"
	visitor := func(f *Flag) {
		if len(f.Name) > 5 && f.Name[0:5] == "test_" {
			m[f.Name] = f
			ok := false
			switch {
			case f.Value.String() == desired:
				ok = true
			case f.Name == "test_bool" && f.Value.String() == boolString(desired):
				ok = true
			case f.Name == "test_duration" && f.Value.String() == desired+"s":
				ok = true
			case f.Name == "test_func" && f.Value.String() == "":
				ok = true
			case f.Name == "test_boolfunc" && f.Value.String() == "":
				ok = true
			}
			is.Equal(t, true, ok)
		}
	}
	VisitAll(visitor)
	is.Equal(t, 10, len(m))
	m = make(map[string]*Flag)

	Visit(visitor)
	is.Equal(t, 0, len(m))

	// Now set all flags
	Set("test_bool", "true")
	Set("test_int", "1")
	Set("test_int64", "1")
	Set("test_uint", "1")
	Set("test_uint64", "1")
	Set("test_string", "1")
	Set("test_float64", "1")
	Set("test_duration", "1s")
	Set("test_func", "1")
	Set("test_boolfunc", "")
	desired = "1"
	Visit(visitor)
	is.Equal(t, 10, len(m))

	// Now test they're visited in sort order.
	var flagNames []string
	Visit(func(f *Flag) { flagNames = append(flagNames, f.Name) })
	is.Equal(t, true, slices.IsSorted(flagNames))
}

func TestGet(t *testing.T) {
	ResetForTesting(nil)
	Bool("test_bool", true, "bool value")
	Int("test_int", 1, "int value")
	Int64("test_int64", 2, "int64 value")
	Uint("test_uint", 3, "uint value")
	Uint64("test_uint64", 4, "uint64 value")
	String("test_string", "5", "string value")
	Float64("test_float64", 6, "float64 value")
	Duration("test_duration", 7, "time.Duration value")

	visitor := func(f *Flag) {
		if len(f.Name) > 5 && f.Name[0:5] == "test_" {
			g, ok := f.Value.(Getter)
			is.Equal(t, true, ok)
			if !ok {
				return
			}
			var want any
			switch f.Name {
			case "test_bool":
				want = true
			case "test_int":
				want = int(1)
			case "test_int64":
				want = int64(2)
			case "test_uint":
				want = uint(3)
			case "test_uint64":
				want = uint64(4)
			case "test_string":
				want = "5"
			case "test_float64":
				want = float64(6)
			case "test_duration":
				want = time.Duration(7)
			}
			is.Equal(t, want, g.Get())
		}
	}
	VisitAll(visitor)
}

func TestUsage(t *testing.T) {
	called := false
	ResetForTesting(func() { called = true })
	is.NotEqual(t, nil, CommandLine.Parse([]string{"-x"}))
	is.Equal(t, true, called)
}

func testParse(f *FlagSet, t *testing.T) {
	is.Equal(t, false, f.Parsed())
	boolFlag := f.Bool("bool", false, "bool value")
	bool2Flag := f.Bool("bool2", false, "bool2 value")
	intFlag := f.Int("int", 0, "int value")
	int64Flag := f.Int64("int64", 0, "int64 value")
	uintFlag := f.Uint("uint", 0, "uint value")
	uint64Flag := f.Uint64("uint64", 0, "uint64 value")
	stringFlag := f.String("string", "0", "string value")
	float64Flag := f.Float64("float64", 0, "float64 value")
	durationFlag := f.Duration("duration", 5*time.Second, "time.Duration value")
	extra := "one-extra-argument"
	args := []string{
		"--bool",
		"--bool2=true",
		"--int", "22",
		"--int64", "0x23",
		"--uint", "24",
		"--uint64", "25",
		"--string", "hello",
		"--float64", "2718e28",
		"--duration", "2m",
		extra,
	}
	is.Err(t, f.Parse(args), nil)
	is.Equal(t, true, f.Parsed())
	is.Equal(t, true, *boolFlag)
	is.Equal(t, true, *bool2Flag)
	is.Equal(t, 22, *intFlag)
	is.Equal(t, 0x23, *int64Flag)
	is.Equal(t, uint(24), *uintFlag)
	is.Equal(t, uint64(25), *uint64Flag)
	is.Equal(t, "hello", *stringFlag)
	is.Equal(t, 2718e28, *float64Flag)
	is.Equal(t, 2*time.Minute, *durationFlag)
	is.Equal(t, []string{extra}, f.Args())
}

func TestParse(t *testing.T) {
	ResetForTesting(func() { t.Error("bad parse") })
	testParse(CommandLine, t)
}

func TestFlagSetParse(t *testing.T) {
	testParse(NewFlagSet("test", ContinueOnError), t)
}

// Declare a user-defined flag type.
type flagVar []string

func (f *flagVar) String() string {
	return fmt.Sprint([]string(*f))
}

func (f *flagVar) Set(value string) error {
	*f = append(*f, value)
	return nil
}

func TestUserDefined(t *testing.T) {
	var flags FlagSet
	flags.Init("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	var v flagVar
	flags.VarShort(&v, "value", "v", "usage")
	is.Err(t, flags.Parse([]string{"-v", "1", "-v", "2", "-v=3"}), nil)
	is.Equal(t, 3, len(v))
	is.Equal(t, "[1 2 3]", v.String())
}

func TestUserDefinedFunc(t *testing.T) {
	flags := NewFlagSet("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	var ss []string
	flags.FuncShort("value", "v", "usage", func(s string) error {
		ss = append(ss, s)
		return nil
	})
	is.Err(t, flags.Parse([]string{"-v", "1", "-v", "2", "-v=3"}), nil)
	is.Equal(t, 3, len(ss))
	is.Equal(t, "[1 2 3]", fmt.Sprint(ss))
	// test usage
	var buf strings.Builder
	flags.SetOutput(&buf)
	flags.Parse([]string{"--unknown"})
	is.Equal(t, true, strings.Contains(buf.String(), "usage"))
	// test Func error
	flags = NewFlagSet("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.FuncShort("value", "v", "usage", func(s string) error {
		return fmt.Errorf("test error")
	})
	// flag not set, so no error
	is.Err(t, flags.Parse(nil), nil)
	// flag set, expect error
	is.Err(t, flags.Parse([]string{"-v", "1"}), "test error")
}

func TestUserDefinedForCommandLine(t *testing.T) {
	const help = "HELP"
	var result string
	ResetForTesting(func() { result = help })
	Usage()
	is.Equal(t, help, result)
}

// Declare a user-defined boolean flag type.
type boolFlagVar struct{ count int }

func (b *boolFlagVar) String() string {
	return fmt.Sprintf("%d", b.count)
}

func (b *boolFlagVar) Set(value string) error {
	if value == "true" {
		b.count++
	}
	return nil
}

func (b *boolFlagVar) IsBoolFlag() bool {
	return b.count < 4
}

func TestUserDefinedBool(t *testing.T) {
	var flags FlagSet
	flags.Init("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	var b boolFlagVar
	var err error
	flags.VarShort(&b, "bool", "b", "usage")
	err = flags.Parse([]string{"-b", "-b", "-b", "-b=true", "-b=false", "-b", "barg", "-b"})
	if b.count < 4 {
		is.Err(t, err, nil)
	}
	is.Equal(t, 4, b.count)
	is.NotEqual(t, nil, err)
}

func TestUserDefinedBoolUsage(t *testing.T) {
	var flags FlagSet
	flags.Init("test", ContinueOnError)
	var buf bytes.Buffer
	flags.SetOutput(&buf)
	var b boolFlagVar
	flags.Var(&b, "b", "X")
	b.count = 0
	// b.IsBoolFlag() will return true and usage will look boolean.
	flags.PrintDefaults()
	got := buf.String()
	want := "      --b  X\n"
	is.Equal(t, want, got)
	b.count = 4
	// b.IsBoolFlag() will return false and usage will look non-boolean.
	flags.PrintDefaults()
	got = buf.String()
	want = "      --b  X\n      --b value  X\n"
	is.Equal(t, want, got)
}

func TestSetOutput(t *testing.T) {
	var flags FlagSet
	var buf strings.Builder
	flags.SetOutput(&buf)
	flags.Init("test", ContinueOnError)
	flags.Parse([]string{"-unknown"})
	if out := buf.String(); !strings.Contains(out, "-unknown") {
		t.Logf("expected output mentioning unknown; got %q", out)
	}
}

// This tests that one can reset the flags. This still works but not well, and is
// superseded by FlagSet.
func TestChangingArgs(t *testing.T) {
	ResetForTesting(func() { t.Fatal("bad parse") })
	CommandLine.SetInterspersed(false)
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"cmd", "--before", "subcmd", "--after", "args"}
	before := Bool("before", false, "")
	is.Err(t, CommandLine.Parse(os.Args[1:]), nil)
	cmd := Arg(0)
	os.Args = Args()
	after := Bool("after", false, "")
	Parse()
	args := Args()

	is.Equal(t, true, *before)
	is.Equal(t, "subcmd", cmd)
	is.Equal(t, true, *after)
	is.Equal(t, []string{"args"}, args)
}

// Test that help is not special-cased: an undefined --help is an error.
func TestHelp(t *testing.T) {
	fs := NewFlagSet("help test", ContinueOnError)
	fs.SetOutput(io.Discard)
	var flag bool
	fs.BoolVar(&flag, "flag", false, "regular flag")
	// Regular flag invocation should work.
	is.Err(t, fs.Parse([]string{"--flag=true"}), nil)
	is.Equal(t, true, flag)
	// Help flag is not special-cased.
	is.NotEqual(t, nil, fs.Parse([]string{"--help"}))
	// If we define a help flag, it is just an ordinary flag.
	var help bool
	fs.BoolVar(&help, "help", false, "help flag")
	is.Err(t, fs.Parse([]string{"--help"}), nil)
	is.Equal(t, true, help)
}

// zeroPanicker is a flag.Value whose String method panics if its dontPanic
// field is false.
type zeroPanicker struct {
	dontPanic bool
	v         string
}

func (f *zeroPanicker) Set(s string) error {
	f.v = s
	return nil
}

func (f *zeroPanicker) String() string {
	if !f.dontPanic {
		panic("panic!")
	}
	return f.v
}

const defaultOutput = `      --A              for bootstrapping, allow 'any' type
      --Alongflagname  disable bounds checking
      --C              a boolean defaulting to true (default true)
      --D path         set relative path for local imports
      --E string       issue 23543 (default "0")
      --F number       a non-zero number (default 2.7)
      --G float        a float that defaults to zero
      --M string       a multiline
                       help
                       string
      --N int          a non-zero int (default 27)
      --O              a flag
                       multiline help string (default true)
      --V list         a list of strings (default [a b])
      --Z int          an int that defaults to zero
      --ZP0 value      a flag whose String method panics when it is zero
      --ZP1 value      a flag whose String method panics when it is zero
      --maxT timeout   set timeout for dial

panic calling String method on zero flag_test.zeroPanicker for flag ZP0: panic!
panic calling String method on zero flag_test.zeroPanicker for flag ZP1: panic!
`

func TestPrintDefaults(t *testing.T) {
	fs := NewFlagSet("print defaults test", ContinueOnError)
	var buf strings.Builder
	fs.SetOutput(&buf)
	fs.Bool("A", false, "for bootstrapping, allow 'any' type")
	fs.Bool("Alongflagname", false, "disable bounds checking")
	fs.Bool("C", true, "a boolean defaulting to true")
	fs.String("D", "", "set relative `path` for local imports")
	fs.String("E", "0", "issue 23543")
	fs.Float64("F", 2.7, "a non-zero `number`")
	fs.Float64("G", 0, "a float that defaults to zero")
	fs.String("M", "", "a multiline\nhelp\nstring")
	fs.Int("N", 27, "a non-zero int")
	fs.Bool("O", true, "a flag\nmultiline help string")
	fs.Var(&flagVar{"a", "b"}, "V", "a `list` of strings")
	fs.Int("Z", 0, "an int that defaults to zero")
	fs.Var(&zeroPanicker{true, ""}, "ZP0", "a flag whose String method panics when it is zero")
	fs.Var(&zeroPanicker{true, "something"}, "ZP1", "a flag whose String method panics when it is zero")
	fs.Duration("maxT", 0, "set `timeout` for dial")
	fs.PrintDefaults()
	is.Equal(t, defaultOutput, buf.String())
}

// Issue 19230: validate range of Int and Uint flag values.
func TestIntFlagOverflow(t *testing.T) {
	if strconv.IntSize != 32 {
		return
	}
	ResetForTesting(nil)
	Int("i", 0, "")
	Uint("u", 0, "")
	is.NotEqual(t, nil, Set("i", "2147483648"))
	is.NotEqual(t, nil, Set("u", "4294967296"))
}

// Issue 20998: Usage should respect CommandLine.output.
func TestUsageOutput(t *testing.T) {
	ResetForTesting(DefaultUsage)
	var buf strings.Builder
	CommandLine.SetOutput(&buf)
	defer func(old []string) { os.Args = old }(os.Args)
	os.Args = []string{"app", "--i=1", "--unknown"}
	Parse()
	const want = "flag provided but not defined: --i\nUsage of app:\n"
	is.Equal(t, want, buf.String())
}

func TestGetters(t *testing.T) {
	expectedName := "flag set"
	expectedErrorHandling := ContinueOnError
	expectedOutput := io.Writer(os.Stderr)
	fs := NewFlagSet(expectedName, expectedErrorHandling)

	is.Equal(t, expectedName, fs.Name())
	is.Equal(t, expectedErrorHandling, fs.ErrorHandling())
	is.Equal(t, expectedOutput, fs.Output())

	expectedName = "gopher"
	expectedErrorHandling = ExitOnError
	expectedOutput = os.Stdout
	fs.Init(expectedName, expectedErrorHandling)
	fs.SetOutput(expectedOutput)

	is.Equal(t, expectedName, fs.Name())
	is.Equal(t, expectedErrorHandling, fs.ErrorHandling())
	is.Equal(t, expectedOutput, fs.Output())
}

func TestParseError(t *testing.T) {
	for _, typ := range []string{"bool", "int", "int64", "uint", "uint64", "float64", "duration"} {
		fs := NewFlagSet("parse error test", ContinueOnError)
		fs.SetOutput(io.Discard)
		_ = fs.Bool("bool", false, "")
		_ = fs.Int("int", 0, "")
		_ = fs.Int64("int64", 0, "")
		_ = fs.Uint("uint", 0, "")
		_ = fs.Uint64("uint64", 0, "")
		_ = fs.Float64("float64", 0, "")
		_ = fs.Duration("duration", 0, "")
		// Strings cannot give errors.
		args := []string{"--" + typ + "=x"}
		err := fs.Parse(args) // x is not a valid setting for any flag.
		is.Err(t, err, "invalid")
		is.Err(t, err, "parse error")
	}
}

func TestRangeError(t *testing.T) {
	bad := []string{
		"--int=123456789012345678901",
		"--int64=123456789012345678901",
		"--uint=123456789012345678901",
		"--uint64=123456789012345678901",
		"--float64=1e1000",
	}
	for _, arg := range bad {
		fs := NewFlagSet("parse error test", ContinueOnError)
		fs.SetOutput(io.Discard)
		_ = fs.Int("int", 0, "")
		_ = fs.Int64("int64", 0, "")
		_ = fs.Uint("uint", 0, "")
		_ = fs.Uint64("uint64", 0, "")
		_ = fs.Float64("float64", 0, "")
		// Strings cannot give errors, and bools and durations do not return strconv.NumError.
		err := fs.Parse([]string{arg})
		is.Err(t, err, "invalid")
		is.Err(t, err, "value out of range")
	}
}

func TestExitCode(t *testing.T) {
	tests := map[string]struct {
		flag       string
		flagHandle string
		wantExit   int
	}{
		"undefined h":    {flag: "--h", wantExit: 2},
		"undefined help": {flag: "--help", wantExit: 2},
		"undefined flag": {flag: "--undefined", wantExit: 2},
		"defined h":      {flag: "--h", flagHandle: "h", wantExit: 0},
		"defined help":   {flag: "--help", flagHandle: "help", wantExit: 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			fs := NewFlagSet("test", ExitOnError)
			fs.SetOutput(io.Discard)
			if test.flagHandle != "" {
				var b bool
				fs.BoolVar(&b, test.flagHandle, false, "")
			}

			var exitCode int
			fs.SetExitForTesting(func(code int) { exitCode = code })

			err := fs.Parse([]string{test.flag})
			is.Equal(t, test.wantExit, exitCode)
			if test.flagHandle == "" {
				is.NotEqual(t, nil, err)
			} else {
				is.Err(t, err, nil)
			}
		})
	}
}

func mustPanic(t *testing.T, testName string, expected string, f func()) {
	t.Helper()
	defer func() {
		switch msg := recover().(type) {
		case nil:
			t.Errorf("%s\n: expected panic(%q), but did not panic", testName, expected)
		case string:
			if ok, _ := regexp.MatchString(expected, msg); !ok {
				t.Errorf("%s\n: expected panic(%q), but got panic(%q)", testName, expected, msg)
			}
		default:
			t.Errorf("%s\n: expected panic(%q), but got panic(%T%v)", testName, expected, msg, msg)
		}
	}()
	f()
}

func TestInvalidFlags(t *testing.T) {
	tests := []struct{ flag, errorMsg string }{
		{flag: "-foo", errorMsg: "flag \"-foo\" begins with -"},
		{flag: "foo=bar", errorMsg: "flag \"foo=bar\" contains ="},
	}
	for _, test := range tests {
		fs := NewFlagSet("", ContinueOnError)
		buf := &strings.Builder{}
		fs.SetOutput(buf)

		testName := fmt.Sprintf("FlagSet.Var(&v, %q, \"\")", test.flag)
		mustPanic(t, testName, test.errorMsg, func() {
			var v flagVar
			fs.Var(&v, test.flag, "")
		})
		is.Equal(t, test.errorMsg+"\n", buf.String())
	}
}

func TestRedefinedFlags(t *testing.T) {
	tests := []struct{ flagSetName, errorMsg string }{
		{flagSetName: "", errorMsg: "flag redefined: foo"},
		{flagSetName: "fs", errorMsg: "fs flag redefined: foo"},
	}
	for _, test := range tests {

		fs := NewFlagSet(test.flagSetName, ContinueOnError)
		buf := &strings.Builder{}
		fs.SetOutput(buf)

		var v flagVar
		fs.Var(&v, "foo", "")

		testName := fmt.Sprintf("flag redefined in FlagSet(%q)", test.flagSetName)
		mustPanic(t, testName, test.errorMsg, func() {
			fs.Var(&v, "foo", "")
		})
		is.Equal(t, test.errorMsg+"\n", buf.String())
	}
}

func TestUserDefinedBoolFunc(t *testing.T) {
	flags := NewFlagSet("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	var ss []string
	flags.BoolFuncShort("verbose", "v", "usage", func(s string) error {
		ss = append(ss, s)
		return nil
	})
	is.Err(t, flags.Parse([]string{"-v", "-v=2"}), nil)
	is.Equal(t, 2, len(ss))
	is.Equal(t, "[true 2]", fmt.Sprint(ss))

	// test usage
	var buf strings.Builder
	flags.SetOutput(&buf)
	flags.Parse([]string{"-x"})
	is.Equal(t, true, strings.Contains(buf.String(), "usage"))

	// test BoolFunc error
	flags = NewFlagSet("test", ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolFuncShort("verbose", "v", "usage", func(s string) error {
		return fmt.Errorf("test error")
	})
	is.Err(t, flags.Parse(nil), nil)                     // flag not set, so no error
	is.Err(t, flags.Parse([]string{"-v"}), "test error") // flag set, expect error
}

func TestDefineAfterSet(t *testing.T) {
	flags := NewFlagSet("test", ContinueOnError)
	flags.Set("myFlag", "value") // Set by itself doesn't panic.

	// Define-after-set panics.
	mustPanic(t, "DefineAfterSet", "flag myFlag set at .*/flag_test.go:.* before being defined", func() {
		_ = flags.String("myFlag", "default", "usage")
	})
}

func boolString(s string) string {
	if s == "0" {
		return "false"
	}
	return "true"
}
