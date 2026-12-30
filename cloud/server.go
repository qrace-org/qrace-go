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

package cloud

/*
#include "qrace_cloud.h"
*/
import "C"

import (
	"runtime"
	"sync"
)

// defaultDays is how long a token lives if no other time is asked for.
const defaultDays = 30

// Server is a cloud of one's own, served from StartServer until Stop. It is for tests and trials,
// and writes no log. One that is to stay is run by "qrace cloud start".
type Server struct {
	url    string
	mutex  sync.Mutex
	handle *C.QraceCloudServer
}

// TokenOptions say what a token is for. The zero value is a token for jobs, for 30 days.
type TokenOptions struct {
	// Days is how long the token lives; 0 is 30.
	Days uint32
	// IsForEverything lets the token do all that the user may, in place of running jobs in the
	// project that is theirs alone.
	IsForEverything bool
}

// StartServer starts a cloud. The configuration is the text of a configuration file, in TOML.
func StartServer(config string) (*Server, error) {
	var texts cTexts
	defer texts.free()
	cConfig, err := texts.copy(config, "the configuration")
	if err != nil {
		return nil, err
	}
	var handle *C.QraceCloudServer
	if err := call(func() C.QraceCloudStatus {
		return C.qrace_cloud_server_start(cConfig, &handle)
	}); err != nil {
		return nil, err
	}
	server := &Server{handle: handle}
	runtime.SetFinalizer(server, (*Server).Stop)
	var cURL *C.char
	if err := call(func() C.QraceCloudStatus {
		return C.qrace_cloud_server_get_url(handle, &cURL)
	}); err != nil {
		server.Stop()
		return nil, err
	}
	server.url = C.GoString(cURL)
	return server, nil
}

// URL is the address of the cloud, as its configuration has it.
func (s *Server) URL() string {
	return s.url
}

// Stop stops the cloud, and returns once it has answered what it has begun, after 10 seconds at
// most. One that is stopped stays so.
func (s *Server) Stop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	C.qrace_cloud_server_free(s.handle)
	s.handle = nil
}

// CreateToken makes a token of a user, for whoever runs a cloud and needs no login. The user is
// created if there is none with the email. The cloud of the configuration may be running, or not,
// and does not keep the token.
func CreateToken(config, email string, options TokenOptions) (string, error) {
	var texts cTexts
	defer texts.free()
	cConfig, err := texts.copy(config, "the configuration")
	if err != nil {
		return "", err
	}
	cEmail, err := texts.copy(email, "the email")
	if err != nil {
		return "", err
	}
	days := options.Days
	if days == 0 {
		days = defaultDays
	}
	var cToken *C.char
	if err := call(func() C.QraceCloudStatus {
		return C.qrace_cloud_create_token(
			cConfig, cEmail, C.bool(options.IsForEverything), C.uint32_t(days), &cToken)
	}); err != nil {
		return "", err
	}
	return takeString(cToken), nil
}
