/*
 * This code is part of qrace.
 *
 * (C) Copyright Chalmers Next Labs AB 2026
 *
 * This code is licensed under the Apache License, Version 2.0. You may
 * obtain a copy of this license in the LICENSE file in the root directory
 * of this source tree or at http://www.apache.org/licenses/LICENSE-2.0.
 *
 * Any modifications or derivative works of this code must retain this
 * copyright notice, and modified files need to carry a notice indicating
 * that they have been altered from the originals.
 */

/* Generated from the Rust source by cbindgen. Do not edit: see CONTRIBUTING.md. */

#ifndef QRACE_CLOUD_H
#define QRACE_CLOUD_H

#include <stdarg.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>

// What a function did: `QRACE_CLOUD_OK`, or why it failed, which `qrace_cloud_last_error_message` says.
enum QraceCloudStatus
#if defined(__cplusplus) || __STDC_VERSION__ >= 202311L
  : int32_t
#endif // defined(__cplusplus) || __STDC_VERSION__ >= 202311L
 {
  QRACE_CLOUD_OK = 0,
  // What was asked makes no sense.
  QRACE_CLOUD_INVALID_INPUT = 1,
  // The token is none that the cloud knows, or it has ended.
  QRACE_CLOUD_UNAUTHENTICATED = 2,
  // The user may not do that.
  QRACE_CLOUD_FORBIDDEN = 3,
  // There is no such thing, or none that the user may see.
  QRACE_CLOUD_NOT_FOUND = 4,
  // It cannot be done as things are now.
  QRACE_CLOUD_CONFLICT = 5,
  // Too much was asked in a short time.
  QRACE_CLOUD_TOO_MANY_REQUESTS = 6,
  // The cloud, a device, or the database of a cloud to be started cannot be used now. It may work later.
  QRACE_CLOUD_UNAVAILABLE = 7,
  // A file cannot be read or written.
  QRACE_CLOUD_IO_ERROR = 8,
  // A fault in qrace-cloud itself.
  QRACE_CLOUD_INTERNAL_ERROR = 9,
};
#ifndef __cplusplus
#if __STDC_VERSION__ >= 202311L
typedef enum QraceCloudStatus QraceCloudStatus;
#else
typedef int32_t QraceCloudStatus;
#endif // __STDC_VERSION__ >= 202311L
#endif // __cplusplus

// A program's way to a cloud, with the token of one user. Several threads may use one.
typedef struct QraceCloudClient QraceCloudClient;

// A cloud that is served on threads of its own until it is stopped.
typedef struct QraceCloudServer QraceCloudServer;

#ifdef __cplusplus
extern "C" {
#endif // __cplusplus

// The version of the library. The library owns it: do not free it.
const char *qrace_cloud_get_version(void);

// Makes ready to ask the cloud at an address, such as `https://cloud.example.com`. Nothing is asked yet.
//
// The address may be without `https` on this machine only, as anyone on the way could read the token. `token` may be
// null: without one, a cloud can be asked little. Free the client with `qrace_cloud_client_free`.
//
// # Safety
//
// `url` and `token` are null or zero-terminated strings, and `client` is null or can be written to.
QraceCloudStatus qrace_cloud_connect(const char *url,
                                     const char *token,
                                     struct QraceCloudClient **client);

// Asks for an operation by its name, such as `list_devices`, and gives what the cloud answers.
//
// `arguments` is a JSON object with the arguments by name, or null for none. `answer` is the text of JSON: `null` if the
// cloud only says that it is done. Free it with `qrace_cloud_free_string`.
//
// # Safety
//
// `client` is null or a live client, `operation` and `arguments` are null or zero-terminated strings, and `answer` is
// null or can be written to.
QraceCloudStatus qrace_cloud_call(const struct QraceCloudClient *client,
                                  const char *operation,
                                  const char *arguments,
                                  char **answer);

// Asks for an operation as `qrace_cloud_call` does, and writes what the cloud gives into a file, such as all that a job
// measured, with `get_data`. If it fails, no file is left.
//
// # Safety
//
// `client` is null or a live client, and `operation`, `arguments` and `file` are null or zero-terminated strings.
QraceCloudStatus qrace_cloud_download(const struct QraceCloudClient *client,
                                      const char *operation,
                                      const char *arguments,
                                      const char *file);

// Lists the operations that a cloud can be asked for, as a JSON array of objects: the `name` of each, what it `does`, the
// names of the arguments that it `takes`, and whether it `gives` `nothing`, a `value` or a `file`. Free it with
// `qrace_cloud_free_string`.
//
// # Safety
//
// `operations` is null or can be written to.
QraceCloudStatus qrace_cloud_list_operations(char **operations);

// Frees a client. Null is ignored.
//
// # Safety
//
// `client` is null, or a client that is not freed yet and that no other thread uses.
void qrace_cloud_client_free(struct QraceCloudClient *client);

// The reason the calling thread's last call failed. It is never null, and the library owns it: do not free
// it. It is valid until the thread next calls the library, and a call that succeeds leaves it as it was.
const char *qrace_cloud_last_error_message(void);

// Frees a string the library returned. Null is ignored.
//
// # Safety
//
// `text` is null, or a string an output of this library returned that is not yet freed.
void qrace_cloud_free_string(char *text);

// Starts a cloud, which is served until `qrace_cloud_server_stop`. Free it with `qrace_cloud_server_free`.
//
// `config` is the text of a configuration file, in TOML. See docs/configuration.md. It writes no log: run the program
// `qrace cloud start` for a cloud that is to stay.
//
// # Safety
//
// `config` is null or a zero-terminated string, and `server` is null or can be written to.
QraceCloudStatus qrace_cloud_server_start(const char *config,
                                          struct QraceCloudServer **server);

// The address of a cloud, as its configuration has it. The library owns it: do not free it. It is valid until the cloud is
// freed.
//
// # Safety
//
// `server` is null or a live cloud, and `url` is null or can be written to.
QraceCloudStatus qrace_cloud_server_get_url(const struct QraceCloudServer *server,
                                            const char **url);

// Stops a cloud, and returns once it has answered what it has begun, after 10 seconds at most. One that is stopped stays so.
//
// # Safety
//
// `server` is null or a live cloud.
QraceCloudStatus qrace_cloud_server_stop(const struct QraceCloudServer *server);

// Frees a cloud, which stops it as `qrace_cloud_server_stop` does. Null is ignored.
//
// # Safety
//
// `server` is null, or a cloud that is not freed yet and that no other thread uses.
void qrace_cloud_server_free(struct QraceCloudServer *server);

// Makes a token of a user, for whoever runs a cloud and needs no login. The cloud may be running, or not.
//
// `config` is the text of the cloud's configuration, `email` that of the user, who is created if there is none, and `days`
// how long the token lives. The token runs jobs in the project that is the user's alone; if `is_for_everything`, it does
// all that the user may instead. Free it with `qrace_cloud_free_string`.
//
// # Safety
//
// `config` and `email` are null or zero-terminated strings, and `token` is null or can be written to.
QraceCloudStatus qrace_cloud_create_token(const char *config,
                                          const char *email,
                                          bool is_for_everything,
                                          uint32_t days,
                                          char **token);

#ifdef __cplusplus
}  // extern "C"
#endif  // __cplusplus

#endif  /* QRACE_CLOUD_H */
