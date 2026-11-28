export function codeFrom(typed: string): string {
  const last = typed.trim().split("/").filter(Boolean).pop() ?? "";
  return last.replace(/\s+/g, "").toLowerCase();
}
