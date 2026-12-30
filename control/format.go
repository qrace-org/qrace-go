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

package control

// Format is how the text of a document is written.
type Format int

// The formats of documents. A configuration of qblox-scheduler is JSON or YAML, a schedule JSON,
// and a chip or a wiring of the twin JSON, YAML or TOML.
const (
	JSON Format = iota
	YAML
	TOML
)

// String names the format, as in "JSON".
func (f Format) String() string {
	switch f {
	case JSON:
		return "JSON"
	case YAML:
		return "YAML"
	case TOML:
		return "TOML"
	default:
		return "unknown"
	}
}
