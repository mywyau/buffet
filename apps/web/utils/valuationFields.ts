import type { Assumptions } from "../../../packages/api-client";
type Field = {
  key: keyof Assumptions;
  label: string;
  percent?: boolean;
  group: string;
};
export const fields: Field[] = [
  { key: "bear", label: "Bear growth", percent: true, group: "Forecast" },
  { key: "base", label: "Base growth", percent: true, group: "Forecast" },
  { key: "bull", label: "Bull growth", percent: true, group: "Forecast" },
  { key: "years", label: "Forecast years", group: "Forecast" },
  {
    key: "margin",
    label: "Operating margin",
    percent: true,
    group: "Forecast",
  },
  { key: "tax", label: "Tax rate", percent: true, group: "Forecast" },
  {
    key: "reinvestment",
    label: "Reinvestment / NOPAT",
    percent: true,
    group: "Discounting",
  },
  { key: "wacc", label: "WACC", percent: true, group: "Discounting" },
  {
    key: "terminal",
    label: "Terminal growth",
    percent: true,
    group: "Discounting",
  },
  { key: "price", label: "Market price / share ($)", group: "Equity bridge" },
  { key: "shares", label: "Common-equivalent shares", group: "Equity bridge" },
  { key: "debt", label: "Debt ($)", group: "Equity bridge" },
  { key: "excessCash", label: "Excess cash ($)", group: "Equity bridge" },
  { key: "otherClaims", label: "Other net claims ($)", group: "Equity bridge" },
];
