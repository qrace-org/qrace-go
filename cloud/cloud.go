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
	"encoding/json"
	"fmt"
	"runtime"
)

// Arguments are what an operation takes, by name: values that encoding/json can write.
type Arguments map[string]any

// Cloud is a cloud at an address, asked with the token of one user. Several goroutines may use one
// at once.
type Cloud struct {
	client *C.QraceCloudClient
}

// Operation is something that a cloud can be asked.
type Operation struct {
	Name string `json:"name"`
	// Does is what it does, in words.
	Does string `json:"does"`
	// Takes are the names of its arguments.
	Takes []string `json:"takes"`
	// Gives is "nothing", "value", or "file" for one that is asked with Download.
	Gives string `json:"gives"`
}

// Connect makes ready to ask the cloud at an address, such as "https://cloud.example.com". Nothing
// is asked yet. The address may be without https on this machine only, as anyone on the way could
// read the token. The token may be empty: without one, a cloud can be asked little.
func Connect(url, token string) (*Cloud, error) {
	var texts cTexts
	defer texts.free()
	cURL, err := texts.copy(url, "the address")
	if err != nil {
		return nil, err
	}
	cToken, err := texts.copyOptional(token, "the token")
	if err != nil {
		return nil, err
	}
	var client *C.QraceCloudClient
	if err := call(func() C.QraceCloudStatus {
		return C.qrace_cloud_connect(cURL, cToken, &client)
	}); err != nil {
		return nil, err
	}
	cloud := &Cloud{client}
	runtime.SetFinalizer(cloud, (*Cloud).free)
	return cloud, nil
}

// Call asks for an operation by its name, such as Call("get_device", Arguments{"name": "loke"}).
// ListOperations lists them.
//
// It returns what the cloud answers, as encoding/json reads it into an any, or nil if it only says
// that it is done.
func (c *Cloud) Call(operation string, arguments Arguments) (any, error) {
	var texts cTexts
	defer texts.free()
	cOperation, cArguments, err := copyRequest(&texts, operation, arguments)
	if err != nil {
		return nil, err
	}
	var cAnswer *C.char
	err = call(func() C.QraceCloudStatus {
		return C.qrace_cloud_call(c.client, cOperation, cArguments, &cAnswer)
	})
	runtime.KeepAlive(c)
	if err != nil {
		return nil, err
	}
	var answer any
	if err := readJSON(takeString(cAnswer), &answer); err != nil {
		return nil, err
	}
	return answer, nil
}

// Download asks as Call does, and writes what the cloud gives into a file.
// Download("get_data", "job.npz", Arguments{"id": jobID}) gets all that a job measured. If it
// fails, no file is left.
func (c *Cloud) Download(operation, file string, arguments Arguments) error {
	var texts cTexts
	defer texts.free()
	cOperation, cArguments, err := copyRequest(&texts, operation, arguments)
	if err != nil {
		return err
	}
	cFile, err := texts.copy(file, "the name of the file")
	if err != nil {
		return err
	}
	err = call(func() C.QraceCloudStatus {
		return C.qrace_cloud_download(c.client, cOperation, cArguments, cFile)
	})
	runtime.KeepAlive(c)
	return err
}

// ListOperations lists what a cloud can be asked.
func ListOperations() ([]Operation, error) {
	var cOperations *C.char
	if err := call(func() C.QraceCloudStatus {
		return C.qrace_cloud_list_operations(&cOperations)
	}); err != nil {
		return nil, err
	}
	var operations []Operation
	if err := readJSON(takeString(cOperations), &operations); err != nil {
		return nil, err
	}
	return operations, nil
}

// free gives the client back to the library.
func (c *Cloud) free() {
	C.qrace_cloud_client_free(c.client)
}

// copyRequest is an operation and its arguments as the library takes them.
func copyRequest(texts *cTexts, operation string, arguments Arguments) (*C.char, *C.char, error) {
	cOperation, err := texts.copy(operation, "the operation")
	if err != nil || len(arguments) == 0 {
		return cOperation, nil, err
	}
	written, err := json.Marshal(arguments)
	if err != nil {
		return nil, nil, invalid("an argument cannot be written as JSON: %v", err)
	}
	cArguments, err := texts.copy(string(written), "an argument")
	return cOperation, cArguments, err
}

// readJSON reads a text that the library gave into value.
func readJSON(text string, value any) error {
	if err := json.Unmarshal([]byte(text), value); err != nil {
		return &Error{Kind: Internal, Message: fmt.Sprintf("the library gave no JSON: %v", err)}
	}
	return nil
}
