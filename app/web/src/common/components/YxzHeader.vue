<script setup lang="ts">
import YxzAvatar from './YxzAvatar.vue'
type Link = 'input' | 'compute' | 'output' | 'imagine' | 'evaluate'
const props = defineProps<{ title: string; link: Link; seat?: number | string; state?: 'idle' | 'listen' | 'think' | 'speak'; big?: boolean }>()
const steps: { k: Link; t: string; p: string }[] = [
  { k: 'input', t: '寒假攻略', p: '/shuru/' },
  { k: 'compute', t: '图书推荐', p: '/jisuan/' },
  { k: 'output', t: '疏散路线', p: '/shuchu/' },
  { k: 'imagine', t: '岗位畅想', p: '/changxiang/' },
  { k: 'evaluate', t: '自我评价', p: '/pingjia/' },
]
const href = (p: string) => (props.big ? p + 'screen' : p)
</script>
<template>
  <header class="hd" :class="{ big }">
    <div class="l">
      <YxzAvatar :state="state" :size="big ? 68 : 44" />
      <b>{{ title }}</b>
      <slot name="after" />
    </div>
    <nav class="steps" aria-label="环节入口">
      <template v-for="(s, i) in steps" :key="s.k">
        <span v-if="i" class="bar" :class="{ dash: i >= 3 }" />
        <a class="st" :class="[s.k, { on: s.k === link }]" :href="s.k === link ? undefined : href(s.p)" :aria-current="s.k === link ? 'page' : undefined"><i />{{ s.t }}</a>
      </template>
    </nav>
    <div class="r"><slot>{{ seat ? seat + ' 号平板' : '' }}</slot></div>
  </header>
</template>
<style scoped>
.hd { height: 64px; display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 0 20px; background: var(--paper); border-bottom: 1px solid var(--line); position: relative; z-index: 5; }
.l, .r { display: flex; align-items: center; gap: 12px; min-width: 0; flex: 1; }
.l b { font-size: 22px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.r { justify-content: flex-end; font-size: 18px; color: var(--ink-2); font-weight: 600; white-space: nowrap; }
.steps { display: flex; align-items: center; gap: 6px; flex: none; }
.st { display: flex; align-items: center; gap: 6px; min-height: 48px; padding: 0 12px; border-radius: 12px; color: #9aa4a6; font-size: 18px; font-weight: 700; text-decoration: none; transition: transform var(--t-mid) var(--ease), background-color var(--t-light); }
a.st[href]:active { transform: scale(.94); background: #efeae1; }
.st i { width: 12px; height: 12px; border-radius: 50%; background: currentColor; }
.st.on { transform: scale(1.12); background: var(--accent-soft); }
.st.on.input { color: var(--input); } .st.on.compute { color: var(--compute); } .st.on.output { color: var(--output); } .st.on.imagine { color: var(--imagine); }
.bar { width: 18px; height: 2px; background: #d9d4cb; }
.st.on.evaluate { color: var(--evaluate); }
.bar.dash { background: repeating-linear-gradient(90deg, #d9d4cb 0 4px, transparent 4px 7px); }
.big { height: 104px; padding: 0 44px; }
.big .l b { font-size: 40px; flex: none; } .big .r { font-size: 30px; }
.big .st { font-size: 30px; gap: 10px; min-height: 64px; padding: 0 16px; } .big .st i { width: 20px; height: 20px; } .big .bar { width: 40px; height: 3px; }
@media (max-width: 900px) { .l b { display: none; } .st { padding: 0 8px; font-size: 17px; } .bar { width: 8px; } }
@media (max-width: 560px) { .r { display: none; } }
@media (max-width: 560px) { .hd:not(.big) { padding: 0 6px; gap: 3px; } .hd:not(.big) .steps { gap: 2px; } .hd:not(.big) .bar, .hd:not(.big) .st i { display: none; } }
@media (max-width: 620px) { .hd:not(.big) .l, .hd:not(.big) .r, .hd:not(.big) .bar, .hd:not(.big) .st i { display: none; } .hd:not(.big) .steps { width: 100%; justify-content: space-around; gap: 0; } .hd:not(.big) .st { font-size: clamp(13px, 3.5vw, 17px); padding: 0 3px; } }
.hd.big { display:grid; grid-template-columns:auto minmax(0,1fr); grid-template-rows:54px 50px; gap:0 24px; }
.big .l { grid-area:1 / 1; } .big .l > :first-child { max-width:48px; max-height:48px; } .big .l b { font-size:30px; }
.big .r { grid-area:1 / 2; font-size:25px; overflow:hidden; }
.big .steps { grid-area:2 / 1 / 3 / -1; justify-self:center; } .big .bar { width:24px; }
.big .st { font-size:26px; min-height:44px; padding:0 16px; } .big .st.on { transform:none; } .big .st i { width:14px; height:14px; }
</style>
