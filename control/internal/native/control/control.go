// This code is part of qrace.
//
// (C) Copyright Chalmers Next Labs AB 2026
//
// This code is licensed under the Apache License, Version 2.0. You may
// obtain a copy of this license in the LICENSE file in the root directory
// of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
//
// Any modifications or derivative works of this code must retain this
// copyright notice, and modified files need to carry a notice indicating
// that they have been altered from the originals.
//

// Package control links the control library, which scripts/build-library.sh puts in this folder with its header. A program
// finds it here when it runs, or else, on Linux, beside the program itself.
package control

/*
#cgo LDFLAGS: -L${SRCDIR} -Wl,-rpath,${SRCDIR}
#cgo linux LDFLAGS: -Wl,-rpath,$ORIGIN
#cgo darwin,arm64 LDFLAGS: -lqrace_control_ffi_darwin_arm64
#cgo linux,amd64 LDFLAGS: -lqrace_control_ffi_linux_amd64
#cgo linux,arm64 LDFLAGS: -lqrace_control_ffi_linux_arm64
*/
import "C"
