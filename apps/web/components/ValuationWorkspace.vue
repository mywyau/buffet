<script setup lang="ts">
import {
  research,
  type Snapshot,
  type Fact,
  type Result,
  type SavedValuation,
  type ValuationEntry,
} from "../../../packages/api-client";
import { fields } from "../utils/valuationFields";
import { fmt, message } from "../utils/display";
const props = defineProps<{ snapshot: Snapshot }>();
const emit = defineEmits<{
  source: [title: string, method: string, facts: Fact[]];
}>();
const entries = ref<ValuationEntry[]>([]),
  selection = ref(""),
  archive = ref<SavedValuation | null>(null);
const working = ref<Result | null>(null),
  quoteDate = ref(""),
  copy = ref(false),
  error = ref(""),
  loading = ref(false);
const compareId = ref(""),
  comparator = ref<SavedValuation | null>(null),
  compareError = ref("");
watch(compareId, async (id, _, onCleanup) => {
  let active = true;
  onCleanup(() => {
    active = false;
  });
  comparator.value = null;
  compareError.value = "";
  if (!id) return;
  try {
    const doc = await research.savedValuation(
      props.snapshot.company.cik,
      Number(id),
    );
    if (active) comparator.value = doc;
  } catch (e) {
    if (active) compareError.value = message(e);
  }
});
const comparison = computed(() =>
  compareId.value ? comparator.value?.result : working.value,
);
let revision = 0;
onMounted(async () => {
  try {
    const rows = await research.listValuations(props.snapshot.company.cik);
    const existing = new Set(entries.value.map((x) => x.id));
    entries.value.push(...rows.filter((x) => !existing.has(x.id)));
  } catch (e) {
    error.value = message(e);
  }
});
async function open(id: string) {
  const request = ++revision;
  compareId.value = "";
  selection.value = id;
  archive.value = null;
  copy.value = false;
  error.value = "";
  loading.value = !!id;
  if (!id) return;
  try {
    const doc = await research.savedValuation(
      props.snapshot.company.cik,
      Number(id),
    );
    if (request === revision) archive.value = doc;
  } catch (e) {
    if (request === revision) error.value = message(e);
  } finally {
    if (request === revision) loading.value = false;
  }
}
function saved(entry: ValuationEntry) {
  entries.value.unshift(entry);
  // Keep an edited copy and its comparison in place until the reader chooses another record.
  if (!archive.value) void open(String(entry.id));
}
function changeBasis(useCopy: boolean) {
  compareId.value = "";
  working.value = null;
  copy.value = useCopy;
}
function calculated(r: Result | null, date: string) {
  working.value = r;
  quoteDate.value = date;
}
const basis = computed(() =>
  copy.value && archive.value ? archive.value.snapshot : props.snapshot,
);
const money = (n: number) =>
  n.toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
function assumption(n: number, field: (typeof fields)[number]) {
  if (field.percent)
    return (
      (n * 100).toLocaleString("en-US", { maximumFractionDigits: 8 }) + "%"
    );
  return field.key === "price"
    ? money(n)
    : n.toLocaleString("en-US", { maximumFractionDigits: 8 });
}
</script>
<template>
  <section v-if="snapshot.review" class="panel">
    <h2>{{ snapshot.company.name }} · {{ snapshot.review.method }}</h2>
    <p>{{ snapshot.review.reason }}</p>
    <p>
      Segment valuation requires the following inputs. The consolidated
      financial statements are available in Statements.
    </p>
    <section v-for="f in snapshot.review.factors" :key="f.name">
      <h3>{{ f.name }}</h3>
      <p>{{ f.treatment }}</p>
      <p>Check the filing for {{ f.inputs.join(", ").toLowerCase() }}.</p>
    </section>
    <button
      v-if="snapshot.periods[0]?.facts.revenue"
      type="button"
      class="text-link"
      @click="
        emit(
          'source',
          'Annual filing',
          'Review the segment, debt, pensions and equity notes in this filing.',
          [snapshot.periods[0].facts.revenue],
        )
      "
    >
      Inspect the annual filing
    </button>
    <SegmentBridge
      v-if="snapshot.review.model === 'industrial-finance'"
      :snapshot="snapshot"
    />
  </section>
  <section class="panel valuation-archive">
    <h2>Saved valuations</h2>
    <label v-if="entries.length"
      >Open saved valuation
      <select
        :value="selection"
        @change="open(($event.target as HTMLSelectElement).value)"
      >
        <option value="">Select a valuation</option>
        <option v-for="row in entries" :key="row.id" :value="String(row.id)">
          {{ row.name }} · {{ row.createdAt.slice(0, 10) }}
        </option>
      </select>
    </label>
    <p v-else-if="!error">Saved valuations for this company appear here.</p>
    <p v-if="loading" role="status">Opening saved valuation…</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <template v-if="archive">
      <h3>{{ archive.name }}</h3>
      <p>
        Saved cutoff {{ archive.result.asOf.slice(0, 10) }} ·
        {{ archive.result.model }} · quote dated {{ archive.priceDate }}.
      </p>
      <button
        type="button"
        class="text-link"
        @click="
          emit(
            'source',
            'Saved starting revenue',
            'Annual revenue used for the saved calculation.',
            [archive.result.input],
          )
        "
      >
        Inspect saved starting revenue
      </button>
      <template v-if="snapshot.applicable">
        <p v-if="copy">
          Editing a copy using the saved filings. Save with a new name to keep
          this version.
        </p>
        <p v-else>
          Compare the saved figures with the working valuation below, or edit a
          copy using the original filings.
        </p>
        <button type="button" class="table-link" @click="changeBasis(!copy)">
          {{
            copy
              ? "Return to current filings"
              : "Edit a copy using saved filings"
          }}
        </button>
      </template>
      <label v-if="entries.length > 1"
        >Compare with
        <select v-model="compareId">
          <option value="">Working valuation</option>
          <option
            v-for="entry in entries.filter((x) => String(x.id) !== selection)"
            :key="entry.id"
            :value="String(entry.id)"
          >
            {{ entry.name }}
          </option>
        </select>
      </label>
      <p v-if="compareError" role="alert">{{ compareError }}</p>
      <div class="scroll">
        <table aria-label="Valuation comparison">
          <thead>
            <tr>
              <th>Value per share</th>
              <th>Saved</th>
              <th>
                {{
                  compareId
                    ? (comparator?.name ?? "Selected valuation")
                    : "Working"
                }}
              </th>
              <th>Change per share</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in archive.result.scenarios" :key="s.name">
              <th>{{ s.name }}</th>
              <td>{{ money(s.perShare) }}</td>
              <template
                v-for="current in [
                  comparison?.scenarios.find((x) => x.name === s.name),
                ]"
                :key="s.name"
              >
                <td>{{ current ? money(current.perShare) : "—" }}</td>
                <td>
                  {{ current ? money(current.perShare - s.perShare) : "—" }}
                </td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
      <details open>
        <summary>Compare assumptions and inspect saved sources</summary>
        <div class="scroll">
          <table aria-label="Assumption comparison">
            <thead>
              <tr>
                <th>Input</th>
                <th>Saved</th>
                <th>
                  {{
                    compareId
                      ? (comparator?.name ?? "Selected valuation")
                      : "Working"
                  }}
                </th>
                <th>Saved origin</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <th>Valuation cutoff</th>
                <td>{{ archive.result.asOf.slice(0, 10) }}</td>
                <td>
                  {{
                    compareId
                      ? (comparison?.asOf.slice(0, 10) ?? "—")
                      : basis.asOf.slice(0, 10)
                  }}
                </td>
                <td>Analyst</td>
              </tr>
              <tr>
                <th>Price date</th>
                <td>{{ archive.priceDate }}</td>
                <td>
                  {{
                    compareId
                      ? (comparator?.priceDate ?? "—")
                      : quoteDate || "—"
                  }}
                </td>
                <td>Analyst or fixture</td>
              </tr>
              <tr>
                <th>Starting revenue</th>
                <td>
                  {{ fmt(Number(archive.result.input.value)) }} ·
                  {{ archive.result.input.end }}
                </td>
                <td>
                  {{
                    comparison
                      ? fmt(Number(comparison.input.value)) +
                        " · " +
                        comparison.input.end
                      : "—"
                  }}
                </td>
                <td>Annual filing</td>
              </tr>
              <tr
                v-for="f in fields"
                :key="f.key"
                :class="{
                  'changed-input':
                    comparison &&
                    comparison.assumptions[f.key] !==
                      archive.result.assumptions[f.key],
                }"
              >
                <th>
                  {{ f.label
                  }}<small
                    v-if="
                      comparison &&
                      comparison.assumptions[f.key] !==
                        archive.result.assumptions[f.key]
                    "
                  >
                    · changed</small
                  >
                </th>
                <td>{{ assumption(archive.result.assumptions[f.key], f) }}</td>
                <td>
                  {{
                    comparison
                      ? assumption(comparison.assumptions[f.key], f)
                      : "—"
                  }}
                </td>
                <td>
                  <button
                    v-if="archive.origins[f.key].sources?.length"
                    type="button"
                    class="text-link"
                    @click="
                      emit(
                        'source',
                        f.label,
                        archive.origins[f.key].method,
                        archive.origins[f.key].sources ?? [],
                      )
                    "
                  >
                    {{ archive.origins[f.key].method }}</button
                  ><span v-else>{{ archive.origins[f.key].method }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </details>
    </template>
  </section>
  <ValuationPanel
    v-if="!snapshot.review && basis.periods.length"
    :key="copy ? selection : 'live'"
    :snapshot="basis"
    :seed="copy && archive ? archive : undefined"
    :basis-id="copy ? Number(selection) : undefined"
    @source="(title, method, facts) => emit('source', title, method, facts)"
    @saved="saved"
    @calculated="calculated"
  />
</template>
