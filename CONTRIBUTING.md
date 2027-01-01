# Contributing

Issues are welcome in this repository. Pull requests from the general public are not accepted yet.

The code is developed in [qrace](https://github.com/qrace-org/qrace), which has this module, the Rust libraries under it and the
packages of the other languages. Each release of qrace writes all files here, so a change made here would be lost with the next
one.

| To change | Go to |
| --- | --- |
| `sdk` | [`qrace-sdk/bindings/go`](https://github.com/qrace-org/qrace/tree/main/qrace-sdk/bindings/go) |
| `control` | [`qrace-control/bindings/go`](https://github.com/qrace-org/qrace/tree/main/qrace-control/bindings/go) |
| `tuner` | [`qrace-tuner/bindings/go`](https://github.com/qrace-org/qrace/tree/main/qrace-tuner/bindings/go) |
| `docs` | The page that is named in the first line of each |
| Anything else | [`tools/release/go`](https://github.com/qrace-org/qrace/tree/main/tools/release/go) |

[qrace's CONTRIBUTING.md](https://github.com/qrace-org/qrace/blob/main/CONTRIBUTING.md) says how to build and test it.

## Layout

| Folder | What is in it |
| --- | --- |
| `sdk`, `control`, `tuner` | The packages, one folder for each component of qrace |
| `internal` in each of them | What calls the C library: its generated layer, and in `native` the library itself for each system |
| `docs` | The guides and the reference, and a test that their programs compile |
| `examples` | Programs, each with its test, and in `data` the files that they read |

## Tests

```shell
go vet ./...
go test ./...
```

The instruments and the chip are simulated. The unit tests are in qrace, and pass before each release.
