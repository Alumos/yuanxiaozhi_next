<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { events, get, post } from '../common/api'
import { ME } from '../common/seat'
const props = defineProps<{ teacher?: boolean; admin?: boolean }>()
interface Work { id: string; seat: number; name: string; input: string; compute: string; output: string; hidden?: boolean }
const works = ref<Work[]>([]), selected = ref<string[]>([]), counts = ref<Record<string,number>>({})
const loaded = ref(false), busy = ref(false), error = ref('')
const listed = computed(() => works.value.filter(work => props.admin || !work.hidden))
const ranking = ref(false), voteLimit = ref(0)
const remaining = computed(() => Math.max(0, voteLimit.value - selected.value.length))
const displayed = computed(() => ranking.value ? listed.value.filter(work => counts.value[work.id] > 0).sort((first, second) => counts.value[second.id] - counts.value[first.id]).slice(0, 3) : listed.value)
let sequence = 0, off: (() => void) | undefined
async function load() {
  const request = ++sequence
  try {
    const state = await get(props.teacher ? '/api/changxiang/screen/state' : '/api/changxiang/gallery')
    if (request !== sequence) return
    voteLimit.value = state.voteLimit || 0
    works.value = state.ideas || []; selected.value = state.selected || []; counts.value = state.votes || {}; loaded.value = true; error.value = ''
  } catch (err) { if (request === sequence) error.value = (err as Error).message }
}
async function choose(work: Work) {
  if (busy.value) return
  busy.value = true
  try {
    if (props.teacher) await post('/api/changxiang/screen/control', {action: work.hidden ? 'show' : 'hide', id: work.id})
    else await post('/api/changxiang/vote', {id: work.id})
    await load()
  } catch (err) { error.value = (err as Error).message } finally { busy.value = false }
}
onMounted(() => { load(); off = events('changxiang', props.teacher ? 'screen' : 'student', {ideas_changed: load, votes_changed: load, reset: load}, load) })
onBeforeUnmount(() => off?.())
</script>
<template>
  <section class="gallery">
    <header><h2>{{ ranking ? '实时票数前三名' : admin ? '岗位畅想投票统计' : '全班岗位畅想' }}</h2><span v-if="loaded">{{ listed.length }} 件作品<template v-if="!teacher"> · 剩余 {{ remaining }} 票</template></span><button v-if="teacher && !admin" class="btn soft" :aria-pressed="ranking" @click="ranking = !ranking">{{ ranking ? '返回全部作品' : '查看前三名' }}</button></header>
    <p v-if="error" role="alert">{{ error }} <button class="btn sm soft" @click="load">重试</button></p>
    <p v-if="loaded && !listed.length" class="empty">还没有作品，等待第一份岗位畅想。</p>
    <p v-else-if="loaded && ranking && !displayed.length" class="empty">暂无得票作品</p>
    <div class="works"><article v-for="(work, index) in displayed" :key="work.id">
      <div class="heading"><h3><small v-if="ranking">{{ index + 1 }}　</small>{{ work.name }}</h3><span>{{ work.seat }} 号平板{{ work.hidden ? ' · 已隐藏' : '' }}</span></div>
      <dl><div><dt>输入</dt><dd>{{ work.input }}</dd></div><div><dt>计算</dt><dd>{{ work.compute }}</dd></div><div><dt>输出</dt><dd>{{ work.output }}</dd></div></dl>
      <footer v-if="teacher"><b>{{ counts[work.id] || 0 }} 票</b><button v-if="admin" class="btn sm soft" :disabled="busy" @click="choose(work)">{{ work.hidden ? '恢复展示' : '隐藏作品' }}</button></footer>
      <footer v-else><span v-if="work.seat === ME.seat">我的作品</span><button v-else class="btn sm soft" :disabled="busy || !remaining || selected.includes(work.id)" @click="choose(work)">{{ selected.includes(work.id) ? '已投票' : remaining ? '投一票' : '票已用完' }}</button></footer>
    </article></div>
  </section>
</template>
<style scoped>
.gallery { padding:1em 0 2em; }
header,.heading,footer { display:flex; align-items:baseline; justify-content:space-between; gap:.5em; flex-wrap:wrap; }
header { border-bottom:3px solid var(--imagine); padding-bottom:.4em; } .empty { padding:2em 0; text-align:center; }
.works { display:grid; grid-template-columns:repeat(auto-fill,minmax(min(100%,18em),1fr)); gap:.65em; margin-top:.7em; }
article { display:flex; flex-direction:column; min-width:0; padding:.7em .85em; background:var(--paper); border:1px solid var(--line); border-radius:12px; overflow-wrap:anywhere; }
.heading span,header span,footer span { color:var(--ink-2); } .heading span { font-size:.82em; }
dl { margin:.55em 0; } dl div { display:grid; grid-template-columns:2.4em minmax(0,1fr); gap:.3em; margin:.18em 0; }
dt { font-weight:700; color:var(--input); } dl div:nth-child(2) dt { color:var(--compute); } dl div:nth-child(3) dt { color:var(--output); }
dd { margin:0; white-space:pre-wrap; } footer { margin-top:auto; align-items:center; }
</style>
