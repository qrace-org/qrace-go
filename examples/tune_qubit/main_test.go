// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2027
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.

package main

import (
	"testing"

	"github.com/qrace-org/qrace-go/examples/internal/testutils"
)

func TestTuneQubit(t *testing.T) {
	output := testutils.Run(t, "../data/two_transmons", ".", "q06", "rabi_oscillations")
	testutils.RequireText(t, output, "q06: amp180 = ")
}
