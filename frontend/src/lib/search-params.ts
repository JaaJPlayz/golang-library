export type SearchParams = Record<string, string | string[] | undefined>;

export function readString(
  value: string | string[] | undefined,
  fallback = "",
): string {
  if (typeof value === "string") {
    return value;
  }
  if (Array.isArray(value)) {
    return value[0] ?? fallback;
  }
  return fallback;
}

export function readPage(value: string | string[] | undefined): number {
  const raw = readString(value, "1");
  const parsed = Number.parseInt(raw, 10);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : 1;
}
