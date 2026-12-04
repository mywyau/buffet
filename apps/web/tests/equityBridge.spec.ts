import { test, expect } from "@playwright/test";
import type { Period, Fact } from "../../../packages/api-client";
import {
  annualBalances,
  borrowingSubtotal,
  cashPool,
  excessFromReserve,
} from "../utils/equityBridge";

function annual(): Period {
  const end = "2024-12-31";
  const amounts = {
    cash: 36000000000,
    securities_current: 20000000000,
    securities_noncurrent: 80000000000,
    short_borrowings: 3000000000,
    commercial_paper: 2000000000,
    current_term_debt: 10000000000,
    noncurrent_term_debt: 68000000000,
  };
  const facts: Record<string, Fact> = {};
  for (const [metric, value] of Object.entries(amounts)) {
    facts[metric] = {
      metric,
      value: String(value),
      unit: "USD",
      end,
      accession: "example",
      tag: metric,
      form: "10-K",
      filed: "2025-02-01",
      available: "2025-02-01T10:00:00Z",
      basis: "accepted",
      hash: "example",
    };
  }
  return { start: "2024-01-01", end, facts, metrics: [], warnings: [] };
}

test("borrowing subtotal uses distinct components from one filing", () => {
  const p = annual();
  expect(borrowingSubtotal([p])?.value).toBe(81000000000);
  delete p.facts.short_borrowings;
  expect(borrowingSubtotal([p])?.value).toBe(80000000000);
  p.warnings.push("Conflicting observations for short_borrowings");
  expect(borrowingSubtotal([p])).toBeNull();
  p.warnings = [];
  p.facts.commercial_paper!.value = "0";
  expect(borrowingSubtotal([p])?.value).toBe(78000000000);
  p.facts.current_term_debt!.accession = "amended";
  expect(borrowingSubtotal([p])).toBeNull();
  delete p.facts.current_term_debt;
  expect(borrowingSubtotal([p])).toBeNull();
});

test("cash uses explicit investment choices and reserve in millions", () => {
  const p = annual();
  const balances = annualBalances([p]);
  const pool = cashPool(balances, [
    "securities_current",
    "securities_noncurrent",
  ])!;
  expect(pool.sources.map((s) => s.metric)).toEqual([
    "cash",
    "securities_current",
    "securities_noncurrent",
  ]);
  expect(excessFromReserve(pool.value, 20000)).toBe(116000000000);
  expect(excessFromReserve(cashPool(balances, [])!.value, 20000)).toBe(
    16000000000,
  );
  expect(excessFromReserve(pool.value, "")).toBeNull();
  expect(excessFromReserve(pool.value, -1)).toBeNull();
  expect(excessFromReserve(pool.value, 150000)).toBe(0);
  expect(excessFromReserve(pool.value, 0)).toBe(136000000000);
  p.facts.securities_current!.unit = "EUR";
  expect(cashPool(annualBalances([p]), ["securities_current"])).toBeNull();
  expect(cashPool(annualBalances([p, p]), [])).toBeNull();
});
