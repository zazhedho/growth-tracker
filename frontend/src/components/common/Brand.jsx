import Link from "next/link";

export default function Brand({ workspace = false }) {
  const Home = workspace ? Link : "a";
  return (
    <Home className="brand" href="/" aria-label="zegrow">
      <svg viewBox="0 0 48 48" aria-hidden="true">
        <path d="M24 3c2.6 0 4.4 1.7 4.4 4.2" fill="none" stroke="#ffcf4d" strokeWidth="3.4" strokeLinecap="round" />
        <circle cx="24" cy="27" r="19" fill="#ffd95e" />
        <circle cx="17" cy="25" r="2.9" fill="#2a2f5a" />
        <circle cx="31" cy="25" r="2.9" fill="#2a2f5a" />
        <path d="M20.8 30.8 24 34l3.2-3.2Z" fill="#ff8a3d" stroke="#ff8a3d" strokeWidth="1.8" strokeLinejoin="round" />
        <circle cx="12" cy="31" r="2.7" fill="#ff9fc4" />
        <circle cx="36" cy="31" r="2.7" fill="#ff9fc4" />
      </svg>
      <span>zegrow</span>
    </Home>
  );
}
