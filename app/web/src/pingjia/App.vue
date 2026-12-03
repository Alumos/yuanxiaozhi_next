<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import YxzHeader from '../common/components/YxzHeader.vue'
import SeatPicker from '../common/components/SeatPicker.vue'
import StageLock from '../common/components/StageLock.vue'
import LookAtScreen from '../common/components/LookAtScreen.vue'
import { events, get, post, token } from '../common/api'
import { ME, loadMe } from '../common/seat'
import { LOCK, loadLock, onLock } from '../common/lock'
import { goals } from './goals'

const stars = ref([0, 0, 0, 0]), saved = ref<number[]>([])
const phase = ref('loading'), busy = ref(false), error = ref(''), look = ref(false)
const complete = computed(() => stars.value.filter(Boolean).length)
const unchanged = computed(() => saved.value.length > 0 && saved.value.every((star, index) => star === stars.value[index]))
let off: (() => void) | undefined
async function init() {
  phase.value = 'loading'; error.value = ''
  await loadMe()
  if (!ME.seat) { phase.value = 'seat'; return }
  try {
    const mine = await get('/api/pingjia/mine')
    stars.value = mine.stars; saved.value = mine.submitted ? [...mine.stars] : []
    await loadLock('pingjia')
    phase.value = 'work'
    off = events('pingjia', 'student', {
      lock: onLock, look: data => { look.value = data.on }, reset: () => location.reload(),
      seats_cleared: () => location.reload(), seat_moved: data => { if (data.keep !== token()) location.reload() },
    }, () => loadLock('pingjia'))
  } catch (err) { error.value = (err as Error).message; phase.value = 'error' }
}
async function submit() {
  if (busy.value || complete.value !== goals.length || LOCK.on) return
  busy.value = true; error.value = ''
  try { await post('/api/pingjia/submit', { stars: stars.value }); saved.value = [...stars.value] }
  catch (err) { error.value = (err as Error).message }
  finally { busy.value = false }
}
onMounted(init)
onBeforeUnmount(() => off?.())
</script>
<template>
  <YxzHeader title="我的学习自评" link="evaluate" :seat="ME.seat" />
  <SeatPicker v-if="phase === 'seat'" @done="init" />
  <StageLock v-if="phase === 'work'" />
  <LookAtScreen v-if="look" />
  <main class="sheet">
    <template v-if="phase === 'work'">
      <header><h1>我的学习自评</h1><span>{{ complete }} / 4 项</span></header>
      <form @submit.prevent="submit">
        <div v-for="([label, text], index) in goals" :key="label" class="goal">
          <div><h2 :id="`goal-${index}`">{{ label }}</h2><p>{{ text }}</p></div>
          <div class="stars" role="radiogroup" :aria-labelledby="`goal-${index}`">
            <label v-for="star in 5" :key="star"><input v-model="stars[index]" type="radio" :name="`goal-${index}`" :value="star" :aria-label="`${star} 星`" :disabled="busy || LOCK.on"><span :class="{ filled: star <= stars[index] }" aria-hidden="true">{{ star <= stars[index] ? '★' : '☆' }}</span></label>
          </div>
        </div>
        <footer><span role="status">{{ error || (unchanged ? '已提交，修改星级后可重新提交。' : '') }}</span><button class="btn" :disabled="complete !== 4 || busy || unchanged || LOCK.on">{{ busy ? '正在提交…' : unchanged ? '已提交评价' : saved.length ? '更新评价' : '提交评价' }}</button></footer>
      </form>
    </template>
    <p v-else-if="phase === 'error'" role="alert">{{ error }} <button class="btn soft" @click="init">重试</button></p>
  </main>
</template>
<style scoped>
.sheet { max-width: 1020px; margin: auto; padding: 28px 28px 50px; }
header, footer, .goal { display: flex; align-items: center; justify-content: space-between; gap: 24px; }
header { margin-bottom: 14px; } header span, footer span { color: var(--accent); }
h1 { font-size: 34px; } h2 { font-size: 22px; } p { color: var(--ink-2); }
form { background: var(--paper); border-top: 5px solid var(--accent); border-radius: 8px 8px 20px 20px; padding: 0 26px; }
.goal { padding: 18px 0; border-bottom: 1px solid var(--line); }
.stars { display: flex; flex: none; } .stars label { position: relative; cursor: pointer; }
.stars input { position: absolute; opacity: 0; } .stars span { display: grid; place-items: center; width: 46px; height: 50px; font: 40px/1 system-ui; color: #777e7a; }
.stars .filled { color: #ad6710; } input:focus-visible + span { outline: 2px solid var(--accent); border-radius: 8px; } footer { padding: 18px 0; }
@media (max-width: 700px) { .sheet { padding: 18px 12px 48px; } form { padding: 0 16px; } .goal { align-items: flex-start; flex-direction: column; gap: 4px; } }
</style>
