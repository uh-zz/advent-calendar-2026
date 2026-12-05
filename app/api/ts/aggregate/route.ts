import type { NextRequest } from "next/server";

type Order = { id: number; category: string; amount: number; quantity: number };
type Summary = { category: string; orders: number; quantity: number; revenue: number };

const categories = ["book", "food", "game", "music", "sport", "tool", "toy", "wear"];

// 線形合同法で決定的な注文データを作る（Go 版と同じ結果になる）
function generate(n: number): Order[] {
  let seed = 42;
  const next = () => {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed;
  };
  const orders: Order[] = new Array(n);
  for (let i = 0; i < n; i++) {
    orders[i] = {
      id: i + 1,
      category: categories[next() % categories.length],
      amount: (next() % 10000) + 100,
      quantity: (next() % 5) + 1,
    };
  }
  return orders;
}

export async function GET(request: NextRequest) {
  const n = Math.min(Number(request.nextUrl.searchParams.get("n") ?? "20000") || 20000, 200000);

  // 1. 生成 → 2. JSON にエンコード → 3. デコード → 4. カテゴリ別に集計
  const payload = JSON.stringify(generate(n));
  const orders = JSON.parse(payload) as Order[];

  const byCategory = new Map<string, Summary>();
  for (const o of orders) {
    let s = byCategory.get(o.category);
    if (!s) {
      s = { category: o.category, orders: 0, quantity: 0, revenue: 0 };
      byCategory.set(o.category, s);
    }
    s.orders++;
    s.quantity += o.quantity;
    s.revenue += o.amount * o.quantity;
  }
  const summaries = [...byCategory.values()].sort((a, b) => a.category.localeCompare(b.category));

  return Response.json({ n, payloadBytes: payload.length, summaries });
}
