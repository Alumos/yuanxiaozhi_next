<script setup lang="ts">
import Gallery from "./Gallery.vue"
import ScreenStage from "../common/components/ScreenStage.vue"
import LockToggle from "../common/components/LockToggle.vue"
import YxzHeader from "../common/components/YxzHeader.vue"
import { post } from "../common/api"
import Toasts from "../common/components/Toasts.vue"
import { toast } from "../common/toast"
async function reset() {
  if (!confirm("清空所有岗位畅想和选票？")) return
  try { await post("/api/changxiang/screen/control", {action: "reset"}) } catch (err) { toast((err as Error).message, "warn") }
}
</script>
<template>
  <ScreenStage><Toasts /><YxzHeader title="元小智 · 畅想" link="imagine" big><template #after><LockToggle mod="changxiang" /></template>岗位畅想展板</YxzHeader>
    <main class="wall" tabindex="0" aria-label="岗位畅想作品列表"><Gallery teacher /></main>
    <template #controls><button class="warn" @click="reset">清空畅想</button></template>
  </ScreenStage>
</template>
<style scoped>
.wall { position:absolute; inset:104px 0 24px; overflow-y:auto; padding:0 5% 64px; }
</style>
