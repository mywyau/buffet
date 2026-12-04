<script setup lang="ts">
import {
  research,
  type SegmentInputs,
  type SegmentResult,
  type Snapshot,
} from "../../../packages/api-client";
import { fmt, message } from "../utils/display";
const props = defineProps<{ snapshot: Snapshot }>();
const finance = props.snapshot.review?.financeUnit ?? "the finance subsidiary";
const fields: { key: keyof SegmentInputs; label: string }[] = [
  { key: "industrialEV", label: "Value of operations excluding " + finance },
  { key: "industrialCash", label: "Excess cash outside " + finance },
  { key: "industrialDebt", label: "Debt outside " + finance },
  { key: "financeEquity", label: "Estimated equity value of " + finance },
  { key: "otherClaims", label: "Other net claims outside both estimates" },
  { key: "shares", label: "Common-equivalent shares (millions)" },
];
const input = reactive<Partial<Record<keyof SegmentInputs, string | number>>>(
  {},
);
const result = ref<SegmentResult | null>(null),
  error = ref(""),
  busy = ref(false);
const ready = computed(() =>
  fields.every(
    (f) =>
      input[f.key] !== undefined &&
      input[f.key] !== "" &&
      Number.isFinite(Number(input[f.key])),
  ),
);
let revision = 0;
watch(
  input,
  () => {
    revision++;
    result.value = null;
    error.value = "";
    busy.value = false;
  },
  { flush: "sync" },
);
async function calculate() {
  if (!ready.value || busy.value) return;
  const current = ++revision;
  busy.value = true;
  error.value = "";
  try {
    const values = {} as SegmentInputs;
    for (const f of fields) values[f.key] = Number(input[f.key]) * 1e6;
    const response = await research.segmentBridge(
      props.snapshot.company.cik,
      props.snapshot.asOf,
      values,
    );
    if (current === revision) result.value = response.result;
  } catch (e) {
    if (current === revision) error.value = message(e);
  } finally {
    if (current === revision) busy.value = false;
  }
}
</script>
<template>
  <details class="filing-inputs">
    <summary>Combine your segment estimates</summary>
    <p>
      Enter your own estimates as of {{ snapshot.asOf.slice(0, 10) }} in USD
      millions. Use the value of the industrial operations before debt and the
      value of the lender after its debts. Check pensions, leases and
      share-class rights before including any other adjustment.
    </p>
    <form @submit.prevent="calculate">
      <div class="input-grid">
        <label v-for="f in fields" :key="f.key"
          >{{ f.label
          }}<input type="number" v-model="input[f.key]" required step="any"
        /></label>
      </div>
      <button type="submit" class="table-link" :disabled="!ready || busy">
        {{ busy ? "Calculating…" : "Calculate segment bridge" }}
      </button>
    </form>
    <p v-if="error" role="alert">{{ error }}</p>
    <div v-if="result" role="status">
      <p>
        Industrial equity (operations + excess cash − debt):
        {{ fmt(result.industrialEquity) }}.
      </p>
      <p>
        Combined equity (industrial equity + {{ finance }} equity − other net
        claims): {{ fmt(result.combinedEquity) }}.
      </p>
      <p>
        <strong
          >Implied value per common-equivalent share:
          {{ fmt(result.perShare) }}</strong
        >
      </p>
    </div>
    <p>
      This worksheet combines independently estimated segment values. Inputs are
      temporary and have to be supplied from your own analysis.
    </p>
  </details>
</template>
