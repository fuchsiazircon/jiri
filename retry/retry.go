// Copyright 2015 The Vanadium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package retry provides a facility for retrying function
// invocations.
package retry

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"go.fuchsia.dev/jiri"
)

type RetryOpt interface {
	retryOpt()
}

type AttemptsOpt int

func (a AttemptsOpt) retryOpt() {}

type IntervalOpt time.Duration

func (i IntervalOpt) retryOpt() {}

const (
	defaultAttempts    = 3
	defaultIntervalSec = float64(5.0)
)

type exponentialBackoff struct {
	InitialIntervalSec float64
	MaxIntervalSec     float64
	Multiplier         float64
	Iteration          int
	Rand               *rand.Rand
}

func newExponentialBackoff(initialIntervalSec float64, maxIntervalSec float64, multiplier float64) *exponentialBackoff {
	e := &exponentialBackoff{
		InitialIntervalSec: initialIntervalSec,
		MaxIntervalSec:     maxIntervalSec,
		Multiplier:         multiplier,
		Iteration:          0,
		Rand:               rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	return e
}

func (e *exponentialBackoff) nextBackoff() time.Duration {
	nextSec := e.InitialIntervalSec*math.Pow(e.Multiplier, float64(e.Iteration)) + 10*e.Rand.Float64()
	e.Iteration++
	if nextSec > e.MaxIntervalSec {
		nextSec = e.MaxIntervalSec
	}
	return time.Duration(float64(time.Second) * nextSec)
}

// Function retries the given function for the given number of
// attempts at the given interval.
func Function(jirix *jiri.X, fn func() error, task string, opts ...RetryOpt) error {
	attempts, intervalSec := defaultAttempts, defaultIntervalSec
	for _, opt := range opts {
		switch typedOpt := opt.(type) {
		case AttemptsOpt:
			attempts = int(typedOpt)
		case IntervalOpt:
			intervalSec = time.Duration(typedOpt).Seconds()
		}
	}

	backoff := newExponentialBackoff(intervalSec, 64 /* maxIntervalSec */, 2 /* multiplier */)
	var err error
	for i := 1; i <= attempts; i++ {
		if i > 1 {
			jirix.Logger.Infof("Attempt %d/%d: %s\n\n", i, attempts, task)
		}
		if err = fn(); err == nil {
			return nil
		}
		if i < attempts {
			jirix.Logger.Errorf("%s\n\n", err)
			backoffInterval := backoff.nextBackoff()
			jirix.Logger.Infof("Wait for %s before next attempt...: %s\n\n", backoffInterval, task)
			time.Sleep(backoffInterval)
		}
	}
	if attempts > 1 {
		return fmt.Errorf("%q failed %d times in a row, Last error: %s", task, attempts, err)
	}
	return err
}
