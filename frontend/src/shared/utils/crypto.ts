export interface EncryptedEnvelope {
  v: 1;
  alg: 'AES-256-GCM';
  kdf: 'SESSION-KEY';
  iv: string;
  salt?: string;
  aad: string;
  ct: string;
}

const SENSITIVE_KEY_PATTERNS = [
  'x-api-key',
  'api_key',
  'apikey',
  'authorization',
  'password',
  'secret',
  'token',
  'payment_link_url',
  'reference_number',
  'proof_file_path',
  'phone',
  'email',
];

const KEY_DB_NAME = 'sewerp-secure-keys';
const KEY_STORE_NAME = 'keys';
const KEY_ID = 'sensitive-data-key';

let keyPromise: Promise<CryptoKey> | null = null;

function getSubtle(): SubtleCrypto {
  if (typeof globalThis.crypto === 'undefined' || !globalThis.crypto.subtle) {
    throw new Error('Web Crypto API (crypto.subtle) tidak tersedia di lingkungan ini.');
  }
  return globalThis.crypto.subtle;
}

function toBase64Url(bytes: Uint8Array): string {
  let binary = '';
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i] ?? 0);
  }
  return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function fromBase64Url(str: string): Uint8Array {
  const padded = str.replace(/-/g, '+').replace(/_/g, '/') + '==='.slice((str.length + 3) % 4);
  const binary = atob(padded);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
}

function openKeyDb(): Promise<IDBDatabase | null> {
  if (typeof indexedDB === 'undefined') return Promise.resolve(null);
  return new Promise((resolve) => {
    try {
      const request = indexedDB.open(KEY_DB_NAME, 1);
      request.onupgradeneeded = () => {
        const db = request.result;
        if (!db.objectStoreNames.contains(KEY_STORE_NAME)) {
          db.createObjectStore(KEY_STORE_NAME);
        }
      };
      request.onsuccess = () => resolve(request.result);
      request.onerror = () => resolve(null);
      request.onblocked = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

function idbGet(db: IDBDatabase, key: string): Promise<CryptoKey | null> {
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(KEY_STORE_NAME, 'readonly');
      const request = tx.objectStore(KEY_STORE_NAME).get(key);
      request.onsuccess = () => resolve((request.result as CryptoKey | undefined) ?? null);
      request.onerror = () => resolve(null);
    } catch {
      resolve(null);
    }
  });
}

function idbPut(db: IDBDatabase, key: string, value: CryptoKey): Promise<boolean> {
  return new Promise((resolve) => {
    try {
      const tx = db.transaction(KEY_STORE_NAME, 'readwrite');
      tx.objectStore(KEY_STORE_NAME).put(value, key);
      tx.oncomplete = () => resolve(true);
      tx.onerror = () => resolve(false);
      tx.onabort = () => resolve(false);
    } catch {
      resolve(false);
    }
  });
}

async function loadOrCreatePersistentKey(): Promise<CryptoKey | null> {
  const db = await openKeyDb();
  if (!db) return null;
  try {
    const existing = await idbGet(db, KEY_ID);
    if (existing) return existing;

    const subtle = getSubtle();
    const generated = await subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
    const stored = await idbPut(db, KEY_ID, generated);
    return stored ? generated : null;
  } catch {
    return null;
  } finally {
    db.close();
  }
}

async function getEncryptionKey(): Promise<CryptoKey> {
  if (!keyPromise) {
    keyPromise = (async () => {
      const persistent = await loadOrCreatePersistentKey();
      if (persistent) return persistent;
      const subtle = getSubtle();
      return subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt']);
    })();
  }
  try {
    return await keyPromise;
  } catch (error) {
    keyPromise = null;
    throw error;
  }
}

export function isEncryptedEnvelope(value: unknown): value is EncryptedEnvelope {
  if (!value || typeof value !== 'object') return false;
  const v = value as Record<string, unknown>;
  return (
    v['v'] === 1 &&
    v['alg'] === 'AES-256-GCM' &&
    typeof v['iv'] === 'string' &&
    typeof v['aad'] === 'string' &&
    typeof v['ct'] === 'string' &&
    v['kdf'] === 'SESSION-KEY'
  );
}

export async function encryptSensitiveJson<T>(data: T, context: string): Promise<EncryptedEnvelope> {
  const subtle = getSubtle();
  const enc = new TextEncoder();
  const iv = globalThis.crypto.getRandomValues(new Uint8Array(12));
  const key = await getEncryptionKey();

  const plaintext = enc.encode(JSON.stringify(data));
  const aadBytes = enc.encode(context);

  const ciphertextBuf = await subtle.encrypt(
    {
      name: 'AES-GCM',
      iv: iv.buffer as ArrayBuffer,
      additionalData: aadBytes.buffer as ArrayBuffer,
      tagLength: 128,
    },
    key,
    plaintext.buffer as ArrayBuffer
  );

  return {
    v: 1,
    alg: 'AES-256-GCM',
    kdf: 'SESSION-KEY',
    iv: toBase64Url(iv),
    aad: context,
    ct: toBase64Url(new Uint8Array(ciphertextBuf)),
  };
}

export async function decryptSensitiveJson<T>(envelope: EncryptedEnvelope, expectedContext: string): Promise<T> {
  if (!isEncryptedEnvelope(envelope)) {
    throw new Error('Format EncryptedEnvelope tidak valid.');
  }
  if (envelope.aad !== expectedContext) {
    throw new Error('Context binding (AAD) tidak cocok.');
  }
  const subtle = getSubtle();
  const enc = new TextEncoder();
  const dec = new TextDecoder();
  const iv = fromBase64Url(envelope.iv);
  const ct = fromBase64Url(envelope.ct);
  const aadBytes = enc.encode(expectedContext);
  const key = await getEncryptionKey();

  const plainBuf = await subtle.decrypt(
    {
      name: 'AES-GCM',
      iv: iv.buffer as ArrayBuffer,
      additionalData: aadBytes.buffer as ArrayBuffer,
      tagLength: 128,
    },
    key,
    ct.buffer as ArrayBuffer
  );

  return JSON.parse(dec.decode(plainBuf)) as T;
}

export function maskSensitiveValue(value: string | null | undefined, keepLast = 4): string {
  if (!value) return '-';
  const trimmed = value.trim();
  if (trimmed.length === 0) return '-';
  if (trimmed.length <= keepLast) return '••••';
  return `••••${trimmed.slice(-keepLast)}`;
}

function isSensitiveKey(key: string): boolean {
  const normalized = key.toLowerCase();
  return SENSITIVE_KEY_PATTERNS.some((pattern) => normalized.includes(pattern));
}

export function redactSensitiveFields<T>(input: T): T {
  if (input === null || input === undefined) return input;
  if (Array.isArray(input)) {
    return input.map((item) => redactSensitiveFields(item)) as unknown as T;
  }
  if (typeof input === 'object') {
    const out: Record<string, unknown> = {};
    for (const [k, v] of Object.entries(input as Record<string, unknown>)) {
      if (isSensitiveKey(k)) {
        out[k] = typeof v === 'string' ? maskSensitiveValue(v, 4) : '[REDACTED]';
      } else {
        out[k] = redactSensitiveFields(v);
      }
    }
    return out as T;
  }
  return input;
}
