<template>
  <div class="trend">
    <div class="trend-top">
      <div class="legend" :aria-label="t('chart.legendAria')">
        <span class="legend-item"><i class="swatch input" />{{ t('chart.inputToken') }}</span>
        <span class="legend-item"><i class="swatch output" />{{ t('chart.outputToken') }}</span>
      </div>
      <div class="segmented" role="group" :aria-label="t('chart.viewAria')">
        <button type="button" :class="{ active: view === 'chart' }" @click="view = 'chart'">
          <ChartColumn :size="14" /> {{ t('chart.chart') }}
        </button>
        <button type="button" :class="{ active: view === 'table' }" @click="view = 'table'">
          <Table2 :size="14" /> {{ t('chart.table') }}
        </button>
      </div>
    </div>

    <div ref="host" class="chart-area" v-show="view === 'chart'" @mouseleave="hoverIndex = -1">
      <svg
        v-if="width > 0"
        :width="width"
        :height="height"
        :viewBox="`0 0 ${width} ${height}`"
        role="img"
        :aria-label="ariaLabel"
        tabindex="0"
        @keydown.left.prevent="moveHover(-1)"
        @keydown.right.prevent="moveHover(1)"
        @keydown.escape="hoverIndex = -1"
        @focus="onFocus"
        @blur="hoverIndex = -1"
      >
        <title>{{ ariaLabel }}</title>

        <!-- grid + y ticks -->
        <g v-for="tick in ticks" :key="tick.value">
          <line
            :x1="m.left"
            :x2="width - m.right"
            :y1="tick.y"
            :y2="tick.y"
            :stroke="tick.value === 0 ? 'var(--border-strong)' : 'var(--border)'"
            stroke-width="1"
          />
          <text :x="m.left - 9" :y="tick.y + 4" text-anchor="end" class="axis-text">{{ tick.label }}</text>
        </g>

        <!-- hover band -->
        <rect
          v-if="hoverIndex >= 0"
          :x="bandX(hoverIndex)"
          :y="m.top"
          :width="band"
          :height="plotH"
          rx="6"
          fill="oklch(0.93 0.012 155)"
          opacity="0.75"
        />

        <!-- bars -->
        <g v-for="(p, i) in points" :key="p.date">
          <path v-if="bar(i).input" :d="bar(i).input" fill="var(--series-input)" />
          <path v-if="bar(i).output" :d="bar(i).output" fill="var(--series-output)" />
        </g>

        <!-- x labels -->
        <template v-for="(p, i) in points" :key="'x-' + p.date">
          <text v-if="showXLabel(i)" :x="centerX(i)" :y="height - 9" text-anchor="middle" class="axis-text">
            {{ p.date.slice(5) }}
          </text>
        </template>

        <!-- hit targets -->
        <rect
          v-for="(p, i) in points"
          :key="'hit-' + p.date"
          :x="m.left + band * i"
          :y="m.top"
          :width="band"
          :height="plotH"
          fill="transparent"
          @mouseenter="hoverIndex = i"
          @mousemove="hoverIndex = i"
        />
      </svg>

      <div v-if="allZero && width > 0" class="chart-empty">
        <BarChart3 :size="22" />
        <span>{{ t('chart.empty') }}</span>
      </div>

      <div v-if="hoverIndex >= 0 && points[hoverIndex]" class="tooltip" :style="tooltipStyle" role="status">
        <div class="tt-date">{{ points[hoverIndex].date }}</div>
        <div class="tt-row">
          <i class="swatch input" /><span class="tt-label">{{ t('chart.input') }}</span>
          <span class="tt-val num">{{ formatNumber(points[hoverIndex].prompt_tokens) }}</span>
        </div>
        <div class="tt-row">
          <i class="swatch output" /><span class="tt-label">{{ t('chart.output') }}</span>
          <span class="tt-val num">{{ formatNumber(points[hoverIndex].completion_tokens) }}</span>
        </div>
        <div class="tt-sep" />
        <div class="tt-row">
          <span class="tt-label">{{ t('chart.total') }}</span>
          <span class="tt-val num">{{ formatNumber(points[hoverIndex].total_tokens) }}</span>
        </div>
        <div class="tt-row">
          <span class="tt-label">{{ t('chart.requests') }}</span>
          <span class="tt-val num">{{ t('chart.requestsErrors', { requests: formatNumber(points[hoverIndex].requests), errors: points[hoverIndex].errors }) }}</span>
        </div>
      </div>
    </div>

    <div v-if="view === 'table'" class="chart-table">
      <table class="data-table">
        <thead>
          <tr>
            <th>{{ t('chart.date') }}</th>
            <th class="col-num">{{ t('chart.requestsCol') }}</th>
            <th class="col-num">{{ t('chart.promptTokens') }}</th>
            <th class="col-num">{{ t('chart.completionTokens') }}</th>
            <th class="col-num">{{ t('chart.totalTokens') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in points" :key="p.date">
            <td class="num">{{ p.date }}</td>
            <td class="col-num">{{ formatNumber(p.requests) }}</td>
            <td class="col-num">{{ formatNumber(p.prompt_tokens) }}</td>
            <td class="col-num">{{ formatNumber(p.completion_tokens) }}</td>
            <td class="col-num"><strong>{{ formatNumber(p.total_tokens) }}</strong></td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { BarChart3, ChartColumn, Table2 } from 'lucide-vue-next'
import type { TrendPoint } from '@/api/types'
import { compactNumber, formatNumber } from '@/utils/format'
import { t } from '@/i18n'

const props = defineProps<{ points: TrendPoint[] }>()

const view = ref<'chart' | 'table'>('chart')
const host = ref<HTMLElement | null>(null)
const width = ref(0)
const hoverIndex = ref(-1)
const height = 286
const m = { top: 14, right: 16, bottom: 30, left: 52 }

let ro: ResizeObserver | null = null
onMounted(() => {
  if (!host.value) return
  ro = new ResizeObserver((entries) => {
    const w = entries[0]?.contentRect.width || 0
    if (w > 0) width.value = Math.max(300, Math.floor(w))
  })
  ro.observe(host.value)
})
onBeforeUnmount(() => ro?.disconnect())

watch(
  () => props.points.length,
  () => {
    hoverIndex.value = -1
  },
)

const n = computed(() => props.points.length)
const plotW = computed(() => Math.max(10, width.value - m.left - m.right))
const plotH = height - m.top - m.bottom
const band = computed(() => (n.value > 0 ? plotW.value / n.value : 0))
const baseY = m.top + plotH

const maxTotal = computed(() => {
  let max = 0
  for (const p of props.points) max = Math.max(max, p.total_tokens)
  return max
})

function niceMax(v: number): number {
  if (v <= 0) return 4
  const exp = Math.floor(Math.log10(v))
  const mag = Math.pow(10, exp)
  const frac = v / mag
  let nice: number
  if (frac <= 1) nice = 1
  else if (frac <= 2) nice = 2
  else if (frac <= 2.5) nice = 2.5
  else if (frac <= 5) nice = 5
  else nice = 10
  return nice * mag
}

const yMax = computed(() => niceMax(maxTotal.value))
const scale = computed(() => plotH / yMax.value)
const allZero = computed(() => maxTotal.value === 0)

const ticks = computed(() => {
  const out: Array<{ value: number; y: number; label: string }> = []
  for (let i = 0; i <= 4; i++) {
    const value = (yMax.value / 4) * i
    out.push({
      value,
      y: baseY - value * scale.value,
      label: compactNumber(value),
    })
  }
  return out
})

function centerX(i: number) {
  return m.left + band.value * (i + 0.5)
}
function bandX(i: number) {
  return m.left + band.value * i
}

const barWidth = computed(() => {
  if (band.value <= 0) return 0
  if (n.value >= 60) return Math.max(2, Math.min(8, band.value * 0.62))
  return Math.max(3, Math.min(24, band.value * 0.54))
})

function topRounded(x: number, y: number, w: number, h: number, r: number): string {
  const rr = Math.max(0, Math.min(r, w / 2, h))
  return [
    `M${x.toFixed(2)},${(y + h).toFixed(2)}`,
    `L${x.toFixed(2)},${(y + rr).toFixed(2)}`,
    `Q${x.toFixed(2)},${y.toFixed(2)} ${(x + rr).toFixed(2)},${y.toFixed(2)}`,
    `L${(x + w - rr).toFixed(2)},${y.toFixed(2)}`,
    `Q${(x + w).toFixed(2)},${y.toFixed(2)} ${(x + w).toFixed(2)},${(y + rr).toFixed(2)}`,
    `L${(x + w).toFixed(2)},${(y + h).toFixed(2)}`,
    'Z',
  ].join(' ')
}
function squareBar(x: number, y: number, w: number, h: number): string {
  return `M${x.toFixed(2)},${y.toFixed(2)} h${w.toFixed(2)} v${h.toFixed(2)} h${-w.toFixed(2)} Z`
}

interface BarPaths {
  input: string
  output: string
}
const bars = computed<BarPaths[]>(() => {
  const w = barWidth.value
  return props.points.map((p, i) => {
    const inH = p.prompt_tokens * scale.value
    const outH = p.completion_tokens * scale.value
    const hasIn = inH > 0.01
    const hasOut = outH > 0.01
    if (!hasIn && !hasOut) return { input: '', output: '' }
    const x = centerX(i) - w / 2
    let input = ''
    let output = ''
    if (hasIn && hasOut) {
      const gap = Math.min(2, inH * 0.4, outH * 0.4)
      input = squareBar(x, baseY - inH, w, inH)
      output = topRounded(x, baseY - inH - gap - outH, w, outH, 4)
    } else if (hasIn) {
      input = topRounded(x, baseY - inH, w, inH, 4)
    } else {
      output = topRounded(x, baseY - outH, w, outH, 4)
    }
    return { input, output }
  })
})
function bar(i: number): BarPaths {
  return bars.value[i] || { input: '', output: '' }
}

const labelStep = computed(() => {
  const count = n.value
  if (count <= 8) return 1
  if (count <= 31) return 5
  return 14
})
function showXLabel(i: number) {
  if (i === 0) return true
  return i % labelStep.value === 0
}

function moveHover(delta: number) {
  if (n.value === 0) return
  if (hoverIndex.value < 0) {
    hoverIndex.value = delta > 0 ? 0 : n.value - 1
    return
  }
  hoverIndex.value = Math.min(n.value - 1, Math.max(0, hoverIndex.value + delta))
}
function onFocus() {
  if (hoverIndex.value < 0 && n.value > 0) hoverIndex.value = 0
}

const tooltipStyle = computed(() => {
  if (hoverIndex.value < 0) return {}
  const cx = centerX(hoverIndex.value)
  const half = 84
  const x = Math.min(Math.max(cx, half + 4), Math.max(half + 4, width.value - half - 4))
  return { left: `${x}px` }
})

const ariaLabel = computed(() => {
  const total = props.points.reduce((sum, p) => sum + p.total_tokens, 0)
  return t('chart.aria', { days: n.value, total: formatNumber(total) })
})
</script>

<style scoped>
.trend {
  --series-input: #257de0;
  --series-output: #f47230;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.trend-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.legend {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 12.5px;
  color: var(--ink-2);
  font-weight: 500;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 7px;
}

.swatch {
  width: 9px;
  height: 9px;
  border-radius: 3px;
  display: inline-block;
  flex: none;
}
.swatch.input {
  background: var(--series-input);
}
.swatch.output {
  background: var(--series-output);
}

.segmented button {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.chart-area {
  position: relative;
  width: 100%;
  min-height: 286px;
}

.chart-area svg {
  display: block;
  overflow: visible;
  border-radius: 8px;
}

.chart-area svg:focus-visible {
  box-shadow: var(--ring);
}

.axis-text {
  font-family: var(--font-sans);
  font-size: 11px;
  fill: var(--muted);
  font-variant-numeric: tabular-nums;
}

.chart-empty {
  position: absolute;
  inset: 0 0 24px 40px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: var(--muted);
  font-size: 13px;
  pointer-events: none;
}

.tooltip {
  position: absolute;
  top: 2px;
  transform: translateX(-50%);
  min-width: 172px;
  background: oklch(0.225 0.024 165);
  color: oklch(0.96 0.008 150);
  border-radius: 10px;
  padding: 10px 12px;
  font-size: 12px;
  line-height: 1.5;
  box-shadow: var(--shadow-pop);
  pointer-events: none;
  z-index: 2;
}

.tt-date {
  font-weight: 650;
  margin-bottom: 6px;
  color: oklch(0.97 0.008 150);
}

.tt-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 1.5px 0;
}

.tt-label {
  color: oklch(0.78 0.018 155);
}

.tt-val {
  margin-left: auto;
  font-weight: 600;
  padding-left: 14px;
}

.tt-sep {
  height: 1px;
  background: oklch(0.36 0.03 165);
  margin: 5px 0;
}

.chart-table {
  border: 1px solid var(--border);
  border-radius: 12px;
  overflow: auto;
  max-height: 286px;
}

.chart-table .data-table th {
  position: sticky;
  top: 0;
  z-index: 1;
  border-top: none;
}

.chart-table .data-table td,
.chart-table .data-table th {
  padding: 9px 14px;
}
</style>
