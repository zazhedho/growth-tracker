const paths = {
  records: "M5 4h6a3 3 0 0 1 3 3v13a3 3 0 0 0-3-3H5z M14 7a3 3 0 0 1 3-3h2v13h-2a3 3 0 0 0-3 3 M8 8h3m-3 4h3",
  immunization: "m15 4 5 5m-2.5-2.5-3 3m-2-2 4 4-6 6a2 2 0 0 1-2.8 0l-1.2-1.2a2 2 0 0 1 0-2.8l6-6Zm-2 2 2 2m-4 0 2 2m-4 3L4 20",
  family: "M14 20v-2a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v2m18 0v-2a4 4 0 0 0-3.5-4M12 7.5a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0ZM16 4.3a3.5 3.5 0 0 1 0 6.5",
  account: "M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM15 9.5a3 3 0 1 1-6 0 3 3 0 0 1 6 0ZM6 18.6a6 6 0 0 1 12 0",
  logout: "M10 4H5a1 1 0 0 0-1 1v14a1 1 0 0 0 1 1h5m-1-8h12m-4-4 4 4-4 4",
  plus: "M12 5v14M5 12h14",
  collapse: "m15 5-7 7 7 7",
  expand: "m9 5 7 7-7 7",
};

export default function NavigationIcon({ icon }) {
  return (
    <svg className="navigation-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75"
      strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      <path d={paths[icon]} />
    </svg>
  );
}
