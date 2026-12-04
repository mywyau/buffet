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
export interface FilingSuggestion {
  field: "margin" | "tax" | "shares" | "bear" | "base" | "bull";
  value: number;
  method: string;
  sources: Fact[];
}
export interface Review {
  model: string;
  financeUnit: string;
  method: string;
  reason: string;
  factors: { name: string; treatment: string; inputs: string[] }[];
}
export interface Snapshot {
  review?: Review;
  basisHash: string;
  suggestions?: FilingSuggestion[];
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
export interface SegmentInputs {
  industrialEV: number;
  industrialCash: number;
  industrialDebt: number;
  financeEquity: number;
  otherClaims: number;
  shares: number;
}
export interface SegmentResult {
  industrialEquity: number;
  combinedEquity: number;
  perShare: number;
}
export interface Origin {
  kind: "manual" | "starting" | "fixture" | "filing" | "worksheet";
  reserveMillions?: number;
  current?: boolean;
  noncurrent?: boolean;
}
export type Origins = Record<keyof Assumptions, Origin>;
export interface SavedValuation {
  name: string;
  priceDate: string;
  snapshot: Snapshot;
  result: Result;
  origins: Record<
    keyof Assumptions,
    Origin & { method: string; sources?: Fact[] }
  >;
}
export interface ValuationEntry {
  id: number;
  name: string;
  createdAt: string;
}
export interface Result {
  previewHash: string;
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
  valuation: (cik: string, asOf: string, a: Assumptions, basisId?: number) =>
    request<Result>(
      companyPath(cik, "/valuation", asOf) +
        (basisId ? "&basisId=" + basisId : ""),
      a,
    ),
  segmentBridge: (cik: string, asOf: string, inputs: SegmentInputs) =>
    request<{ result: SegmentResult }>(
      companyPath(cik, "/segment-bridge", asOf),
      inputs,
    ),
  listValuations: (cik: string) =>
    request<ValuationEntry[]>(
      "companies/" + encodeURIComponent(cik) + "/valuations",
    ),
  savedValuation: (cik: string, id: number) =>
    request<SavedValuation>(
      "companies/" + encodeURIComponent(cik) + "/valuations/" + id,
    ),
  saveValuation: (
    cik: string,
    asOf: string,
    body: {
      name: string;
      priceDate: string;
      basisHash: string;
      previewHash: string;
      assumptions: Assumptions;
      origins: Origins;
    },
    basisId?: number,
  ) =>
    request<ValuationEntry>(
      companyPath(cik, "/valuations", asOf) +
        (basisId ? "&basisId=" + basisId : ""),
      body,
    ),
  enqueue: (cik: string) => request<{ id: number }>("imports", { cik }),
  job: (id: number) => request<Job>("imports/" + id),
};
