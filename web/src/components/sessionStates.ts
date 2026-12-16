export const stateLabels: Record<string, { label: string; style: string }> = {
  draft: { label: "Draft", style: "bg-slate-100 text-slate-700" },
  open: { label: "Open", style: "bg-green-100 text-green-800" },
  ended: { label: "Ended", style: "bg-amber-100 text-amber-800" },
  revealed: { label: "Revealed", style: "bg-indigo-100 text-indigo-800" },
};

export function stateLabel(state: string): { label: string; style: string } {
  return stateLabels[state] ?? { label: state, style: "bg-slate-100 text-slate-700" };
}
