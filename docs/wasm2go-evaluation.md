# wasm2go parser evaluation

## 背景

go-mrbc は当初、Prism（`prism.wasm`）を wazero で実行して Ruby をパースしていた。パーサはプロセス内で再利用されるが、CLI の初回実行では wazero のコンパイル/キャッシュ処理が起動コストになる。また、コンパイラ本体に対して wazero 依存が大きい。

この評価では、Prism の Wasm を [wasm2go](https://github.com/goccy/wasm2go) で純 Go コードに変換し、wazero を置き換えた場合の効果を実測した。当初はメモリ保護と Go バージョンの懸念から見送ったが、再評価して Windows 64-bit 対応・自己完結したモジュール構成・Prism の自前ビルドを追加したうえで採用する方針とした。

## 結論

- **高速化効果は実際に確認できた。** 特に CLI の cold start と通常の parse/compile で明確な改善があった。
- **wasm2go 自体の信頼性に問題は見つからなかった。** 全テスト・バイト一致・race・Linux 実行を確認した。
- **前回の見送り理由は解消済み。**
  - Windows 64-bit/arm64 に `VirtualAlloc` による guard page 実装を追加した（Linux/macOS と同じメモリ保護）。
  - Go 1.25 以上を正式な最低バージョンにした。
  - Prism 1.9.0 を上流ソース（commit `c0e3781`）から自前ビルドし、その手順と SHA-256 を保存した。
  - 生成済み Go パーサを `internal/prism` に同梱し、go-ruby-prism と wazero への依存を削除した。`go install` を妨げる `replace` もない。
- **残る確認事項**は Windows 実機/CI での実行確認と、main へのマージ判断。
- Windows 実行確認は CI の `windows-latest` ジョブ（`go vet ./...` と `go test ./...`）で完了した。

## 実験条件

- 日付: 2026-12-26（初回評価）、2026-12-28 更新
- ベースコミット: `d9e8f54` (`release: prepare v0.3.5`)
- 実験ブランチ: `perf/wasm2go-parser`
- 作業場所: `/Users/hiroki/MyProjects/go-mrbc-wasm2go`（main worktree とは別）
- 比較用 baseline: 同一コミット `d9e8f54` の detached worktree
- 実装: `internal/prism` に生成済み `_prismwasm` と AST バインディングを同梱し、`internal/prism/wasm` を wasm2go 生成ランタイムへ差し替え

### Prism wasm の入手元

- `third_party/prism/prism.wasm` は ruby/prism commit
  `c0e37816e97e23e92524a4070e1b99a4025bc63f`（Prism 1.9.0、mruby 4.1.1 の
  Prism submodule と同一 commit）を上流ソースからビルドしたもの
- ビルド手順は `third_party/prism/Dockerfile` と `third_party/prism/README.md` に保存
- SHA-256: `4e522c461d5086e43e86e0d3a8914f3c3bcb604d621a53a15e6c9d90c6ffd128`
- 以前 go-ruby-prism v1.3.0 が同梱していた `prism.wasm` と**バイト単位で一致**した

### Go コード生成方法

```sh
go run github.com/goccy/wasm2go/cmd/wasm2go@v0.9.1 \
  -pure \
  -i third_party/prism/prism.wasm \
  -o internal/prism/_prismwasm/prismwasm.go \
  -pkg prismwasm \
  -import github.com/onohiroki/go-mrbc/internal/prism/_prismwasm \
  -entry-exports calloc,free,pm_serialize_parse,pm_buffer_init,pm_buffer_sizeof,pm_buffer_value,pm_buffer_length,pm_buffer_free
```

`-pure` を使った理由: デフォルト（asm/gcasm）生成は `fn402` で失敗したため。
生成コードは `internal/prism/_prismwasm` にコミットし、通常ビルドでは wasm2go を必要としない。

## 変更概要

- wazero 依存、wazero の vendoring、`go.sum`、Wazero compilation cache 設定を削除
- `third_party/go-ruby-prism` を削除し、必要なパーサコードを `internal/prism` に移動
  - `internal/prism/parser`: Prism AST の Go バインディング（go-ruby-prism v1.3.0 由来、MIT）
  - `internal/prism/wasm`: 生成済み `_prismwasm` を呼ぶラッパー
  - `internal/prism/_prismwasm`: wasm2go 生成コード（約 4.0 MB / 41 files）
- `third_party/prism` に自前ビルドした `prism.wasm`、Dockerfile、README、ライセンスを配置
- `go.mod` から外部依存をなくし、Go 要件を 1.25 に更新
- Windows 64-bit（amd64/arm64）用の guard page 実装を生成パッケージに追加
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
- self-built `prism.wasm` と以前の go-ruby-prism v1.3.0 同梱物の SHA-256 が一致

### クロスビルド

`CGO_ENABLED=0 go build ./cmd/gomrbc` で確認:

- OK: `linux/amd64`, `linux/arm64`, `windows/amd64`, `windows/arm64`, `darwin/amd64`, `darwin/arm64`, `freebsd/amd64`, `openbsd/amd64`, `netbsd/amd64`
- NG: `linux/386`（`math.MaxUint32` / `(1 << 31)` の既存オーバーフロー。baseline でも同一エラー）

### Go バージョン

- `go.mod` と README の最低要件を **Go 1.25** に更新済み
- 生成された `_prismwasm` は Go 1.25 で追加された `os.Root` の API を使用
- `GOTOOLCHAIN=go1.25.12` でビルド・`go vet`・全テストが成功
- wasm2go 生成器自体の実行には Go 1.26.5 以上が必要（開発時のみ）

## リスクと対応状況

1. **メモリ安全性のプラットフォーム差（対応済み・実機確認待ち）**
   - wasm2go の `-pure` 出力は線形メモリへ `unsafe` で直接アクセスする。
   - guard page による範囲外アクセスの trap は Linux/macOS と Windows 64-bit（追加実装）で有効。
   - 深いネスト入力で実際に OOB が起きることは確認済みで、Linux/macOS では guard が安全に trap する。
   - Windows 実機/CI での実行確認は完了した（`windows-latest` で `go vet ./...` と `go test ./...` が成功）。
   - 32-bit と BSD 系はヒープフォールバックのままで、パーサに対する非信頼入力の保護は弱い（プロジェクトの既存 32-bit ビルド自体も未対応）。

2. **最低 Go バージョン（対応済み）**
   - Go 1.25 に引き上げ、README と `go.mod` を更新した。

3. **生成コードのサイズと保守コスト（許容）**
   - 生成物が約 4 MB / 184k 行規模。
   - Prism を使っていない WASI 周辺コードも含まれるが、通常ビルドの依存は Go 標準ライブラリのみ。
   - default/asm 生成は現状 `fn402` で失敗するため `-pure` 固定。
   - 自前ビルド手順と元 commit、生成コマンド、ローカル変更点を `third_party/prism/README.md` に記録済み。

4. **効果がないケース**
   - `CompileLarge` はほぼ同等。ただし他ケースの改善とバイナリサイズ削減があるため許容する。

## 残課題

- ~~Windows 実機または Windows CI 上で、通常コンパイルと深いネスト入力からの復帰を確認する~~（CI `windows-latest` ジョブで確認済み）
- main にマージするか最終判断する
- 必要なら BSD/32-bit 向けの guard 対応も検討する

## 最終判断

性能・正しさ・配布性の面で採用条件を満たしているため、**wasm2go 方式を採用する**。
Windows 実機確認は残課題として、main へのマージ前に完了させる。

2026-12-30 追記: `windows-latest` CI ジョブで `go vet ./...` と `go test ./...` が成功し、Windows での実行確認も完了した。
