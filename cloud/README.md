# qrace-cloud for Go

The package `cloud` of qrace's Go module. It asks a cloud for its devices, bookings, projects and jobs, and runs a cloud of
one's own. Circuits are sent with the package `qrace` of the same module.

```sh
go get github.com/qrace-org/qrace-go@v0.2701.0-rc.5
```

```go,ignore
asked, err := cloud.Connect("https://cloud.example.com", "qrace_...")
if err != nil {
	return err
}
answer, err := asked.Call("list_devices", nil)
if err != nil {
	return err
}
for _, device := range answer.(map[string]any)["data"].([]any) {
	fmt.Println(device.(map[string]any)["name"])
}

_, err = asked.Call("create_booking", cloud.Arguments{
	"name": "loke", "starts_at": "2027-02-01T09:00:00Z", "ends_at": "2027-02-01T10:00:00Z",
})
if err != nil {
	return err
}
err = asked.Download("get_data", "job.npz", cloud.Arguments{"id": "5655b4b8-a589-4b8b-89eb-5204625c141a"})
```

Arguments and answers are what `encoding/json` has for JSON: maps, slices, strings, `float64` and booleans.

Each operation has the name that
[the description of the API](https://github.com/qrace-org/qrace/blob/main/qrace-cloud/openapi/openapi.json) has for it.
`ListOperations()` lists them with what each takes. One that the cloud refuses returns a `*cloud.Error`, whose `Kind` says
why.

A `Server` is a cloud for as long as a program runs, to try it or to test with:

```go
package main

import (
	"fmt"
	"log"

	"github.com/qrace-org/qrace-go/cloud"
)

const config = `
server.url = "http://127.0.0.1:8012"
database.url = "sqlite://cloud.db"
accounts.admins = ["ada@example.com"]
`

func main() {
	server, err := cloud.StartServer(config)
	if err != nil {
		log.Fatal(err)
	}
	defer server.Stop()
	token, err := cloud.CreateToken(config, "ada@example.com", cloud.TokenOptions{IsForEverything: true})
	if err != nil {
		log.Fatal(err)
	}
	asked, err := cloud.Connect(server.URL(), token)
	if err != nil {
		log.Fatal(err)
	}
	me, err := asked.Call("get_me", nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(me)
}
```

One that is to stay is run by `qrace cloud start`.
[Its configuration](https://github.com/qrace-org/qrace/blob/main/qrace-cloud/docs/configuration.md) has all there is to set.

In [qrace's repository](https://github.com/qrace-org/qrace), build its library with a Rust toolchain, and test it with Go:

```sh
scripts/build-library.sh
scripts/check.sh
```
