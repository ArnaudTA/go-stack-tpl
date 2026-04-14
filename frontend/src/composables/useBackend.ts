import * as api from '@/client/sdk.gen';
import { client } from '@/client/client.gen';
import type { AuthConfigResponse, Principal, User } from "@/client/types.gen"

import { getBearerToken } from './useOidc';

client.setConfig({
  baseUrl: '/api',
})
client.interceptors.request.use(async (config) => {
  if (config.url.endsWith('/auth/config')) {
    return config; // Skip adding Authorization header for auth config endpoint
  }
  const token = await getBearerToken();
  if (token) {
    config.headers.set('Authorization', `Bearer ${token}`);
  }
  return config;
});

export async function getAuthConfig(): Promise<AuthConfigResponse> {
  const response = await api.authConfig()
  if (!response.data) {
    throw new Error('Failed to fetch auth config')
  }
  return response.data
}

export async function getMe(): Promise<Principal> {
  const response = await api.me()
  if (!response.data) {
    throw new Error('Failed to fetch user info')
  }
  return response.data

}

export async function listUsers(): Promise<User[] | null> {
  const response = await api.listDemoUsers()
  if (!response.data) {
    throw new Error('Failed to fetch user info')
  }
  return response.data.users
}

export async function createUser(input: { email: string; display_name: string }): Promise<User> {
  const response = await api.createDemoUser({
    body: input
  })
  if (!response.data) {
    throw new Error('Failed to fetch user info')
  }
  return response.data
}

export async function deleteUser(input: string): Promise<void> {
  const response = await api.deleteDemoUser({
    path: { id: input }
  })
  if (!response.data) {
    throw new Error('Failed to fetch user info')
  }
}
