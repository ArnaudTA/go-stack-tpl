<template>
  <div>
    {{ formattedDate }}
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useAuthStore } from '@/stores/auth.js'
import { useApi } from '@/composables/useApi.js'

const auth = useAuthStore()
const api = useApi()
// 2026-04-03T16:02:25Z
const ts = ref<string>(null)

const formattedDate = computed(() => fmtDate(ts.value))

let pollTimer = null

onMounted(async () => {
  if (!auth.isAuthenticated) {
    return
  }
  await load()
})
onUnmounted(() => clearInterval(pollTimer))

async function load() {
  try {
    const response = await api.timestamp()
    ts.value = response.timestamp
  } catch (err) {
    ts.value = null
  }
}

function fmtDate(iso: string) {
  if (!iso) return '—'
  return new Date(iso).toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'short' })
}
</script>
