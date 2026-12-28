# Prism WebAssembly source

`prism.wasm` is built from upstream [ruby/prism](https://github.com/ruby/prism)
source, not copied from a prebuilt third-party release.

- Prism version: 1.9.0
- Source commit: `c0e37816e97e23e92524a4070e1b99a4025bc63f` (the same commit as
  the Prism submodule of mruby 4.1.1)
- Build: `Dockerfile` in this directory (`ruby:3.4-slim-bookworm`, WASI SDK
  25.0, `bundle exec rake templates && make wasm`)
- SHA-256: `4e522c461d5086e43e86e0d3a8914f3c3bcb604d621a53a15e6c9d90c6ffd128`

This build is byte-for-byte identical to the `prism.wasm` that go-ruby-prism
v1.3.0 bundled, confirming the previously used module came from the same
Prism 1.9.0 source.

## Rebuild

```sh
docker build -f third_party/prism/Dockerfile \
  --output type=local,dest=/tmp/prism-wasm third_party/prism
cp /tmp/prism-wasm/prism.wasm third_party/prism/prism.wasm
sha256sum third_party/prism/prism.wasm
```

The build downloads the pinned commit from GitHub and WASI SDK 25.0. Ruby,
the WASI SDK, Docker and network access are needed only when regenerating
the artifact; normal builds use the committed Go code.

## Generating the Go parser runtime

`internal/prism/_prismwasm` is generated from `third_party/prism/prism.wasm`
with [wasm2go](https://github.com/goccy/wasm2go) v0.9.1:

```sh
go run github.com/goccy/wasm2go/cmd/wasm2go@v0.9.1 \
  -pure \
  -i third_party/prism/prism.wasm \
  -o internal/prism/_prismwasm/prismwasm.go \
  -pkg prismwasm \
  -import github.com/onohiroki/go-mrbc/internal/prism/_prismwasm \
  -entry-exports calloc,free,pm_serialize_parse,pm_buffer_init,pm_buffer_sizeof,pm_buffer_value,pm_buffer_length,pm_buffer_free
```

The wasm2go generator itself requires Go 1.26.5 or newer. Generate into an
empty directory when upgrading Prism or wasm2go and keep the same
`-entry-exports` list that `internal/prism/wasm/wasm.go` calls. The leading
underscore in `_prismwasm` keeps generated code out of `./...` package
patterns (such as `go vet ./...`); it is imported explicitly.

Local changes to the generated package:

- `linearmem_guard_windows.go` adds guarded linear memory on 64-bit Windows
  with `VirtualAlloc` (reserve limit + guard, commit pages as the memory
  grows), matching the Linux/macOS guard.
- `linearmem_other.go` excludes 64-bit Windows from the plain heap fallback
  so the guard file is used instead.

Reapply/keep these two files when regenerating `prismwasm`.

## Parser bindings

`internal/prism/parser` and `internal/prism/wasm` are adapted from
go-ruby-prism v1.3.0 (MIT; see `LICENSE-go-ruby-prism.txt`). The AST types and
visitor are generated from Prism's `config.yml` / `version.h`; the runtime
wrapper calls the generated `_prismwasm` package directly instead of a
WebAssembly runtime.
