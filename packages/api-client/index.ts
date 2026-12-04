export interface Company {
  cik: string;
  name: string;
  sic: string;
  industry: string;
  tickers: string[];
  exchanges: string[];
  source: "fixture" | "sec";
}
export interface Fact {
  metric: string;
  tag: string;
  unit: string;
  start?: string;
  end: string;
  form: string;
  accession: string;
  filed: string;
  available: string;
  basis: string;
  value: string;
  hash: string;
  submissionHash?: string;
  fy?: number;
  fp?: string;
}
export interface Metric {
  key: string;
  label: string;
  formula: string;
  inputs: string[];
  format: string;
  value: number | null;
  reason?: string;
}
export interface Period {
  start: string;
  end: string;
  facts: Record<string, Fact>;
  metrics: Metric[];
  warnings: string[];
}
export interface Snapshot {
  company: Company;
  periods: Period[];
  asOf: string;
  applicable: boolean;
}
export interface Assumptions {
  years: number;
  bear: number;
  base: number;
  bull: number;
  margin: number;
  tax: number;
  reinvestment: number;
  wacc: number;
  terminal: number;
  price: number;
  shares: number;
  debt: number;
  excessCash: number;
  otherClaims: number;
}
export interface Forecast {
  year: number;
  revenue: number;
  ebit: number;
  nopat: number;
  reinvestment: number;
  fcff: number;
  pv: number;
}
export interface Scenario {
  name: string;
  growth: number;
  forecast: Forecast[];
  terminalPV: number;
  ev: number;
  equity: number;
  perShare: number;
  safety: number | null;
  upside: number;
}
export interface Result {
  model: string;
  cik: string;
  asOf: string;
  input: Fact;
  assumptions: Assumptions;
  scenarios: Scenario[];
  sensitivity: { wacc: number; terminal: number; perShare: number | null }[];
  impliedGrowth: number | null;
  warnings: string[];
  applicability: string;
  confidence: string;
  completeness: string;
}
export interface Job {
  id: number;
  cik: string;
  provider: string;
  status: string;
  detail: string;
}
async function request<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(
    "/api/" + path,
    body === undefined
      ? {}
      : {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(body),
        },
  );
  if (!res.ok) {
    const message = await res.json().catch(() => null);
    throw new Error(
      message?.error ?? "Research API returned HTTP " + res.status,
    );
  }
  return (await res.json()) as T;
}
const companyPath = (cik: string, suffix: string, asOf: string) =>
  "companies/" +
  encodeURIComponent(cik) +
  suffix +
  "?asOf=" +
  encodeURIComponent(asOf);
export const research = {
  companies: () => request<Company[]>("companies"),
  snapshot: (cik: string, asOf: string) =>
    request<Snapshot>(companyPath(cik, "", asOf)),
  valuation: (cik: string, asOf: string, a: Assumptions) =>
    request<Result>(companyPath(cik, "/valuation", asOf), a),
  enqueue: (cik: string) => request<{ id: number }>("imports", { cik }),
  job: (id: number) => request<Job>("imports/" + id),
};
