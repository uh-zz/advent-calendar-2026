import type { NextRequest } from "next/server";

// エラトステネスのふるいで n 以下の素数を数える（JSON を介さない純粋な計算）
export async function GET(request: NextRequest) {
  const n = Math.min(Number(request.nextUrl.searchParams.get("n") ?? "2000000") || 2000000, 20000000);

  const composite = new Uint8Array(n + 1);
  let count = 0;
  for (let i = 2; i <= n; i++) {
    if (composite[i]) continue;
    count++;
    for (let j = i * i; j <= n; j += i) composite[j] = 1;
  }

  return Response.json({ n, primes: count });
}
