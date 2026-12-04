import type { Fact, Period } from "../../../packages/api-client";

export function annualBalances(periods: Period[]) {
  const period = periods[0];
  if (!period || periods[1]?.end === period.end) return {};
  return Object.fromEntries(
    Object.entries(period.facts).filter(
      ([, f]) =>
        !f.start &&
        f.end === period.end &&
        f.unit === "USD" &&
        !!f.accession &&
        f.value.trim() !== "" &&
        Number.isFinite(Number(f.value)) &&
        Number(f.value) >= 0,
    ),
  ) as Record<string, Fact | undefined>;
}

function subtotal(facts: (Fact | undefined)[]) {
  const sources = facts.filter((f): f is Fact => !!f);
  if (
    sources.length !== facts.length ||
    !sources.length ||
    sources.some(
      (f) => f.accession !== sources[0]!.accession || f.end !== sources[0]!.end,
    )
  )
    return null;
  const value = sources.reduce((sum, f) => sum + Number(f.value), 0);
  return Number.isFinite(value) && value <= 1e20 ? { value, sources } : null;
}

export function borrowingSubtotal(periods: Period[]) {
  const balances = annualBalances(periods);
  const p = periods[0];
  // Commercial paper can already be included in short-term borrowings.
  // Fall back only when the broader tag is absent rather than disputed or invalid.
  const useBroad =
    p?.facts.short_borrowings ||
    p?.warnings?.includes("Conflicting observations for short_borrowings");
  return subtotal([
    useBroad ? balances.short_borrowings : balances.commercial_paper,
    balances.current_term_debt,
    balances.noncurrent_term_debt,
  ]);
}

export function cashPool(
  balances: Record<string, Fact | undefined>,
  securities: string[],
) {
  return subtotal([balances.cash, ...securities.map((key) => balances[key])]);
}

export function excessFromReserve(
  pool: number,
  reserveMillions: number | string,
) {
  if (String(reserveMillions).trim() === "") return null;
  const reserve = Number(reserveMillions) * 1e6;
  if (!Number.isFinite(reserve) || reserve < 0) return null;
  return Math.max(0, pool - reserve);
}
