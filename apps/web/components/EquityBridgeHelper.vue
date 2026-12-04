<script setup lang="ts">
import type { Fact, Snapshot, Origin } from "../../../packages/api-client";
import {
  annualBalances,
  borrowingSubtotal,
  cashPool,
  excessFromReserve,
} from "../utils/equityBridge";
import { fmt, labels } from "../utils/display";
const props = defineProps<{ snapshot: Snapshot; savedCash?: Origin }>();
const emit = defineEmits<{
  apply: [
    field: "shares" | "debt" | "excessCash" | "otherClaims",
    value: number,
    origin: Origin,
  ];
  source: [title: string, method: string, facts: Fact[]];
}>();
const shares = computed(() =>
  props.snapshot.suggestions?.find((s) => s.field === "shares"),
);
const balances = computed(() => annualBalances(props.snapshot.periods));
const reported = computed(() =>
  [
    "short_borrowings",
    "commercial_paper",
    "current_term_debt",
    "noncurrent_term_debt",
    "cash",
    "securities_current",
    "securities_noncurrent",
  ].flatMap((k) => (balances.value[k] ? [balances.value[k]!] : [])),
);
const debt = computed(() => borrowingSubtotal(props.snapshot.periods));
const securities = ref<string[]>([
  ...(props.savedCash?.current ? ["securities_current"] : []),
  ...(props.savedCash?.noncurrent ? ["securities_noncurrent"] : []),
]);
const reserve = ref<number | string>(props.savedCash?.reserveMillions ?? "");
const pool = computed(() => cashPool(balances.value, securities.value));
const excess = computed(() =>
  pool.value ? excessFromReserve(pool.value.value, reserve.value) : null,
);
const debtMethod =
  "Add short-term borrowings (or separately disclosed commercial paper), current term debt and noncurrent term debt from one annual filing. Check for other borrowing and lease obligations.";
</script>
<template>
  <details open class="filing-inputs">
    <summary>Fill from the balance sheet</summary>
    <p>
      The bridge turns the value of the business into a value per share. Each
      “Use” button updates one field below. You can edit it afterwards.
    </p>
    <template v-if="shares">
      <p>
        <strong>Shares.</strong> {{ fmt(shares.value, "shares") }} reported on
        {{ shares.sources[0]?.end }}.
        <button
          type="button"
          class="text-link"
          @click="
            emit('source', 'Reported shares', shares.method, shares.sources)
          "
        >
          Inspect shares
        </button>
      </p>
      <button
        type="button"
        class="table-link"
        @click="emit('apply', 'shares', shares.value, { kind: 'filing' })"
      >
        Use reported shares
      </button>
    </template>
    <p v-else>
      <strong>Shares.</strong> Enter the share count manually. Check its date
      and split basis against your price.
    </p>
    <p v-if="snapshot.periods[0]">
      Annual balance sheet ending {{ snapshot.periods[0].end }}. Check
      subsequent quarterly filings for changes.
    </p>
    <details v-if="reported.length">
      <summary>Inspect individual filing amounts</summary>
      <div v-for="f in reported" :key="f.metric" class="filing-row">
        <span>{{ labels[f.metric] }}</span>
        <button
          type="button"
          class="text-link"
          @click="
            emit(
              'source',
              labels[f.metric] ?? f.metric,
              'Reported balance at fiscal year end.',
              [f],
            )
          "
        >
          {{ fmt(Number(f.value)) }}
        </button>
      </div>
    </details>
    <template v-if="debt">
      <p>
        <strong>Debt.</strong> Disclosed borrowing adds up to
        {{ fmt(debt.value) }}. Check the debt note for additional borrowings or
        leases.
        <button
          type="button"
          class="text-link"
          @click="
            emit('source', 'Disclosed borrowing', debtMethod, debt.sources)
          "
        >
          Inspect debt components
        </button>
      </p>
      <button
        type="button"
        class="table-link"
        @click="emit('apply', 'debt', debt.value, { kind: 'worksheet' })"
      >
        Use debt subtotal
      </button>
    </template>
    <p v-else>
      <strong>Debt.</strong> The filing data does not provide a complete
      matching set of borrowing lines. Enter debt from the balance sheet and
      debt note.
    </p>
    <template v-if="balances.cash">
      <p>
        <strong>Excess cash.</strong> Start with
        {{ fmt(Number(balances.cash.value)) }} in cash and equivalents. Include
        investments only if they are available to shareholders and you have
        excluded them from other adjustments.
      </p>
      <template
        v-for="key in ['securities_current', 'securities_noncurrent']"
        :key="key"
      >
        <label v-if="balances[key]" class="bridge-choice"
          ><input v-model="securities" type="checkbox" :value="key" /> Include
          {{ labels[key]?.toLowerCase() }} ({{
            fmt(Number(balances[key]!.value), "USD", true)
          }})</label
        >
      </template>
      <p v-if="pool">
        Selected cash and investments: {{ fmt(pool.value) }}.
        <button
          type="button"
          class="text-link"
          @click="
            emit(
              'source',
              'Cash and selected investments',
              'Reported balances from the same annual filing, before subtracting your operating reserve.',
              pool.sources,
            )
          "
        >
          Inspect balances
        </button>
      </p>
      <p v-else>
        The selected balances come from different filings. Review them manually.
      </p>
      <label
        >Cash needed to run the business ($ millions)
        <input
          v-model="reserve"
          type="number"
          min="0"
          step="any"
          placeholder="e.g. 500 for $500 million"
        />
      </label>
      <p v-if="excess !== null">
        After keeping your reserve, {{ fmt(excess) }} is available to add to
        equity value.
      </p>
      <p v-else>
        Enter your estimate of the operating reserve to calculate excess cash.
      </p>
      <button
        type="button"
        class="table-link"
        :disabled="excess === null"
        @click="
          excess !== null &&
          emit('apply', 'excessCash', excess, {
            kind: 'worksheet',
            reserveMillions: Number(reserve),
            current: securities.includes('securities_current'),
            noncurrent: securities.includes('securities_noncurrent'),
          })
        "
      >
        Use calculated excess cash
      </button>
    </template>
    <p v-else>
      <strong>Excess cash.</strong> Cash and equivalents are unavailable for
      this annual balance sheet. Enter a reviewed amount below.
    </p>
    <p>
      <strong>Other net claims.</strong> Check for preferred shares, minority
      interests or other adjustments. If you found none, you can enter zero.
    </p>
    <button
      type="button"
      class="table-link"
      @click="emit('apply', 'otherClaims', 0, { kind: 'manual' })"
    >
      Use $0 for other claims
    </button>
    <p>
      <strong>Market price.</strong> Enter the price of one share at your
      valuation date. For a non-trading day, use the last available close.
    </p>
  </details>
</template>
