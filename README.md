# advent-calendar-2026

Next.js 16.5 で実験的に追加された `route.go`（Go で書く Route Handler）を、同じ処理の `route.ts` と比較する検証アプリです。

## 必要なもの

- Node.js 22 以上
- Go 1.24 以上（`next dev` と `next build` で必要。`next start` では不要）。このリポジトリは Go 1.27.4 で検証しています

## 動かし方

```bash
npm install
npm run dev     # http://localhost:3000
```

```bash
npm run build
npm run start
```

## エンドポイント

同じ処理を `/api/ts/*`（`route.ts`）と `/api/go/*`（`route.go`）に実装しています。

| パス | 内容 |
| --- | --- |
| `hello` | 固定の JSON を返すだけ |
| `aggregate?n=20000` | 注文データを n 件生成し、JSON にエンコード → デコード → カテゴリ別に集計 |
| `primes?n=2000000` | エラトステネスのふるいで n 以下の素数を数える |
| `stream` | 200ms ごとにチャンクを返す（Server-Sent Events） |

## ベンチマーク

```bash
npm run build
npm run bench
```

`bench/main.go` は標準ライブラリだけで書いた負荷生成ツールで、`scripts/bench.sh` がサーバーの起動、計測、CPU 時間の集計までを行います。同時接続数などは環境変数で変更できます（`scripts/bench.sh` の先頭を参照）。

### 計測結果の例

Apple Silicon の Mac 上の Linux arm64 コンテナ（apple/container、5 CPU）/ Node.js 26.13.0 / Go 1.27.4、同時接続 32、15 秒間。負荷生成ツールも同じコンテナで動かしているので、絶対値ではなく相対比較として見てください。

通常の `next start`:

| ルート | req/s | p50 (ms) | p99 (ms) | CPU (ms/req) |
| --- | ---: | ---: | ---: | ---: |
| `/api/ts/hello` | 6,537 | 4.41 | 8.49 | 0.35 |
| `/api/go/hello` | 16,282 | 1.84 | 5.35 | 0.13 |
| `/api/ts/aggregate?n=20000` | 192 | 164.29 | 261.40 | 8.61 |
| `/api/go/aggregate?n=20000` | 397 | 68.94 | 258.91 | 11.94 |
| `/api/ts/primes?n=2000000` | 162 | 190.38 | 285.53 | 9.22 |
| `/api/go/primes?n=2000000` | 822 | 23.20 | 201.99 | 5.80 |

`next start --experimental-new-server`:

| ルート | req/s | p50 (ms) | p99 (ms) | CPU (ms/req) |
| --- | ---: | ---: | ---: | ---: |
| `/api/ts/hello` | 6,155 | 4.76 | 8.99 | 0.43 |
| `/api/go/hello` | 45,386 | 0.71 | 1.92 | 0.07 |
| `/api/ts/aggregate?n=20000` | 192 | 162.75 | 267.12 | 8.89 |
| `/api/go/aggregate?n=20000` | 402 | 67.94 | 254.28 | 11.82 |
| `/api/ts/primes?n=2000000` | 162 | 194.43 | 320.71 | 9.01 |
| `/api/go/primes?n=2000000` | 817 | 22.82 | 219.18 | 5.83 |

CPU はサーバーのプロセスツリー全体（Node.js と Go の実行ファイル）の合計で、ウォームアップ分も含む参考値です。

## `--experimental-new-server` について

Next.js 16.5.0 の npm パッケージには、Go 製の新しい `next start` サーバー（Switchyard）のバイナリが含まれていません。`next start --experimental-new-server` を実行すると、バイナリがないというエラーで終了します。

試すには、Next.js のリポジトリからバイナリをビルドして、環境変数でパスを指定します。macOS と Linux が対象で、Windows は未対応です。

```bash
# 1. 新サーバーのソースを取得してビルド（Go 1.24 以上が必要）
git clone --depth 1 --branch v16.5.0 --filter=blob:none --sparse https://github.com/vercel/next.js
cd next.js
git sparse-checkout set packages/next/src/server/switchyard
cd packages/next/src/server/switchyard
go build -o ~/switchyard .
```

```bash
# 2. このリポジトリで、バイナリを指定して起動
export __NEXT_EXPERIMENTAL_SWITCHYARD_BINARY=~/switchyard
npm run build
npm run start:new
```

ベンチマークも同じ環境変数を設定したうえで、`SERVER_FLAGS` を渡すと新サーバーで計測できます。`SERVER_FLAGS` なしの結果と見比べてください。

```bash
SERVER_FLAGS=--experimental-new-server npm run bench
```

注意点:

- Linux arm64 のコンテナで、ビルド・起動・計測ができることを確認しています。
- CPU の列は、起動した Node.js プロセスとその直接の子プロセスから集計しています。新サーバーではプロセス構成が変わるため、正しく取れない可能性があります。req/s とレイテンシの列は影響を受けません。
- CPU の集計は `/proc` を読むので、macOS では CPU の列が 0 になります。

### 直接処理できない場合を計測する

Go 製のサーバーが Go のルートを直接処理するのは、`proxy.ts` や `redirects` などを使っていないアプリだけです。条件を満たさない状態は、何もしない `proxy.ts` を置くと再現できます。

```bash
cp examples/proxy.ts proxy.ts
npm run build

# 通常のサーバー
ROUTES="ts/hello go/hello" npm run bench

# Go 製のサーバー（DEBUG を付けると、直接処理しない理由がログに出る）
DEBUG=next:switchyard ROUTES="ts/hello go/hello" SERVER_FLAGS=--experimental-new-server npm run bench
grep 'route table' bench/results/server.log

# 元に戻す
rm proxy.ts
npm run build
```
