import Link from "next/link";

export default function Brand({ workspace = false }) {
  const Home = workspace ? Link : "a";
  return (
    <Home className="brand" href="/" aria-label="Catatan Tumbuh">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinejoin="round" aria-hidden="true">
        <path d="M10 2c0 5-3 8-8 8 5 0 8 3 8 8 0-5 3-8 8-8-5 0-8-3-8-8Z" />
        <path d="M19 15v6m-3-3h6" strokeLinecap="round" />
      </svg>
      <span>Catatan Tumbuh</span>
    </Home>
  );
}
