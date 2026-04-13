/**
 * crypto.js — Web Crypto API + bound session signatures (ES module)
 */

const DB_NAME = 'crypto-keys'
const STORE_NAME = 'keys'

// ── IndexedDB helpers ──────────────────────────────────────────────────────────
function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, 1)
    req.onupgradeneeded = () => req.result.createObjectStore(STORE_NAME)
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
}

