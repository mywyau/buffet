<script setup lang="ts">
import { init, use, type ECharts } from "echarts/core";
import { BarChart, LineChart } from "echarts/charts";
import {
  GridComponent,
  TooltipComponent,
  AriaComponent,
} from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import type { Period } from "../../../packages/api-client";
use([
  BarChart,
  LineChart,
  GridComponent,
  TooltipComponent,
  CanvasRenderer,
  AriaComponent,
]);
const props = defineProps<{
  periods: Period[];
  mode: "operations" | "cash";
  theme: string;
}>();
const host = ref<HTMLElement>();
let chart: ECharts | undefined;
let observer: ResizeObserver | undefined;
function render() {
  if (!chart || !host.value) return;
  const css = getComputedStyle(host.value),
    periods = [...props.periods].reverse();
  const modes =
    props.mode === "operations"
      ? [
          ["Revenue", "revenue"],
          ["Operating income", "operating_income"],
        ]
      : [
          ["Operating cash flow", "operating_cash"],
          ["Free cash flow", "free_cash_flow"],
        ];
  chart.setOption(
    {
      animation: false,
      aria: { enabled: true },
      tooltip: { trigger: "axis", renderMode: "richText" },
      grid: { left: 55, right: 20, top: 16, bottom: 26 },
      xAxis: {
        type: "category",
        data: periods.map((p) => p.end.slice(0, 4)),
        axisTick: { show: false },
        axisLine: { show: false },
        axisLabel: { color: css.getPropertyValue("--muted").trim() },
      },
      yAxis: {
        type: "value",
        axisLabel: {
          formatter: "{value}m",
          color: css.getPropertyValue("--muted").trim(),
        },
        splitLine: {
          lineStyle: {
            color: css.getPropertyValue("--line").trim(),
            type: "dashed",
          },
        },
      },
      series: modes.map(([name, k], i) => ({
        name,
        type: i ? "line" : "bar",
        barMaxWidth: 46,
        symbolSize: 7,
        lineStyle: { width: 3 },
        itemStyle: {
          color: i ? "#dfac5f" : "#409d86",
          borderRadius: [3, 3, 0, 0],
        },
        data: periods.map((p) => {
          const v =
            k === "free_cash_flow"
              ? p.metrics.find((m) => m.key === k)?.value
              : p.facts[k!]?.value;
          return v == null ? null : Number(v) / 1e6;
        }),
      })),
    },
    true,
  );
}
onMounted(() => {
  if (!host.value) return;
  chart = init(host.value);
  render();
  observer = new ResizeObserver(() => chart?.resize());
  observer.observe(host.value);
});
watch(
  () => [props.periods, props.mode, props.theme],
  () => nextTick(render),
);
onBeforeUnmount(() => {
  observer?.disconnect();
  chart?.dispose();
});
</script>
<template>
  <div
    ref="host"
    class="chart"
    role="img"
    :aria-label="
      mode === 'operations'
        ? 'Annual revenue and operating income in USD millions'
        : 'Annual operating and free cash flow in USD millions'
    "
  ></div>
</template>
