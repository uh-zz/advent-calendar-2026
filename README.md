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

2 vCPU（Intel Xeon 2.10GHz）/ Linux amd64 / Node.js 22 / Go 1.27.4、同時接続 32、15 秒間。負荷生成ツールも同じマシンで動かしているので、絶対値ではなく相対比較として見てください。

| ルート | req/s | p50 (ms) | p99 (ms) | CPU (ms/req) |
| --- | ---: | ---: | ---: | ---: |
| `/api/ts/hello` | 1,534 | 19.54 | 42.04 | 0.88 |
| `/api/go/hello` | 5,123 | 5.92 | 13.78 | 0.29 |
| `/api/ts/aggregate?n=20000` | 112 | 278.39 | 403.02 | 11.79 |
| `/api/go/aggregate?n=20000` | 121 | 232.87 | 747.53 | 19.29 |
| `/api/ts/primes?n=2000000` | 84 | 369.80 | 680.52 | 15.30 |
| `/api/go/primes?n=2000000` | 282 | 102.87 | 442.63 | 8.17 |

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

- Linux amd64 でバイナリのビルドが通ることは確認済みですが、新サーバーでの起動と計測は未確認です。
- CPU の列は、起動した Node.js プロセスとその直接の子プロセスから集計しています。新サーバーではプロセス構成が変わるため、正しく取れない可能性があります。req/s とレイテンシの列は影響を受けません。
- CPU の集計は `/proc` を読むので、macOS では CPU の列が 0 になります。
