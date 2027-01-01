# qrace-control for Go

OpenQASM 3 programs compiled for Qblox clusters and run on them, in Go, with no Python. With it comes the digital twin of
the instruments and the chip.

> It is in the module of all components: `go get github.com/qrace-org/qrace-go@v0.2701.5`.

| Import | For |
| --- | --- |
| `github.com/qrace-org/qrace-go/control` | Errors, and the formats of documents |
| `…/control/qasm` | Parsing a program, and converting it to a schedule |
| `…/control/schedule` | Schedules, built in code or read |
| `…/control/qblox` | Compiling a program, and running it on a cluster |
| `…/control/spirack` | Setting an SPI rack |
| `…/control/twin` | Starting a twin |

[The reference](https://qrace-org.github.io/qrace/latest/control/reference/go.html) has the rest.
