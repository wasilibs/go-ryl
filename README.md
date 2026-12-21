# go-ryl

go-ryl packages [ryl][1] as a Go command. It embeds the WebAssembly binary and runs it
with [wazy][2], a pure Go Wasm runtime. You can use `go install` or `go run` without
installing Rust or a separate Wasm runtime.

## Installation

Install ryl using `go install`.

```bash
go install github.com/wasilibs/go-ryl/cmd/ryl@latest
```

To avoid installation entirely, it can be convenient to use `go run`

```bash
go run github.com/wasilibs/go-ryl/cmd/ryl@latest .
```

[1]: https://github.com/owenlamont/ryl
[2]: https://github.com/samyfodil/wazy
