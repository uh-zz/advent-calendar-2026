const routes = [
  { name: "hello", query: "" },
  { name: "aggregate", query: "?n=20000" },
  { name: "primes", query: "?n=2000000" },
  { name: "stream", query: "" },
];

export default function Page() {
  return (
    <main>
      <h1>route.go vs route.ts</h1>
      <p>同じ処理を TypeScript と Go の Route Handler で実装して比較するデモです。</p>
      <table>
        <thead>
          <tr>
            <th align="left">処理</th>
            <th align="left">route.ts</th>
            <th align="left">route.go</th>
          </tr>
        </thead>
        <tbody>
          {routes.map((r) => (
            <tr key={r.name}>
              <td>{r.name}</td>
              <td>
                <a href={`/api/ts/${r.name}${r.query}`}>/api/ts/{r.name}</a>
              </td>
              <td>
                <a href={`/api/go/${r.name}${r.query}`}>/api/go/{r.name}</a>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </main>
  );
}
