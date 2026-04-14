import { UserManager, WebStorageStateStore, type User } from 'oidc-client-ts'

import { getAuthConfig } from './useBackend'

let managerPromise: Promise<UserManager> | undefined

async function getManager(): Promise<UserManager> {
  if (!managerPromise) {
    managerPromise = getAuthConfig().then((config) => new UserManager({
      authority: config.issuer_url,
      client_id: config.client_id,
      redirect_uri: window.location.origin,
      post_logout_redirect_uri: window.location.origin,
      response_type: 'code',
      scope: 'openid profile email',
      automaticSilentRenew: true,
      userStore: new WebStorageStateStore({ store: window.sessionStorage }),
    }))
  }
  return managerPromise
}

export async function getCurrentUser(): Promise<User | null> {
  return (await getManager()).getUser()
}

export async function login(): Promise<void> {
  await (await getManager()).signinRedirect()
}

export async function logout(): Promise<void> {
  await (await getManager()).signoutRedirect()
}

export async function handleOidcCallbackIfPresent(): Promise<User | null> {
  if (!window.location.search.includes('code=')) {
    return getCurrentUser()
  }

  const user = await (await getManager()).signinRedirectCallback()
  window.history.replaceState({}, document.title, window.location.pathname)
  return user
}

export const getBearerToken = async (): Promise<string | null> => {
  const user = await getCurrentUser()
  return user?.access_token ?? null
}
