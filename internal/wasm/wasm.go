package wasm

import _ "embed"

//go:embed ryl.wasm
var Ryl []byte

//go:embed memory.wasm
var Memory []byte
