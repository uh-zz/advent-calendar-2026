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

Go 1.24.7 でビルドした場合、`/api/go/aggregate` は 73 req/s・32.38 ms/req でした。Go のバージョンで結果が大きく変わります。

CPU はサーバーのプロセスツリー全体（Node.js と Go の実行ファイル）の合計で、ウォームアップ分も含む参考値です。

## `--experimental-new-server` について

Next.js 16.5.0 の npm パッケージには、Go 製の新しい `next start` サーバー（Switchyard）のバイナリが含まれていません。`next start --experimental-new-server` を実行すると、バイナリがないというエラーで終了します。試すには Next.js のリポジトリからビルドして、環境変数 `__NEXT_EXPERIMENTAL_SWITCHYARD_BINARY` でパスを指定する必要があります。
