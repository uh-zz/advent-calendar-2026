export const metadata = { title: "route.go vs route.ts" };

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="ja">
      <body style={{ fontFamily: "system-ui", maxWidth: 720, margin: "2rem auto" }}>{children}</body>
    </html>
  );
}
