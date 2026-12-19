# WebSocket echo server in Go

A small experiment in implementing [RFC 6455](https://www.rfc-editor.org/info/rfc6455/) with the Go standard library. The server upgrades an HTTP request, reads masked WebSocket frames, and echoes complete text and binary messages. It has no third-party dependencies.
