# go-victron
[![Audit & Test](https://github.com/koestler/go-victron/actions/workflows/audit.yml/badge.svg)](https://github.com/koestler/go-victron/actions/workflows/audit.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/koestler/go-victron.svg)](https://pkg.go.dev/github.com/koestler/go-victron)

A Go implementation of Victron Energy's VE.Direct and BLE protocols.

## Status
- VE.Direct: tested and production ready.
- BLE: still in development; the API and behaviour may change.

## Usage
See https://pkg.go.dev/github.com/koestler/go-victron for documentation.

A simple command line tool to try out the library lives in a separate repository:
https://github.com/koestler/go-victron-cli. It is only meant for quick testing and playing around.

A full-fledged client with MQTT and HTTP interfaces is available at
https://github.com/koestler/go-iotdevice.

## Development

Install local dependencies / build tools:
```bash
go install honnef.co/go/tools/cmd/staticcheck@latest
```

Build, test, and audit the code:
```bash
go build ./...
go vet ./...
go test ./...
staticcheck ./...
```
