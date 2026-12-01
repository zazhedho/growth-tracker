import { Baloo_2, Nunito } from "next/font/google";
import "../styles/dashboard.css";

const display = Baloo_2({ subsets: ["latin"], variable: "--font-display" });
const body = Nunito({ subsets: ["latin"], variable: "--font-body" });

export const metadata = {
  title: "Catatan Tumbuh",
  description: "Catat pengukuran dan perkembangan anak bersama keluarga.",
};

export default function RootLayout({ children }) {
  return (
    <html lang="id" className={`${display.variable} ${body.variable}`}>
      <body>{children}</body>
    </html>
  );
}
