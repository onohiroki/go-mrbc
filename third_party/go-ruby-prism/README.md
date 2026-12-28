# go-ruby-prism (local fork)

Vendored from [go-ruby-prism](https://github.com/danielgatis/go-ruby-prism)
v1.3.0 (MIT, see `LICENSE.txt`). The `parser` package keeps the upstream AST
types and serializer. The runtime in `wasm/wasm.go` executes Prism through the
generated `prismwasm` package instead of wazero.

`prismwasm/` was generated from `wasm/prism.wasm` with
[wasm2go](https://github.com/goccy/wasm2go) v0.9.1:

```sh
go run github.com/goccy/wasm2go/cmd/wasm2go@v0.9.1 \
  -pure \
  -i third_party/go-ruby-prism/wasm/prism.wasm \
  -o third_party/go-ruby-prism/prismwasm/prismwasm.go \
  -pkg prismwasm \
  -import github.com/danielgatis/go-ruby-prism/prismwasm \
  -entry-exports calloc,free,pm_serialize_parse,pm_buffer_init,pm_buffer_sizeof,pm_buffer_value,pm_buffer_length,pm_buffer_free
```

The wasm2go generator itself requires Go 1.26.5 or newer. Regenerate into an
empty directory when upgrading Prism or wasm2go, and keep the same
`-entry-exports` list that `wasm/wasm.go` calls.

Local changes to the generated package:

- `prismwasm/linearmem_guard_windows.go` adds guarded linear memory on
  64-bit Windows with `VirtualAlloc` (reserve limit + guard, commit pages as
  the memory grows), matching the Linux/macOS guard.
- `prismwasm/linearmem_other.go` excludes 64-bit Windows from the plain
  heap fallback so the new guard file is used instead.

Reapply/keep these two files when regenerating `prismwasm`.
