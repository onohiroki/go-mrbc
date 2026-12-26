# wasm2go parser evaluation

## 背景

go-mrbc は Prism（`prism.wasm`）を wazero で実行して Ruby をパースしている。パーサはプロセス内で再利用されるが、CLI の初回実行では wazero のコンパイル/キャッシュ処理が起動コストになる。また、コンパイラ本体に対して wazero 依存が大きい。

この評価では、Prism の Wasm を [wasm2go](https://github.com/goccy/wasm2go) で純 Go コードに変換し、wazero を置き換えた場合の効果を実測した。

## 結論

- **高速化効果は実際に確認できた。** 特に CLI の cold start と通常の parse/compile で明確な改善があった。
- **ただし現時点では採用しない。** 主な理由は、メモリ安全性が 64-bit Linux/macOS に限定されることと、必要な Go バージョンが上がること。
- **Windows 対応（wasm2go 側の guard page / メモリ保護）が進んだら再検討する。**

## 実験条件

- 日付: 2026-12-26
- ベースコミット: `d9e8f54` (`release: prepare v0.3.5`)
- 実験ブランチ: `perf/wasm2go-parser`
- 実験コミット: `8796e6f`
- 作業場所: `/Users/hiroki/MyProjects/go-mrbc-wasm2go`（main worktree とは別）
- 比較用 baseline: 同一コミット `d9e8f54` の detached worktree
- 実装: `third_party/go-ruby-prism` をローカル vendoring し、`wasm/wasm.go` を wasm2go 生成ランタイム（`prismwasm`）へ差し替え

### 生成方法

```sh
go run github.com/goccy/wasm2go/cmd/wasm2go@v0.9.1 \
  -pure \
  -i third_party/go-ruby-prism/wasm/prism.wasm \
  -o third_party/go-ruby-prism/prismwasm/prismwasm.go \
  -pkg prismwasm \
  -import github.com/danielgatis/go-ruby-prism/prismwasm \
  -entry-exports calloc,free,pm_serialize_parse,pm_buffer_init,pm_buffer_sizeof,pm_buffer_value,pm_buffer_length,pm_buffer_free
```

`-pure` を使った理由: デフォルト（asm/gcasm）生成は `fn402` で失敗したため。

## 変更概要

- wazero 依存、`third_party/wazero`、`go.sum`、Wazero compilation cache 設定を削除
- `internal/frontend/lower.go` の parser 初期化を単純化（Wazero cache/env を廃止）
- `third_party/go-ruby-prism/prismwasm`（生成コード、約 4.0 MB / 41 files）を追加
- `third_party/wasm2go/LICENSE` を追加
- README / NOTICE / THIRD_PARTY_LICENSES / docs を更新

## ベンチマーク

### 環境

- Apple M4 (darwin/arm64)
- `GOMAXPROCS=10`
- Go 1.27.5（ベンチマーク実行時）
- ベンチコード: baseline/experiment で同一の in-process benchmark を使用
- CLI ベンチ: 同一入力 (`tiny.rb`, `small.rb`, `large.rb`) を 40 回（warm）/10 回（cold）、baseline/experiment 交互実行

### プロセス内ベンチマーク（中央値）

| Benchmark | baseline (wazero) | wasm2go | 変化 | allocs | B/op |
|---|---:|---:|---:|---:|---:|
| LowerTiny | 3.37 µs | 1.99 µs | -40.9% | 70 -> 49 | 1748 -> 1400 |
| LowerSmall | 29.29 µs | 20.80 µs | -29.0% | 249 -> 228 | 11144 -> 10888 |
| LowerMedium | 324.8 µs | 254.1 µs | -21.7% | 2337 -> 2316 | 139272 -> 139009 |
| LowerLarge | 3.34 ms | 2.76 ms | -17.5% | 22677 -> 22656 | 1379722 -> 1379468 |
| CompileTiny | 3.54 µs | 2.48 µs | -30.0% | 77 -> 56 | 2726 -> 2304 |
| CompileSmall | 32.52 µs | 25.19 µs | -22.5% | 298 -> 277 | 18128 -> 17872 |
| CompileMedium | 363.8 µs | 331.2 µs | -8.9% | 3052 -> 3031 | 232600 -> 232338 |
| CompileLarge | 3.704 ms | 3.716 ms | +0.3% (誤差範囲) | 29705 -> 29684 | 2307065 -> 2306829 |

※ CompileLarge は 5回×複数ラウンドで概ね同等。改善は確認できなかった。

### CLI ベンチマーク

| ケース | baseline median (min) | wasm2go median (min) | 変化 |
|---|---:|---:|---:|
| `--version` | 4.16 ms (3.25 ms) | 3.87 ms (2.88 ms) | -7.0% |
| tiny warm cache | 6.88 ms (5.50 ms) | 4.65 ms (3.37 ms) | -32.5% |
| small warm cache | 6.75 ms (5.58 ms) | 4.35 ms (3.45 ms) | -35.6% |
| large warm cache | 12.20 ms (10.01 ms) | 7.30 ms (5.97 ms) | -40.2% |
| tiny cold baseline | 103.69 ms (99.50 ms) | 3.98 ms (3.23 ms) | -96.2% |
| small cold baseline | 102.65 ms (99.16 ms) | 5.08 ms (3.97 ms) | -95.1% |
| large cold baseline | 110.25 ms (105.27 ms) | 8.20 ms (6.32 ms) | -92.6% |

補足:
- baseline の cold は `GOMRBC_WAZERO_CACHE` を毎回空にして測定。
- wasm2go 版は cache が不要。

### サイズ / ビルド

| 項目 | baseline (wazero) | wasm2go |
|---|---:|---:|
| `gomrbc` バイナリサイズ | 10,358,338 B (9.88 MB) | 8,508,386 B (8.11 MB) |
| クリーンビルド時間 (`go build ./cmd/gomrbc`) | 5.00 s real | 5.81 s real |
| クリーンビルド最大 RSS | 289 MB | 783 MB |
| クリーンビルド peak memory footprint | 21.7 MB | 28.5 MB |

## 正しさ / 互換性の確認

実施した確認:

- `gofmt -l .` : 差分なし
- `go vet ./...` : OK
- `RBENV_VERSION=mruby-4.1.1 go test -count=1 ./...` : OK
- `RBENV_VERSION=mruby-4.1.1 go test -race -count=1 ./...` : OK
- `RBENV_VERSION=mruby-4.1.1 go run ./cmd/compat -fail mruby/test mruby/mrbgems` : 204 files / 204 ok / 0 gaps
- `RBENV_VERSION=mruby-4.1.1 go run ./cmd/runtimecompat -fail -assert ... mruby/test/t mruby/mrbgems` : 135 files / 135 match
- `mrbc.TestSharedParserRecoversAfterTrap` : OK（深いネストで trap 後に通常コンパイルへ復帰）
- baseline / wasm2go で同一 204 corpus をコンパイルし、成功時の `.mrb` 出力を比較: **204/204 バイト一致**

### クロスビルド

`CGO_ENABLED=0 go build ./cmd/gomrbc` で確認:

- OK: `linux/amd64`, `linux/arm64`, `windows/amd64`, `darwin/amd64`, `darwin/arm64`, `freebsd/amd64`, `openbsd/amd64`, `netbsd/amd64`
- NG: `linux/386`（`math.MaxUint32` / `(1 << 31)` の既存オーバーフロー。baseline でも同一エラー）

### Go バージョン

- `go.mod` は `go 1.24` のまま
- 生成された `prismwasm` は `os.Root.Chmod/Chtimes/Rename/Readlink/Link/Symlink/Chown/Lchown` など Go 1.25 で追加された API を使用
- `GOTOOLCHAIN=go1.24.0 go build ./...` : **失敗**（上記 API 不足）
- `GOTOOLCHAIN=go1.25.12 go build ./...` : OK
- `GOTOOLCHAIN=go1.26.0 go build ./...` : OK

## リスク / 見送り理由

1. **メモリ安全性がプラットフォーム依存**
   - wasm2go の `-pure` 出力は線形メモリへ `unsafe` で直接アクセスする。
   - guard page による範囲外アクセスの trap は **64-bit Linux / macOS** に限定される（wasm2go docs）。
   - Windows / 32-bit / その他 Unix はヒープスライスにフォールバックし、guest の OOB をホストメモリ破壊として閉じ込められない可能性がある。
   - wazero は Wasm runtime として境界チェックされるため、この点では現行方式の方が安全性の性質が明確。

2. **最低 Go バージョン引き上げが必要**
   - 現行プロジェクトの宣言（Go 1.24+）と噛み合わない。
   - wasm2go v0.9.1 自体の実行にも新しい Go が必要。

3. **生成コードのサイズと保守コスト**
   - vendored 生成物が約 4 MB / 184k 行規模。
   - Prism が使っていない WASI 周辺コードも含まれる（`-pure`/単一出力の都合）。
   - default/asm 生成は現状 `fn402` で失敗するため、生成オプションに制約がある。

4. **効果がないケースがある**
   - `CompileLarge` はほぼ同等。コンパイル全体では parse 以外のコストが支配的になるケースがある。

## 再検討条件

- wasm2go の Windows/非対応プラットフォームでのメモリ保護が十分に改善される
- 最低 Go バージョン引き上げを許容できる
- 生成物サイズ/ビルドコストを許容できる、または生成方式（asm backend、WASI stub 削減など）に改善がある

## 最終判断

性能面の収穫は大きいが、クロスプラットフォームな pure Go ツールとしての安全性・互換性要件を満たさないため、**現時点では main へ採用しない**。
