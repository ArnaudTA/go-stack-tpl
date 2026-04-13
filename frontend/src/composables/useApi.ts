import { apiFetch, API_URL } from '@/lib/api'
import { useAuthStore } from '@/stores/auth'

export function useApi() {
  const auth = useAuthStore()

  async function authHeader() {
    return { 'Authorization': `Bearer ${auth.accessToken}` }
  }

  const timestamp = async () =>
    apiFetch(`${API_URL}/timestamp`, {
      method: 'GET',
      headers: { 'Content-Type': 'application/json', ...await authHeader() }
    })

  return { 
    timestamp,
  }
}
