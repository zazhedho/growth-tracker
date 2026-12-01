export default function DisclosureSummary({ children }) {
  return (
    <summary>
      <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.75"
        strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="m3.5 6 4.5 4.5L12.5 6" />
      </svg>
      <span>{children}</span>
    </summary>
  );
}
