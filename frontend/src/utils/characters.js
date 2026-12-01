const ribbons = [
  { ribbon: "lilac", tone: "#7045A6" },
  { ribbon: "mint", tone: "#24694F" },
  { ribbon: "sky", tone: "#235E9F" },
  { ribbon: "butter", tone: "#835500" },
  { ribbon: "blush", tone: "#A63365" },
];

export function characterFor(id) {
  let hash = 2166136261;
  for (const character of id) hash = Math.imul(hash ^ character.codePointAt(0), 16777619);
  const pair = (hash >>> 0) % 30;
  return { animal: pair % 6, ...ribbons[Math.floor(pair / 6)] };
}
