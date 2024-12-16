// Copyright 2015 The Vanadium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cmdline

import (
	"context"
	"errors"
	"flag"
	"os"
	"strconv"

	"github.com/google/subcommands"
	_ "go.fuchsia.dev/jiri/metadata" // for the -metadata flag
	"go.fuchsia.dev/jiri/timing"
)

// Main implements the main function for the given commander.
func Main(env *Env, commander *subcommands.Commander) subcommands.ExitStatus {
	if env.Timer != nil && len(env.Timer.Intervals) > 0 {
		env.Timer.Intervals[0].Name = commander.Name()
	}
	ctx := AddEnvToContext(context.Background(), env)
	var flagTime bool
	var flagTimeFile string
	// Hack to get around the fact that we can't import the flagTime and
	// flagTimeFile variables into this package as that would cause circular
	// imports.
	commander.VisitAll(func(f *flag.Flag) {
		switch f.Name {
		case "time":
			flagTime, _ = strconv.ParseBool(f.Value.String())
		case "timefile":
			flagTimeFile = f.Value.String()
		}
	})
	code := commander.Execute(ctx)
	if err := writeTiming(env, flagTime, flagTimeFile); err != nil {
		if code == 0 {
			code = ExitCode(err)
		}
	}
	return code
}

func writeTiming(env *Env, timingEnabled bool, timeFile string) error {
	if !timingEnabled || env.Timer == nil {
		return nil
	}

	env.Timer.Finish()
	p := timing.IntervalPrinter{Zero: env.Timer.Zero}
	w := env.Stderr
	var cleanup func() error
	if timeFile != "" {
		f, openErr := os.OpenFile(timeFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if openErr != nil {
			return openErr
		}
		w = f
		cleanup = f.Close
	}
	err := p.Print(w, env.Timer.Intervals, env.Timer.Now())
	if cleanup != nil {
		if err2 := cleanup(); err == nil {
			err = err2
		}
	}
	return err
}

func NewErrWithExitCode(exitCode int, message string) error {
	return &errWithExitCode{ExitCode: exitCode, Message: message}
}

// errWithExitCode may be returned by Runner.Run to cause the program to exit with a
// specific error code.
type errWithExitCode struct {
	ExitCode int
	Message  string
}

// Error implements the error interface method.
func (e *errWithExitCode) Error() string {
	return e.Message
}

// ErrUsage indicates an error in command usage; e.g. unknown flags, subcommands
// or args.  It corresponds to exit code 2.
var ErrUsage = &errWithExitCode{
	ExitCode: 2,
	Message:  "error in command line",
}

// ExitCode returns the exit code corresponding to err.
//
//	0:    if err == nil
//	code: if err is ErrWithExitCode
//	1:    all other errors
//
// Writes the error message for "all other errors" to w, if w is non-nil.
func ExitCode(err error) subcommands.ExitStatus {
	if err == nil {
		return 0
	}
	var exitCodeErr *errWithExitCode
	if errors.As(err, &exitCodeErr) {
		return subcommands.ExitStatus(exitCodeErr.ExitCode)
	}
	return 1
}
