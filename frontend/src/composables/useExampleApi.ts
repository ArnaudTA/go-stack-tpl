import { apiFetch, EXAMPLE_API_URL } from '@/lib/example-api'
import { useAuthStore } from '@/stores/auth'

export function useExampleApi() {
  const auth = useAuthStore()

  async function authHeader() {
    const headersWithAuth = { 
      'Authorization': `Bearer ${auth.accessToken}`,
    }
    return headersWithAuth
  }

  const call = async () =>
    apiFetch(`${EXAMPLE_API_URL}`, {
      method: 'GET',
      headers: await authHeader(),
    })

  const callHead = async () =>
    apiFetch(`${EXAMPLE_API_URL}`, {
      method: 'HEAD',
      headers: await authHeader(),
    })

  return { call, callHead, enabled: !!EXAMPLE_API_URL }
}
