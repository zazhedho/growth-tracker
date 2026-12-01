export function milestoneBands(milestones) {
  return [...new Map(milestones.map((item) => [item.age_from, `${item.age_from}–${item.age_until} bulan`])).entries()];
}

export function defaultBand(milestones, months) {
  return milestoneBands(milestones).findLast(([start]) => start <= months)?.[0] ?? 0;
}
