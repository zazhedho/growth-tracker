const features = [
  <path key="rabbit" d="M29 43C16 30 15 7 26 6c8-1 12 12 13 25C41 18 45 8 53 10c10 2 8 22-2 33Z" fill="#C9AEEA" />,
  <g key="bear" fill="#D5A077"><circle cx="24" cy="29" r="12" /><circle cx="56" cy="29" r="12" /></g>,
  <path key="chick" d="M34 31c-9-12-1-23 5-17 3 3 3 7 3 10 6-10 15-9 14-2-1 4-6 8-12 11Z" fill="#FFCC65" />,
  <path key="cat" d="M18 44C11 33 12 17 16 15c4-3 17 6 24 13 7-7 20-16 24-13 4 2 5 18-2 29Z" fill="#EDAA83" />,
  <g key="frog" fill="#A6D285"><circle cx="27" cy="28" r="11" /><circle cx="53" cy="28" r="11" /></g>,
  <path key="pup" d="M13 49C4 48 9 20 23 20c8 0 12 7 17 7s9-7 17-7c14 0 19 28 10 29-8 1-7-8-12-12H25c-5 4-4 13-12 12Z" fill="#B591D3" />,
];
const fur = ["#E2CEF8", "#EDC29A", "#FFE39A", "#FFD3AA", "#C1E3A8", "#F0D9F7"];

export default function AnimalFace({ animal }) {
  return (
    <svg className="animal-face" viewBox="0 0 80 76" aria-hidden="true" focusable="false">
      <g stroke="#514066" strokeWidth="2" strokeLinejoin="round">
        {features[animal]}
        <path d="M40 25c17 0 29 11 29 25 0 13-12 20-29 20s-29-7-29-20c0-14 12-25 29-25Z" fill={fur[animal]} />
      </g>
      <path d="M18 47c2-6 7-10 12-12" fill="none" stroke="#FFF6E8" strokeWidth="2.5" strokeLinecap="round" />
      <g fill="#2A2F5A"><circle cx="29" cy="49" r="2.6" /><circle cx="51" cy="49" r="2.6" /></g>
      <g fill="#DB708F"><ellipse cx="22" cy="55" rx="4" ry="2.7" /><ellipse cx="58" cy="55" rx="4" ry="2.7" /></g>
      {animal === 2 ? <path d="M35 52q5-5 10 0-5 8-10 0Z" fill="#C26C29" />
        : <path d="M33 53q3 5 7 0 4 5 7 0" fill="none" stroke="#2A2F5A" strokeWidth="1.8" strokeLinecap="round" />}
    </svg>
  );
}
