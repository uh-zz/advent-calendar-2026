// 何もしない proxy.ts。
//
// Go 製の next start（--experimental-new-server）は、proxy.ts があるアプリでは
// Go のルートを直接処理しない。その状態を計測するために使う。
//
//   cp examples/proxy.ts proxy.ts   # 有効にする
//   rm proxy.ts                     # 元に戻す
import { NextResponse } from "next/server";

export function proxy() {
  return NextResponse.next();
}
