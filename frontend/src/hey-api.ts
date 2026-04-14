import type { CreateClientConfig } from './client/client.gen';
import { getBearerToken } from "@/composables/useOidc";

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseURL: '/api',
  async auth() {
    try {
      const token = await getBearerToken();
      console.log({token});
      
      return token ?? undefined;
    } finally {
      return undefined;
    }
  },  
});