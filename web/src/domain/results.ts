export function score(n: number): string {
  return n.toFixed(2);
}

export function percent(p: number): string {
  const rounded = Math.round(p);
  if (rounded === 0 && p > 0) return "<1%";
  if (rounded === 100 && p < 100) return ">99%";
  return `${String(rounded)}%`;
}

export interface Verdict {
  kind: "better" | "worse" | "same";
  by: string;
}

// Compared as shown, so the sentence never contradicts the two numbers on screen.
export function verdict(mine: number, reference: number): Verdict {
  const cents = Math.round(reference * 100) - Math.round(mine * 100);
  const by = score(Math.abs(cents) / 100);
  if (cents > 0) return { kind: "better", by };
  if (cents < 0) return { kind: "worse", by };
  return { kind: "same", by };
}

export function rankText(rank: number, ranks: readonly number[]): string {
  const shared = ranks.filter((r) => r === rank).length > 1;
  return `Rank ${String(rank)} of ${String(ranks.length)}${shared ? " (shared)" : ""}`;
}

export function scaleMax(...values: number[]): number {
  return Math.max(1, Math.ceil(Math.max(...values) * 2) / 2);
}
