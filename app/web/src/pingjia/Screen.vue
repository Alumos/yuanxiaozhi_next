<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref } from 'vue'
import ScreenStage from '../common/components/ScreenStage.vue'
import YxzHeader from '../common/components/YxzHeader.vue'
import LockToggle from '../common/components/LockToggle.vue'
import { events, get } from '../common/api'
import { goals } from './goals'

interface Summary { count: number; seats: number; bins: number[][] }
const state = ref<Summary | null>(null), error = ref('')
let off: (() => void) | undefined, sequence = 0
async function load() {
  const request = ++sequence
  try {
    const summary = await get<Summary>('/api/pingjia/screen/state')
    if (request === sequence) { state.value = summary; error.value = '' }
  } catch { if (request === sequence) error.value = '未能刷新评价数据' }
}
onMounted(() => { load(); off = events('pingjia', 'screen', { updated: load, reset: load }, load) })
onBeforeUnmount(() => off?.())
const percent = (value: number, total: number) => total ? Math.round(100 * value / total) : 0
const mastery = computed(() => (state.value?.bins || []).map(row => percent(row.reduce((sum, count, index) => sum + count * (index + 1), 0), 5 * (state.value?.count || 0))))
const distribution = computed(() => [5, 4, 3, 2, 1].map(star => ({ star, pct: percent((state.value?.bins || []).reduce((sum, row) => sum + row[star - 1], 0), 4 * (state.value?.count || 0)) })))
const axes = [[0, -1], [1, 0], [0, 1], [-1, 0]]
function points(values: number[]) { return axes.map(([dx, dy], index) => `${330 + dx * values[index] * 1.7},${255 + dy * values[index] * 1.7}`).join(' ') }
const labels = [[330, 31], [584, 246], [330, 461], [76, 246]]
</script>
<template>
  <ScreenStage>
    <YxzHeader title="元小智 · 评价" link="evaluate" big><template #after><LockToggle mod="pingjia" /></template>课堂学习自评</YxzHeader>
    <main class="overview">
      <header><h1>全班学习自评</h1><p v-if="state"><b>{{ state.count }}</b> / {{ state.seats }} 个座位已提交 <strong>{{ percent(state.count, state.seats) }}%</strong></p></header>
      <p v-if="error" role="alert">{{ error }} <button class="btn soft" @click="load">重试</button></p>
      <section v-if="state" class="board">
        <article class="radar"><h2>四项目标自评分</h2><p>平均星数 ÷ 5 星</p>
          <svg viewBox="0 0 660 520" role="img" aria-label="四项目标平均自评分雷达图">
            <polygon v-for="level in [100, 80, 60, 40, 20]" :key="level" :points="points(Array(4).fill(level))" fill="none" stroke="#b1d5ca" stroke-width="1.4" />
            <path d="M330 85v340 M160 255h340" fill="none" stroke="#aed2c6" stroke-dasharray="4 5" />
            <polygon v-if="state.count" :points="points(mastery)" fill="#209b80" fill-opacity=".32" stroke="#126c69" stroke-width="4" />
            <text v-for="([label], index) in goals" :key="label" :x="labels[index][0]" :y="labels[index][1]" text-anchor="middle">{{ label }}<tspan :x="labels[index][0]" dy="32">{{ state.count ? mastery[index] + '%' : '—' }}</tspan></text>
          </svg>
        </article>
        <article class="bars"><h2>星级分布</h2><p>占全部 {{ state.count * 4 }} 项评分的比例</p>
          <div class="barlist"><div v-for="item in distribution" :key="item.star" class="row"><span>{{ item.star }} 星</span><div class="track"><i :style="{width: item.pct + '%'}" /></div><b>{{ state.count ? item.pct + '%' : '—' }}</b></div></div>
          <p v-if="!state.count" class="waiting">等待第一份评价</p>
        </article>
      </section>
    </main>
  </ScreenStage>
</template>
<style scoped>
.overview { max-width: 1920px; margin: auto; padding: 56px 80px; }
header { display: flex; align-items: baseline; justify-content: space-between; margin-bottom: 36px; } h1 { font-size: 64px; letter-spacing: -.035em; }
header p { font-size: 30px; color: var(--ink-2); } header b { font-size: 44px; color: var(--ink); } header strong { margin-left: 14px; color: var(--accent); }
.board { display: grid; grid-template-columns: 1.05fr 1fr; border-radius: 28px; overflow: hidden; background: var(--paper); border: 1px solid var(--line); }
article { padding: 36px 46px 24px; } h2 { font-size: 40px; } article p { font-size: 25px; color: var(--ink-2); }
.radar { background: #e5f3ed; } svg { display: block; width: 100%; max-height: 575px; margin: 18px auto 0; } text { fill: var(--ink); font-size: 24px; font-weight: 700; } tspan { fill: var(--accent); }
.barlist { margin-top: 62px; } .row { display: grid; grid-template-columns: 80px 1fr 98px; gap: 15px; align-items: center; margin: 30px 0; font-size: 32px; font-variant-numeric: tabular-nums; } .row b { text-align: right; }
.track { background: #e5ece8; height: 26px; border-radius: 13px; overflow: hidden; } .track i { display: block; height: 100%; background: #247c73; border-radius: inherit; transition: width .3s ease; } .waiting { text-align: center; margin-top: 36px; }
</style>
