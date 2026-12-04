<script setup lang="ts">
import {
  research,
  type Snapshot,
  type Fact,
  type Assumptions,
  type Result,
} from "../../../packages/api-client";
import { fmt, message } from "../utils/display";
const props = defineProps<{ snapshot: Snapshot }>();
const emit = defineEmits<{ source: [Fact] }>();
type Field = {
  key: keyof Assumptions;
  label: string;
  percent?: boolean;
  group: string;
};
const fields: Field[] = [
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
const fixture = props.snapshot.company.source === "fixture";
const input = reactive<Record<keyof Assumptions, string | number>>({
  bear: 1,
  base: 5,
  bull: 9,
  years: 5,
  margin: 18,
  tax: 25,
  reinvestment: 30,
  wacc: 10,
  terminal: 2,
  price: fixture ? 32 : "",
  shares: fixture ? 10000000 : "",
  debt: fixture ? 42000000 : "",
  excessCash: fixture ? 20000000 : "",
  otherClaims: fixture ? 0 : "",
});
const result = ref<Result | null>(null),
  error = ref(""),
  busy = ref(false),
  selected = ref("Base");
const active = computed(() =>
  result.value?.scenarios.find((s) => s.name === selected.value),
);
let revision = 0;
let timer: ReturnType<typeof setTimeout> | undefined;
watch(
  input,
  () => {
    const n = ++revision;
    clearTimeout(timer);
    result.value = null;
    error.value = "";
    busy.value = false;
    if (!props.snapshot.applicable) {
      error.value = "This issuer requires specialist or share-class review.";
      return;
    }
    if (!props.snapshot.periods.length) {
      error.value = "An eligible annual revenue observation is required.";
      return;
    }
    if (fields.some((f) => input[f.key] === "")) {
      error.value =
        "Enter the dated market price, share count and equity bridge to value this company.";
      return;
    }
    const assumptions = {} as Assumptions;
    for (const f of fields)
      assumptions[f.key] = Number(input[f.key]) / (f.percent ? 100 : 1);
    busy.value = true;
    timer = setTimeout(async () => {
      try {
        const v = await research.valuation(
          props.snapshot.company.cik,
          props.snapshot.asOf,
          assumptions,
        );
        if (n === revision) result.value = v;
      } catch (e) {
        if (n === revision) error.value = message(e);
      } finally {
        if (n === revision) busy.value = false;
      }
    }, 230);
  },
  { immediate: true, deep: true },
);
onBeforeUnmount(() => {
  revision++;
  clearTimeout(timer);
});
</script>
<template>
  <section class="model-layout">
    <div class="panel assumptions">
      <div class="panel-head">
        <div>
          <span class="kicker">MODEL INPUTS</span>
          <h2>Assumptions</h2>
        </div>
      </div>
      <p class="muted">
        Nominal USD at the selected cutoff.
        {{
          fixture
            ? "Bridge and price are synthetic examples."
            : "Supply dated evidence for the equity bridge."
        }}
        Forecast rates are editable analyst hypotheses.
      </p>
      <fieldset
        v-for="group in ['Forecast', 'Discounting', 'Equity bridge']"
        :key="group"
      >
        <legend>{{ group }}</legend>
        <div class="input-grid">
          <label
            v-for="f in fields.filter((x) => x.group === group)"
            :key="f.key"
            >{{ f.label }}{{ f.percent ? " (%)" : ""
            }}<input
              v-model="input[f.key]"
              type="number"
              step="any"
              :aria-label="f.label"
          /></label>
        </div>
      </fieldset>
    </div>
    <div class="model-results">
      <section class="panel">
        <div class="panel-head">
          <div>
            <span class="kicker">INTRINSIC VALUE</span>
            <h2>Discounted cash flow</h2>
          </div>
          <span class="pill">FCFF v1.0</span>
        </div>
        <p v-if="busy" role="status">Calculating scenarios…</p>
        <p v-if="error" class="notice" role="status">{{ error }}</p>
        <template v-if="result"
          ><div class="scenario-grid">
            <button
              v-for="s in result.scenarios"
              :key="s.name"
              :class="['scenario', { selected: s.name === selected }]"
              @click="selected = s.name"
            >
              <span>{{ s.name }} case</span
              ><strong>{{ fmt(s.perShare) }}</strong
              ><small>{{ fmt(s.growth, "percent") }} growth</small>
            </button>
          </div>
          <div v-if="active" class="bridge">
            <p>
              <span>Enterprise value</span
              ><b>{{ fmt(active.ev, "USD", true) }}</b>
            </p>
            <p>
              <span>Equity value</span
              ><b>{{ fmt(active.equity, "USD", true) }}</b>
            </p>
            <p>
              <span>Analyst market price</span
              ><b>{{ fmt(result.assumptions.price) }}</b>
            </p>
            <p>
              <span>Implied upside</span
              ><b>{{ fmt(active.upside, "percent") }}</b>
            </p>
            <p>
              <span>Margin of safety</span
              ><b>{{ fmt(active.safety, "percent") }}</b>
            </p>
            <p>
              <span>Price-implied annual growth</span
              ><b>{{ fmt(result.impliedGrowth, "percent") }}</b>
            </p>
          </div>
          <button class="text-link" @click="emit('source', result.input)">
            Inspect starting revenue
          </button>
        </template>
      </section>
      <section v-if="active && result" class="panel">
        <div class="panel-head">
          <h2>{{ selected }} forecast</h2>
          <span class="muted">USD millions</span>
        </div>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>Year</th>
                <th>Revenue</th>
                <th>NOPAT</th>
                <th>Reinvested</th>
                <th>FCFF</th>
                <th>PV</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="y in active.forecast" :key="y.year">
                <td>{{ y.year }}</td>
                <td
                  v-for="(v, index) in [
                    y.revenue,
                    y.nopat,
                    y.reinvestment,
                    y.fcff,
                    y.pv,
                  ]"
                  :key="index"
                >
                  {{ (v / 1e6).toFixed(2) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="muted">
          Discounted terminal value {{ fmt(active.terminalPV, "USD", true) }}.
          End-of-year cash flows are discounted at
          {{ fmt(result.assumptions.wacc, "percent") }}.
        </p>
      </section>
      <section v-if="result" class="panel">
        <div class="panel-head">
          <h2>Base-case sensitivity</h2>
          <small>Value per share</small>
        </div>
        <div class="scroll">
          <table>
            <thead>
              <tr>
                <th>WACC / terminal g</th>
                <th
                  v-for="c in result.sensitivity.slice(0, 3)"
                  :key="c.terminal"
                >
                  {{ fmt(c.terminal, "percent") }}
                </th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="i in [0, 3, 6]" :key="i">
                <td>{{ fmt(result.sensitivity[i]?.wacc, "percent") }}</td>
                <td
                  v-for="c in result.sensitivity.slice(i, i + 3)"
                  :key="c.terminal"
                >
                  {{ fmt(c.perShare) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
      <section class="panel">
        <h2>Calculation notes</h2>
        <p>
          Revenue grows at the selected scenario rate. Operating profit equals
          revenue times the assumed margin. After-tax operating profit less net
          reinvestment gives FCFF.
        </p>
        <p>
          Enterprise value adds discounted forecast cash flows and a perpetuity
          growing at the terminal rate. Add excess cash, subtract debt and other
          net claims, then divide by common-equivalent shares.
        </p>
        <p>
          Margin of safety divides the value–price difference by intrinsic
          value. Upside divides the difference by price. Reverse DCF solves for
          constant growth between −50% and +50% at the entered price.
        </p>
        <template v-if="result"
          ><p>{{ result.confidence }}. {{ result.completeness }}.</p>
          <ul>
            <li v-for="w in result.warnings" :key="w">{{ w }}</li>
          </ul></template
        >
      </section>
    </div>
  </section>
</template>
