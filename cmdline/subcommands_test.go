// Copyright 2024 The Fuchsia Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmdline

import (
	"fmt"
	"testing"

	"github.com/google/subcommands"
)

func TestExitCodeErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want subcommands.ExitStatus
	}{
		{
			name: "no error",
			want: 0,
		},
		{
			name: "generic error",
			err:  fmt.Errorf("foo"),
			want: 1,
		},
		{
			name: "exit status error",
			err:  NewErrWithExitCode(42, "got an error"),
			want: 42,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc := tc
			t.Parallel()
			got := ExitCode(tc.err)
			if got != tc.want {
				t.Errorf("Wrong exit code %d, wanted %d", got, tc.want)
			}
		})
	}
}
