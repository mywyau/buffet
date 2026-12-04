<script setup lang="ts">
import {
  research,
  type Company,
  type Snapshot,
  type Period,
  type Fact,
  type Metric,
  type Job,
} from "../../packages/api-client";
import { fmt, labels, dateLabel, message } from "./utils/display";
const companies = ref<Company[]>([]),
  cik = ref("0000000000"),
  cutoff = ref("2025-03-01");
const snapshot = ref<Snapshot | null>(null),
  error = ref(""),
  busy = ref(true);
const tab = ref<"Overview" | "Statements" | "Valuation" | "Sources">(
    "Overview",
  ),
  tabs = ["Overview", "Statements", "Valuation", "Sources"] as const;
const mode = ref<"operations" | "cash">("operations"),
  statement = ref("Income statement");
const color = useColorMode(),
  sourcesDialog = ref<HTMLDialogElement>(),
  importDialog = ref<HTMLDialogElement>();
const inspect = ref<{
  title: string;
  formula: string;
  facts: Fact[];
  reason?: string;
}>();
const importCIK = ref(""),
  job = ref<Job | null>(null),
  importError = ref(""),
  importing = ref(false);
const latest = computed(() => snapshot.value?.periods[0]);
const company = computed(() => snapshot.value?.company);
const groups: Record<string, string[]> = {
  "Income statement": [
    "revenue",
    "gross_profit",
    "operating_income",
    "net_income",
    "shares_basic_average",
    "shares_diluted_average",
  ],
  "Balance sheet": [
    "assets",
    "liabilities",
    "equity_including_nci",
    "cash",
    "current_assets",
    "current_liabilities",
    "shares_outstanding",
  ],
  "Cash flow": ["operating_cash", "capex"],
};
let version = 0,
  initialTimer: ReturnType<typeof setTimeout> | undefined,
  jobTimer: ReturnType<typeof setTimeout> | undefined;
async function load() {
  const v = ++version;
  error.value = "";
  snapshot.value = null;
  busy.value = true;
  try {
    if (!cutoff.value) throw new Error("Choose a research cutoff.");
    const data = await research.snapshot(
      cik.value,
      cutoff.value + "T23:59:59.999999Z",
    );
    if (v === version) snapshot.value = data;
  } catch (e) {
    if (v === version) error.value = message(e);
  } finally {
    if (v === version) busy.value = false;
  }
}
async function initialize() {
  busy.value = true;
  error.value = "";
  try {
    companies.value = await research.companies();
    if (!companies.value.length) {
      error.value =
        "Waiting for the first import. Check the worker log if this persists.";
      busy.value = false;
      initialTimer = setTimeout(initialize, 3000);
      return;
    }
    await load();
  } catch (e) {
    busy.value = false;
    error.value = message(e);
  }
}
watch([cik, cutoff], load);
onMounted(initialize);
onBeforeUnmount(() => {
  version++;
  clearTimeout(initialTimer);
  clearTimeout(jobTimer);
});
function changeCompany(event: Event) {
  const next = (event.target as HTMLSelectElement).value;
  cik.value = next;
  cutoff.value =
    next === "0000000000"
      ? "2025-03-01"
      : new Date().toISOString().slice(0, 10);
}
function showFacts(
  title: string,
  formula: string,
  facts: Fact[],
  reason?: string,
) {
  inspect.value = { title, formula, facts, reason };
  sourcesDialog.value?.showModal();
}
function showFact(key: string, p = latest.value) {
  const f = p?.facts[key];
  showFacts(
    labels[key] ?? key,
    "Direct mapping of the reported tag and unit.",
    f ? [f] : [],
    f ? undefined : "No eligible mapped fact for this period.",
  );
}
function showMetric(m: Metric, p: Period) {
  showFacts(
    m.label,
    m.formula,
    m.inputs.flatMap((k) => (p.facts[k] ? [p.facts[k]!] : [])),
    m.reason,
  );
}
function openMetric(key: string) {
  const p = latest.value,
    m = p?.metrics.find((x) => x.key === key);
  if (m && p) showMetric(m, p);
}
function filing(f: Fact) {
  return (
    "https://www.sec.gov/Archives/edgar/data/" +
    Number(cik.value) +
    "/" +
    f.accession.replaceAll("-", "") +
    "/" +
    f.accession +
    "-index.htm"
  );
}
async function poll(id: number) {
  try {
    job.value = await research.job(id);
    if (job.value.status === "succeeded") {
      companies.value = await research.companies();
      cik.value = job.value.cik;
      cutoff.value =
        cik.value === "0000000000"
          ? "2025-03-01"
          : new Date().toISOString().slice(0, 10);
      await load();
      importing.value = false;
    } else if (job.value.status === "failed") {
      importing.value = false;
    } else {
      jobTimer = setTimeout(() => poll(id), 1000);
    }
  } catch (e) {
    importError.value = message(e);
    importing.value = false;
  }
}
async function startImport() {
  if (!/^\d{1,10}$/.test(importCIK.value)) {
    importError.value = "Enter a numeric CIK of up to ten digits.";
    return;
  }
  importing.value = true;
  importError.value = "";
  job.value = null;
  try {
    const { id } = await research.enqueue(importCIK.value.padStart(10, "0"));
    await poll(id);
  } catch (e) {
    importError.value = message(e);
    importing.value = false;
  }
}
const ledger = computed(() => {
  const seen = new Map<string, Fact>();
  for (const p of snapshot.value?.periods ?? [])
    for (const f of Object.values(p.facts)) seen.set(f.accession, f);
  return [...seen.values()].sort((a, b) =>
    b.available.localeCompare(a.available),
  );
});
</script>
<template>
  <UApp
    ><div class="terminal">
      <header class="mast">
        <div class="mast-inner">
          <div class="brand">
            <span class="mark" aria-hidden="true">h</span
            ><span>Hypnoshroom <em>Capital</em></span>
          </div>
          <div class="mast-actions">
            <span class="workspace">Private workspace</span
            ><button
              class="quiet"
              @click="
                color.preference = color.value === 'dark' ? 'light' : 'dark'
              "
            >
              {{ color.value === "dark" ? "Light" : "Dark" }} theme
            </button>
          </div>
        </div>
      </header>
      <main>
        <div class="context">
          <div>Workspace <span>/</span> <b>Company research</b></div>
          <UButton
            color="neutral"
            variant="outline"
            @click="importDialog?.showModal()"
            >Import company</UButton
          >
        </div>
        <section class="company-header">
          <div>
            <span class="kicker">COMPANY RESEARCH</span>
            <h1>{{ company?.name ?? "Company workspace" }}</h1>
            <div v-if="company" class="subline">
              <span class="ticker">{{
                company.tickers.join(" / ") || "Unlisted"
              }}</span
              ><span>{{ company.industry }}</span
              ><span
                class="pill"
                :class="{ fixture: company.source === 'fixture' }"
                >{{
                  company.source === "fixture"
                    ? "Synthetic fixture"
                    : "SEC EDGAR"
                }}</span
              >
            </div>
          </div>
          <div class="selectors">
            <label
              >Research company<select :value="cik" @change="changeCompany">
                <option v-for="c in companies" :key="c.cik" :value="c.cik">
                  {{ c.tickers.join("/") || c.cik }} · {{ c.name }}
                </option>
              </select></label
            ><label
              >As of · UTC day end<input v-model="cutoff" type="date"
            /></label>
          </div>
        </section>
        <nav class="tabs" aria-label="Company research views">
          <button
            v-for="t in tabs"
            :key="t"
            :aria-current="tab === t ? 'page' : undefined"
            :class="{ active: tab === t }"
            @click="tab = t"
          >
            {{ t }}
          </button>
        </nav>
        <div v-if="busy" class="empty" role="status">
          Loading financial observations…
        </div>
        <div v-else-if="error" class="empty" role="alert">
          {{ error }}
          <button class="text-link" @click="initialize">Refresh</button>
        </div>
        <template v-else-if="snapshot && company">
          <div v-if="!latest" class="empty">
            No eligible annual statements at this cutoff. Select a later date or
            inspect the import status.
          </div>
          <template v-else>
            <template v-if="tab === 'Overview'">
              <div class="section-head">
                <h2>Financial overview</h2>
                <span>Fiscal year ended {{ dateLabel(latest.end) }}</span>
              </div>
              <div class="kpi-grid">
                <button class="kpi" @click="showFact('revenue')">
                  <span>Annual revenue</span
                  ><strong>{{
                    fmt(
                      latest.facts.revenue
                        ? Number(latest.facts.revenue.value)
                        : null,
                      "USD",
                      true,
                    )
                  }}</strong
                  ><small>Reported sales</small>
                </button>
                <button
                  v-for="key in [
                    'operating_margin',
                    'free_cash_flow',
                    'current_ratio',
                  ]"
                  :key="key"
                  class="kpi"
                  @click="openMetric(key)"
                >
                  <template
                    v-for="m in latest.metrics.filter((x) => x.key === key)"
                    :key="m.key"
                    ><span>{{ m.label }}</span
                    ><strong>{{ fmt(m.value, m.format, true) }}</strong
                    ><small>{{
                      key === "operating_margin"
                        ? "Operating profitability"
                        : key === "free_cash_flow"
                          ? "After capital expenditure"
                          : "Short-term liquidity"
                    }}</small></template
                  >
                </button>
              </div>
              <div class="overview-grid">
                <section class="panel trend">
                  <div class="panel-head">
                    <div>
                      <span class="kicker">FISCAL HISTORY</span>
                      <h2>Operating performance</h2>
                    </div>
                    <select v-model="mode" aria-label="Chart series">
                      <option value="operations">Operations</option>
                      <option value="cash">Cash flow</option>
                    </select>
                  </div>
                  <div class="legend">
                    <span>{{
                      mode === "operations" ? "Revenue" : "Operating cash flow"
                    }}</span
                    ><span>{{
                      mode === "operations"
                        ? "Operating income"
                        : "Free cash flow"
                    }}</span>
                  </div>
                  <TrendChart
                    :periods="snapshot.periods"
                    :mode="mode"
                    :theme="color.value"
                  />
                  <div class="panel-foot">
                    <span>Annual · USD millions</span
                    ><button class="text-link" @click="tab = 'Statements'">
                      View statements
                    </button>
                  </div>
                </section>
                <section class="panel coverage">
                  <span class="kicker">DATA COVERAGE</span>
                  <h2>Snapshot details</h2>
                  <dl>
                    <dt>Source</dt>
                    <dd>
                      {{
                        company.source === "fixture"
                          ? "Synthetic fixture"
                          : "SEC EDGAR"
                      }}
                    </dd>
                    <dt>CIK</dt>
                    <dd>{{ company.cik }}</dd>
                    <dt>Annual periods</dt>
                    <dd>{{ snapshot.periods.length }}</dd>
                    <dt>Available metrics</dt>
                    <dd>
                      {{
                        latest.metrics.filter((m) => m.value !== null).length
                      }}
                      / {{ latest.metrics.length }}
                    </dd>
                    <dt>Latest eligible filing used</dt>
                    <dd>{{ ledger[0] ? dateLabel(ledger[0].filed) : "—" }}</dd>
                  </dl>
                  <button class="text-link" @click="tab = 'Sources'">
                    Inspect source ledger
                  </button>
                </section>
              </div>
              <section class="panel">
                <div class="panel-head">
                  <div>
                    <span class="kicker">FUNDAMENTALS</span>
                    <h2>Ratio analysis</h2>
                  </div>
                  <span class="muted">Annual basis</span>
                </div>
                <div class="scroll">
                  <table>
                    <thead>
                      <tr>
                        <th>Metric</th>
                        <th>Method</th>
                        <th>Result</th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr v-for="m in latest.metrics" :key="m.key">
                        <td>
                          <button
                            class="table-link"
                            @click="showMetric(m, latest)"
                          >
                            {{ m.label }}
                          </button>
                        </td>
                        <td>{{ m.formula }}</td>
                        <td>{{ fmt(m.value, m.format, true) }}</td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </section>
            </template>
            <section v-else-if="tab === 'Statements'" class="panel spaced">
              <div class="panel-head">
                <div>
                  <span class="kicker">REPORTED FINANCIALS</span>
                  <h2>Annual statements</h2>
                </div>
                <select v-model="statement" aria-label="Financial statement">
                  <option v-for="(_, k) in groups" :key="k">{{ k }}</option>
                </select>
              </div>
              <p class="muted">
                Select a value to inspect its original units, reporting period
                and filing. A dash marks unavailable data.
              </p>
              <div class="scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Metric</th>
                      <th v-for="p in snapshot.periods" :key="p.start + p.end">
                        {{ p.end }}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="k in groups[statement]" :key="k">
                      <td>{{ labels[k] }}</td>
                      <td v-for="p in snapshot.periods" :key="p.start + p.end">
                        <button class="table-link" @click="showFact(k, p)">
                          {{
                            fmt(
                              p.facts[k] ? Number(p.facts[k]?.value) : null,
                              p.facts[k]?.unit,
                              true,
                            )
                          }}
                        </button>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
            <section v-else-if="tab === 'Sources'" class="panel spaced">
              <span class="kicker">PROVENANCE</span>
              <h2>Source ledger</h2>
              <p class="muted">
                Filings contributing selected annual facts as of
                {{ dateLabel(cutoff) }}. Acceptance time approximates public
                availability.
              </p>
              <div class="scroll">
                <table>
                  <thead>
                    <tr>
                      <th>Accession</th>
                      <th>Form</th>
                      <th>Filed</th>
                      <th>Available (UTC)</th>
                      <th>Archived facts</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="f in ledger" :key="f.accession">
                      <td>
                        <a
                          v-if="company.source === 'sec'"
                          :href="filing(f)"
                          target="_blank"
                          rel="noreferrer"
                          >{{ f.accession }}</a
                        ><span v-else>{{ f.accession }}</span>
                      </td>
                      <td>{{ f.form }}</td>
                      <td>{{ f.filed }}</td>
                      <td>{{ f.available }}</td>
                      <td>
                        <a :href="'/api/raw/' + f.hash" download
                          >Download JSON</a
                        >
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </section>
            <KeepAlive
              ><ValuationPanel
                v-if="tab === 'Valuation'"
                :key="cik + cutoff"
                :snapshot="snapshot"
                @source="
                  showFacts(
                    'Starting revenue',
                    'Reported annual revenue used by this valuation.',
                    [$event],
                  )
                "
            /></KeepAlive>
            <p v-for="w in latest.warnings" :key="w" class="notice">{{ w }}</p>
          </template></template
        >
      </main>
      <footer>
        <span>Hypnoshroom Capital</span><span>Fundamental equity research</span>
      </footer>
      <dialog ref="sourcesDialog">
        <div class="dialog-head">
          <h2>{{ inspect?.title }}</h2>
          <button @click="sourcesDialog?.close()">Close</button>
        </div>
        <p>{{ inspect?.formula }}</p>
        <p v-if="inspect?.reason" class="notice">{{ inspect.reason }}</p>
        <article v-for="f in inspect?.facts" :key="f.metric" class="evidence">
          <h3>
            {{ labels[f.metric] }} · {{ fmt(Number(f.value), f.unit, true) }}
          </h3>
          <dl>
            <dt>Reported value</dt>
            <dd>{{ f.value }} {{ f.unit }}</dd>
            <dt>Taxonomy tag</dt>
            <dd>{{ f.tag }}</dd>
            <dt>Period</dt>
            <dd>{{ f.start ? f.start + " to " : "" }}{{ f.end }}</dd>
            <dt>Accession</dt>
            <dd>{{ f.accession }} ({{ f.form }})</dd>
            <dt>Filed</dt>
            <dd>{{ f.filed }}</dd>
            <dt>Available</dt>
            <dd>{{ f.available }} · {{ f.basis }}</dd>
          </dl>
          <a :href="'/api/raw/' + f.hash" download>Original response</a>
          <a
            v-if="f.submissionHash"
            :href="'/api/raw/' + f.submissionHash"
            download
            >Submission metadata</a
          >
          <a
            v-if="company?.source === 'sec'"
            :href="filing(f)"
            target="_blank"
            rel="noreferrer"
            >SEC filing</a
          >
        </article>
      </dialog>
      <dialog ref="importDialog">
        <div class="dialog-head">
          <h2>Import company</h2>
          <button @click="importDialog?.close()">Close</button>
        </div>
        <p>
          Import SEC submissions and company facts by CIK. Live imports use the
          worker’s configured SEC contact.
        </p>
        <form @submit.prevent="startImport">
          <label
            >Company CIK<input
              v-model.trim="importCIK"
              inputmode="numeric"
              placeholder="e.g. 0000320193"
              maxlength="10"
              required /></label
          ><UButton type="submit" :disabled="importing">{{
            importing ? "Importing…" : "Start import"
          }}</UButton>
        </form>
        <p v-if="job" role="status">
          Job {{ job.id }} · {{ job.status }}. {{ job.detail }}
        </p>
        <p v-if="importError" class="notice" role="alert">{{ importError }}</p>
      </dialog>
    </div></UApp
  >
</template>
