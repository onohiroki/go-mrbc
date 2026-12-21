module github.com/onohiroki/go-mrbc

go 1.24

require github.com/danielgatis/go-ruby-prism v1.3.0

require github.com/tetratelabs/wazero v1.9.0

replace github.com/tetratelabs/wazero => ./third_party/wazero

retract v0.3.3
