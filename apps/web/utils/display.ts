export const labels: Record<string, string> = {
  revenue: "Revenue",
  tax_expense: "Income tax expense",
  pretax_income: "Pretax income from continuing operations",
  commercial_paper: "Commercial paper",
  short_borrowings: "Short-term borrowings",
  current_term_debt: "Current portion of long-term debt",
  noncurrent_term_debt: "Noncurrent long-term debt",
  securities_current: "Current marketable securities",
  securities_noncurrent: "Noncurrent marketable securities",
  gross_profit: "Gross profit",
  operating_income: "Operating income",
  net_income: "Net income",
  operating_cash: "Operating cash flow",
  capex: "Capital expenditure",
  assets: "Total assets",
  liabilities: "Total liabilities",
  equity_including_nci: "Equity including noncontrolling interests",
  current_assets: "Current assets",
  current_liabilities: "Current liabilities",
  cash: "Cash and equivalents",
  shares_outstanding: "Reported shares outstanding",
  shares_basic_average: "Weighted-average basic shares",
  shares_diluted_average: "Weighted-average diluted shares",
};
export function fmt(
  n: number | null | undefined,
  kind = "USD",
  compact = false,
): string {
  if (n == null || !Number.isFinite(n)) return "—";
  if (kind === "multiple") return n.toFixed(2) + "×";
  const style =
    kind === "percent" ? "percent" : kind === "USD" ? "currency" : "decimal";
  return new Intl.NumberFormat("en-US", {
    style,
    currency: "USD",
    notation: compact ? "compact" : "standard",
    minimumFractionDigits: kind === "percent" ? 1 : 0,
    maximumFractionDigits: kind === "percent" || compact ? 1 : 2,
  }).format(n);
}
export const dateLabel = (s: string) =>
  new Date(s.slice(0, 10) + "T12:00:00Z").toLocaleDateString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  });
export const message = (e: unknown) =>
  e instanceof Error ? e.message : String(e);
