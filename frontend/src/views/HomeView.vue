<template>
  <div class="grid">
    <h1 style="grid-column: 1 / 2 span;">Flow</h1>

    <!-- ── COLONNE GAUCHE : Authentification ──────────────────────────── -->
    <div class="panel">
      <h2>Connexion Keycloak</h2>

      <div class="row">
        <button :disabled="busy" @click="startRedirect">
          Connexion
        </button>
      </div>

      <div class="danger-zone">
        <button :disabled="!auth.isAuthenticated" @click="logout">Se déconnecter</button>
      </div>

      <div class="auth-status" :class="auth.isAuthenticated ? 'ok' : 'ko'">
        <template v-if="auth.isAuthenticated">
          ✅ Connecté — <strong>{{ auth.username }}</strong>
        </template>
        <template v-else>⛔ Non connecté</template>
      </div>

      <StatusBanner v-if="authStatusMsg" :type="authStatusType" :message="authStatusMsg" />
    </div>
    <div class="panel">
      <div v-if="auth.user" class="jwt-panel">
        <div class="jwt-title">JWT Payload</div>
        <pre class="jwt-pre">{{ JSON.stringify(auth.user, null, 2) }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import StatusBanner from '@/components/StatusBanner.vue'
import { useAuthStore } from '@/stores/auth.js'
import { useOAuth } from '@/composables/useOAuth.js'
import { useApi } from '@/composables/useApi.js'

const auth = useAuthStore()
const oauth = useOAuth()
const api = useApi()

const busy = ref(false)

// Auth column status
const authStatusMsg = ref('')
const authStatusType = ref('info')

function setAuthStatus(type: string, msg: string) {
  authStatusType.value = type
  authStatusMsg.value = msg
}

// ── OAuth callback on page load ───────────────────────────────────────────────
onMounted(async () => {
  if (!window.location.search.includes('code=')) return

  try {
    busy.value = true
    setAuthStatus('info', 'Traitement du callback OAuth…')
    const token = await oauth.handleCallback()
    if (!token) { busy.value = false; return }

    setAuthStatus('ok', `Connecté en tant que ${auth.username}.`)
  } catch (err: any) {
    setAuthStatus('ko', err.message)
  } finally {
    busy.value = false
  }
})

// ── Auth actions ──────────────────────────────────────────────────────────────
async function startRedirect() {
  busy.value = true
  setAuthStatus('info', 'Redirection vers Keycloak…')
  try {
    await oauth.redirectToLogin()
  } catch (err: any) {
    setAuthStatus('ko', err.message)
    busy.value = false
  }
}

async function logout() {
  try {
    await oauth.logout()
  } catch (err: any) {
    setAuthStatus('ko', err.message)
  }
}

function reset() {
  // auth.clear()
  authStatusMsg.value = ''
}
</script>

<style scoped>
h1 {
  margin-bottom: 16px;
}

h2 {
  margin: 0 0 12px;
  font-size: 1rem;
  font-weight: 600;
  color: #495057;
  border-bottom: 1px solid #dee2e6;
  padding-bottom: 8px;
}

.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

@media (max-width: 700px) {
  .grid {
    grid-template-columns: 1fr;
  }
}

.panel {
  background: #fff;
  border: 1px solid #dee2e6;
  border-radius: 8px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.row {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  align-items: flex-end;
}

.col {
  display: flex;
  flex-direction: column;
  gap: 10px;
  align-items: flex-start;
}

.danger-zone {
  display: flex;
  gap: 8px;
}

.auth-status {
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 0.875rem;
  font-weight: 500;
}

.auth-status.ok {
  background: #d1fae5;
  color: #065f46;
}

.auth-status.ko {
  background: #fee2e2;
  color: #991b1b;
}

.jwt-panel {
  border: 1px solid #e2e8f0;
  border-radius: 6px;
  overflow: hidden;
}

.jwt-title {
  background: #f8fafc;
  padding: 4px 10px;
  font-size: 0.75rem;
  font-weight: 600;
  color: #64748b;
  border-bottom: 1px solid #e2e8f0;
}

.jwt-pre {
  margin: 0;
  padding: 10px;
  font-size: 0.7rem;
  line-height: 1.5;
  overflow-x: auto;
  max-height: 250px;
  overflow-y: auto;
  background: #fff;
}

</style>
