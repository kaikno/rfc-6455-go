# WebSocket echo server in Go

A small experiment in implementing [RFC 6455](https://www.rfc-editor.org/info/rfc6455/) with the Go standard library. The server upgrades an HTTP request, reads masked WebSocket frames, and echoes complete text and binary messages. It has no third-party dependencies.

## Local development

With Go 1.24.1 or newer and Make installed, run `make run` from the repository root.
Connect a WebSocket client to `ws://localhost:8080/` and send a message to see it echoed.

Run `make hooks` once per clone to set Git's local hooks directory to `.githooks`.
The pre-commit hook checks formatting and runs `go vet` on a temporary copy of
the staged project. It leaves your working files and staging area untouched.

- `make lint` checks the current working directory.
- `make fmt` formats Go files in place. Review and stage the changes before committing.
