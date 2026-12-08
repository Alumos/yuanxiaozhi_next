<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { events, get, post } from '../common/api'
import { ME } from '../common/seat'
const props = defineProps<{ teacher?: boolean; admin?: boolean }>()
interface Work { id: string; seat: number; name: string; input: string; compute: string; output: string; hidden?: boolean }
const works = ref<Work[]>([]), selected = ref(''), counts = ref<Record<string,number>>({})
const loaded = ref(false), busy = ref(false), error = ref('')
const listed = computed(() => works.value.filter(work => props.admin || !work.hidden))
let sequence = 0, off: (() => void) | undefined
async function load() {
  const request = ++sequence
  try {
    const state = await get(props.teacher ? '/api/changxiang/screen/state' : '/api/changxiang/gallery')
    if (request !== sequence) return
    works.value = state.ideas || []; selected.value = state.vote || ''; counts.value = state.votes || {}; loaded.value = true; error.value = ''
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
    <header><h2>{{ admin ? '岗位畅想投票统计' : '全班岗位畅想' }}</h2><span v-if="loaded">{{ listed.length }} 件作品</span></header>
    <p v-if="error" role="alert">{{ error }} <button class="btn sm soft" @click="load">重试</button></p>
    <p v-if="loaded && !listed.length" class="empty">还没有作品，等待第一份岗位畅想。</p>
    <article v-for="work in listed" :key="work.id">
      <div class="heading"><h3>{{ work.name }}</h3><span>{{ work.seat }} 号平板{{ work.hidden ? ' · 已隐藏' : '' }}</span></div>
      <dl><div><dt>输入</dt><dd>{{ work.input }}</dd></div><div><dt>计算</dt><dd>{{ work.compute }}</dd></div><div><dt>输出</dt><dd>{{ work.output }}</dd></div></dl>
      <footer v-if="teacher"><b>{{ counts[work.id] || 0 }} 票</b><button v-if="admin" class="btn sm soft" :disabled="busy" @click="choose(work)">{{ work.hidden ? '恢复展示' : '隐藏作品' }}</button></footer>
      <footer v-else><span v-if="work.seat === ME.seat">我的作品</span><button v-else class="btn sm" :class="{soft: selected !== work.id}" :disabled="busy || selected === work.id" @click="choose(work)">{{ selected === work.id ? '已投给这件作品' : selected ? '改投这件作品' : '投给这件作品' }}</button></footer>
    </article>
  </section>
</template>
<style scoped>
.gallery { padding: 1em 0 2em; } header,.heading,footer { display:flex; align-items:baseline; justify-content:space-between; gap:1em; flex-wrap:wrap; } header { border-bottom:3px solid var(--imagine); padding-bottom:.4em; } .empty { padding:2em 0; text-align:center; } article { padding:1em 1.2em; background:var(--paper); border-bottom:1px solid var(--line); overflow-wrap:anywhere; } .heading span,header span,footer span { color:var(--ink-2); } dl { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:1em; margin:.7em 0; } dt { font-weight:700; color:var(--input); } dl div:nth-child(2) dt { color:var(--compute); } dl div:nth-child(3) dt { color:var(--output); } dd { margin:0; white-space:pre-wrap; } footer { align-items:center; } @media(max-width:760px){dl { grid-template-columns:1fr; gap:.45em; }}
</style>
