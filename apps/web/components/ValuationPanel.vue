<script setup lang="ts">
import {
  research,
  type Snapshot,
  type Origin,
  type Origins,
  type SavedValuation,
  type ValuationEntry,
  type Fact,
  type FilingSuggestion,
  type Assumptions,
  type Result,
} from "../../../packages/api-client";
import { fmt, message } from "../utils/display";
import { fields } from "../utils/valuationFields";
const props = defineProps<{
  snapshot: Snapshot;
  seed?: SavedValuation;
  basisId?: number;
}>();
const emit = defineEmits<{
  calculated: [result: Result | null, priceDate: string];
  saved: [entry: ValuationEntry];
  source: [title: string, method: string, facts: Fact[]];
}>();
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
const origins = reactive({} as Origins);
const pristine = new Set<keyof Assumptions>();
for (const f of fields) {
  const note = props.seed?.origins[f.key];
  origins[f.key] = note
    ? {
        kind: note.kind,
        reserveMillions: note.reserveMillions,
        current: note.current,
        noncurrent: note.noncurrent,
      }
    : {
        kind:
          f.group === "Equity bridge"
            ? fixture
              ? "fixture"
              : "manual"
            : "starting",
      };
  if (props.seed) {
    const n = props.seed.result.assumptions[f.key];
    input[f.key] = f.percent ? n * 100 : n;
    pristine.add(f.key);
  }
}
const priceDate = ref(
  props.seed?.priceDate ?? (fixture ? props.snapshot.asOf.slice(0, 10) : ""),
);
const saveName = ref(""),
  saving = ref(false),
  saveMessage = ref("");
function setInput(
  key: keyof Assumptions,
  value: number | string,
  origin: Origin,
) {
  input[key] = value;
  origins[key] = origin;
  pristine.delete(key);
  saveMessage.value = "";
}
async function save() {
  if (!result.value || saving.value) return;
  saving.value = true;
  saveMessage.value = "";
  try {
    const entry = await research.saveValuation(
      props.snapshot.company.cik,
      props.snapshot.asOf,
      {
        name: saveName.value.trim(),
        priceDate: priceDate.value,
        basisHash: props.snapshot.basisHash,
        previewHash: result.value.previewHash,
        assumptions: result.value.assumptions,
        origins,
      },
      props.basisId,
    );
    saveMessage.value = "Saved " + entry.name;
    saveName.value = "";
    emit("saved", entry);
  } catch (e) {
    saveMessage.value = message(e);
  } finally {
    saving.value = false;
  }
}
const suggestions = computed(() => props.snapshot.suggestions ?? []);
function fieldName(s: FilingSuggestion) {
  return fields.find((f) => f.key === s.field)?.label ?? s.field;
}
function applyReported() {
  for (const s of suggestions.value) {
    setInput(
      s.field,
      s.field === "shares" ? s.value : Number((s.value * 100).toFixed(6)),
      { kind: "filing" },
    );
  }
}
const result = ref<Result | null>(null),
  error = ref(""),
  busy = ref(false),
  selected = ref("Base");
watch([result, priceDate], ([r, d]) => emit("calculated", r, d), {
  immediate: true,
});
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
    const missing = fields.filter((f) => input[f.key] === "");
    if (missing.length) {
      error.value =
        "Still needed: " + missing.map((f) => f.label).join(", ") + ".";
      return;
    }
    const assumptions = {} as Assumptions;
    for (const f of fields)
      assumptions[f.key] =
        props.seed && pristine.has(f.key)
          ? props.seed.result.assumptions[f.key]
          : Number(input[f.key]) / (f.percent ? 100 : 1);
    busy.value = true;
    timer = setTimeout(async () => {
      try {
        const v = await research.valuation(
          props.snapshot.company.cik,
          props.snapshot.asOf,
          assumptions,
          props.basisId,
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
      <p>
        <strong>{{ snapshot.company.name }}</strong> ·
        {{ snapshot.company.tickers.join(" / ") }} · as of
        {{ snapshot.asOf.slice(0, 10) }}
      </p>
      <details open class="filing-inputs">
        <summary>Start from this company's filings</summary>
        <template v-if="suggestions.length">
          <p>
            These are historical starting points. Click a value to inspect its
            source before applying it to the forecast.
          </p>
          <div v-for="s in suggestions" :key="s.field" class="filing-row">
            <span>{{ fieldName(s) }}</span>
            <button
              type="button"
              class="text-link"
              @click="emit('source', fieldName(s), s.method, s.sources)"
            >
              {{
                s.field === "shares"
                  ? fmt(s.value, "shares")
                  : fmt(s.value, "percent")
              }}
            </button>
          </div>
          <button type="button" class="table-link" @click="applyReported">
            Apply these {{ suggestions.length }} inputs
          </button>
          <p>Applying replaces the listed inputs only.</p>
        </template>
        <p v-else>
          No eligible filing suggestions are available at this cutoff.
        </p>
      </details>
      <details class="filing-inputs">
        <summary>How do I choose the other inputs?</summary>
        <p>
          <strong>Growth and years.</strong> Imagine sales under a weak,
          ordinary and strong outcome. Choose how long the business can sustain
          those rates before it matures.
        </p>
        <p>
          <strong>Operating margin and tax.</strong> Margin is how much
          operating profit remains from each dollar of sales. Check several
          normal years. Tax is the share of profit paid in taxes.
        </p>
        <p>
          <strong>Reinvestment.</strong> Estimate how much after-tax operating
          profit the business needs to put back into equipment, facilities and
          working capital to support that growth.
        </p>
        <p>
          <strong>WACC and terminal growth.</strong> WACC is the return
          shareholders and lenders together require. A higher rate reduces what
          future cash is worth today. Terminal growth is the sustainable yearly
          pace after the forecast. Keep it below WACC.
        </p>
        <p>
          <strong>Price and shares.</strong> Use a share price observed on the
          cutoff date and a share count on the same split basis. Check for share
          issues or buybacks since the filing.
        </p>
        <p>
          <strong>Debt, excess cash and other claims.</strong> Check the latest
          balance sheet and notes. Include short- and long-term borrowing once.
          Subtract the cash needed to run the business from available cash and
          eligible investments. Other claims can include preferred stock or
          minority interests. Enter zero only after checking.
        </p>
      </details>
      <fieldset
        v-for="group in ['Forecast', 'Discounting', 'Equity bridge']"
        :key="group"
      >
        <legend>{{ group }}</legend>
        <EquityBridgeHelper
          v-if="group === 'Equity bridge' && snapshot.applicable"
          :snapshot="snapshot"
          :saved-cash="seed?.origins.excessCash"
          @apply="setInput"
          @source="
            (title, method, facts) => emit('source', title, method, facts)
          "
        />
        <div class="input-grid">
          <label
            v-for="f in fields.filter((x) => x.group === group)"
            :key="f.key"
            >{{ f.label }}{{ f.percent ? " (%)" : ""
            }}<input
              :value="input[f.key]"
              @input="
                setInput(f.key, ($event.target as HTMLInputElement).value, {
                  kind: 'manual',
                })
              "
              type="number"
              step="any"
              :aria-label="f.label"
          /></label>
        </div>
        <label v-if="group === 'Equity bridge'"
          >Market price date
          <input
            v-model="priceDate"
            type="date"
            :max="snapshot.asOf.slice(0, 10)"
          />
        </label>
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
          <button
            class="text-link"
            @click="
              emit(
                'source',
                'Starting revenue',
                'Reported annual revenue used by this valuation.',
                [result.input],
              )
            "
          >
            Inspect starting revenue
          </button>
        </template>
      </section>
      <form v-if="result" class="panel" @submit.prevent="save">
        <h2>Save valuation</h2>
        <label
          >Valuation name<input
            v-model="saveName"
            required
            maxlength="100"
            placeholder="e.g. After annual results"
        /></label>
        <p
          v-if="!priceDate || priceDate > snapshot.asOf.slice(0, 10)"
          class="notice"
        >
          Enter the date of your market price in Equity bridge. It must be on or
          before the valuation cutoff.
        </p>
        <button
          class="table-link"
          :disabled="
            saving ||
            !saveName.trim() ||
            !priceDate ||
            priceDate > snapshot.asOf.slice(0, 10)
          "
        >
          {{ saving ? "Saving…" : "Save valuation" }}
        </button>
        <p v-if="saveMessage" role="status">{{ saveMessage }}</p>
      </form>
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
