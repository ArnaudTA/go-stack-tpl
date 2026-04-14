<template>
  <div class="shell">
    <header class="hero">
      <div>
        <p class="eyebrow">Dockerized Full Stack Template</p>
        <h1>Go, Vue, Postgres, Redis, and Keycloak wired for local product work.</h1>
        <p class="lede">
          Chi + Huma drive the backend. Vite powers the frontend. OpenAPI stays machine-readable,
          Swagger stays interactive, and the demo user endpoints touch both PostgreSQL and Redis.
        </p>
      </div>
      <div class="hero-meta">
        <span>Swagger: /api/docs</span>
        <span>Spec: /api/openapi.json</span>
        <span>Keycloak: alice / alice</span>
      </div>
    </header>

    <main class="grid">
      <section class="panel accent-panel">
        <div class="panel-header">
          <h2>OIDC Session</h2>
          <span :class="['badge', authToken ? 'ok' : 'muted']">{{ authToken ? 'authenticated' : 'anonymous' }}</span>
        </div>

        <p class="muted-copy">
          The frontend uses the Keycloak realm from the compose stack and exchanges an auth code with PKCE.
        </p>

        <div class="button-row">
          <button class="primary" :disabled="busy" @click="startLogin">Login with Keycloak</button>
          <button class="ghost" :disabled="busy || !authToken" @click="startLogout">Logout</button>
        </div>

        <p class="status" v-if="statusMessage">{{ statusMessage }}</p>

        <div class="json-block">
          <div class="json-title">Current principal</div>
          <pre>{{ principal ? JSON.stringify(principal, null, 2) : 'No authenticated session yet.' }}</pre>
        </div>
      </section>

      <section class="panel">
        <div class="panel-header">
          <h2>Template Surface</h2>
          <span class="badge muted">dev-ready</span>
        </div>
        <ul class="feature-list">
          <li>Air hot reload for the Go API container</li>
          <li>Vite dev server with `/api` proxying to the backend</li>
          <li>Redis-backed cache reads on the demo user detail route</li>
          <li>PostgreSQL-backed user creation and listing</li>
          <li>Swagger UI rendered by Huma, not Scalar or Stoplight</li>
          <li>Production backend image embeds the built frontend assets</li>
        </ul>
      </section>

      <section class="panel wide">
        <div class="panel-header">
          <h2>Demo Users</h2>
          <span class="badge muted">protected API</span>
        </div>

        <form class="user-form" @submit.prevent="submitUser">
          <label>
            <span>Email</span>
            <input v-model.trim="form.email" type="email" placeholder="sara@example.com" required />
          </label>
          <label>
            <span>Display name</span>
            <input v-model.trim="form.display_name" type="text" placeholder="Sara Example" required />
          </label>
          <button class="primary" :disabled="busy || !authToken">Create user</button>
        </form>

        <div class="user-grid">
          <article v-for="user in users" :key="user.id" class="user-card">
            <div>
              <h3>{{ user.display_name }}</h3>
              <p>{{ user.email }}</p>
            </div>
            <div class="user-meta">
              <span>ID {{ user.id.slice(0, 8) }}</span>
              <span>{{ user.cache_hit ? 'from cache' : 'from db' }}</span>
            </div>
            <div class="user-actions">
              <button class="primary" :disabled="busy || !authToken" @click="supprUser(user.id)">Delete user</button>
            </div>
          </article>
          <div v-if="users.length === 0" class="empty-state">Log in, then create a demo user to exercise Postgres and
            Redis.</div>
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'

import { createUser, deleteUser, getMe, listUsers } from '@/composables/useBackend'
import { getCurrentUser, handleOidcCallbackIfPresent, login, logout } from '@/composables/useOidc'
import type { GetDemoUserResponse, Principal } from './client'

const authToken = ref<string>('')
const principal = ref<Principal | null>(null)
const users = ref<GetDemoUserResponse[]>([])
const busy = ref(false)
const statusMessage = ref('')
const form = reactive({
  email: '',
  display_name: ''
})

onMounted(async () => {
  busy.value = true
  try {
    const user = await handleOidcCallbackIfPresent()
    authToken.value = user?.access_token ?? ''
    if (!authToken.value) {
      const existing = await getCurrentUser()
      authToken.value = existing?.access_token ?? ''
    }
    if (authToken.value) {
      await refreshData()
      statusMessage.value = 'Authenticated against the local Keycloak realm.'
    }
  } catch (error) {
    statusMessage.value = error instanceof Error ? error.message : 'OIDC callback failed.'
  } finally {
    busy.value = false
  }
})

async function refreshData(): Promise<void> {
  if (!authToken.value) {
    principal.value = null
    users.value = []
    return
  }

  const [currentPrincipal, currentUsers] = await Promise.all([
    getMe(),
    listUsers()
  ])

  principal.value = currentPrincipal
  users.value = currentUsers ?? []
}

async function startLogin(): Promise<void> {
  busy.value = true
  statusMessage.value = 'Redirecting to Keycloak…'
  try {
    await login()
  } finally {
    busy.value = false
  }
}

async function startLogout(): Promise<void> {
  busy.value = true
  try {
    await logout()
  } finally {
    busy.value = false
  }
}

async function submitUser(): Promise<void> {
  if (!authToken.value) {
    statusMessage.value = 'Authenticate first so the protected API accepts the request.'
    return
  }

  busy.value = true
  statusMessage.value = 'Creating demo user…'
  try {
    await createUser(form)
    form.email = ''
    form.display_name = ''
    await refreshData()
    statusMessage.value = 'User created in PostgreSQL and cached in Redis.'
  } catch (error) {
    statusMessage.value = error instanceof Error ? error.message : 'Failed to create user.'
  } finally {
    busy.value = false
  }
}

async function supprUser(userId: string): Promise<void> {
  if (!authToken.value) {
    statusMessage.value = 'Authenticate first so the protected API accepts the request.'
    return
  }

  busy.value = true
  statusMessage.value = 'Deleting demo user…'
  try {
    await deleteUser(userId)
    form.email = ''
    form.display_name = ''
    await refreshData()
    statusMessage.value = 'User deleted from PostgreSQL and removed from Redis.'
  } catch (error) {
    statusMessage.value = error instanceof Error ? error.message : 'Failed to delete user.'
  } finally {
    busy.value = false
  }
}
</script>
