import "../styles/dashboard.css";

export const metadata = {
  title: "Catatan Tumbuh",
  description: "Catat pengukuran dan perkembangan anak bersama keluarga.",
};

export default function RootLayout({ children }) {
  return (
    <html lang="id">
      <body>{children}</body>
    </html>
  );
}
