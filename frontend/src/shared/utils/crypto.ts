export interface EncryptedEnvelope {
  v: 1;
  alg: 'AES-256-GCM';
  kdf: 'PBKDF2-SHA256' | 'SESSION-KEY';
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

let cachedSessionKey: CryptoKey | null = null;
let cachedDerivedKeyPromise: Promise<{ key: CryptoKey; salt: string; kdf: 'PBKDF2-SHA256' | 'SESSION-KEY' }> | null = null;

function getSubtle(): SubtleCrypto {
  if (typeof globalThis.crypto === 'undefined' || !globalThis.crypto.subtle) {
    throw new Error('Web Crypto API (crypto.subtle) tidak tersedia di lingkungan ini.');
  }
  return globalThis.crypto.subtle;
}

function toBase64Url(bytes: Uint8Array): string {
  let binary = '';
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i]);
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

async function getSessionOrDerivedKey(
  providedSalt?: string
): Promise<{ key: CryptoKey; salt?: string; kdf: 'PBKDF2-SHA256' | 'SESSION-KEY' }> {
  const subtle = getSubtle();
  const envSecret =
    typeof import.meta !== 'undefined' &&
    import.meta.env &&
    typeof import.meta.env.VITE_SENSITIVE_DATA_SECRET === 'string'
      ? import.meta.env.VITE_SENSITIVE_DATA_SECRET.trim()
      : '';

  if (envSecret.length >= 16) {
    const saltBytes = providedSalt
      ? fromBase64Url(providedSalt)
      : globalThis.crypto.getRandomValues(new Uint8Array(16));
    const saltB64 = providedSalt ?? toBase64Url(saltBytes);
    const enc = new TextEncoder();
    const keyMaterial = await subtle.importKey(
      'raw',
      enc.encode(envSecret),
      { name: 'PBKDF2' },
      false,
      ['deriveKey']
    );
    const derivedKey = await subtle.deriveKey(
      {
        name: 'PBKDF2',
        salt: saltBytes.buffer as ArrayBuffer,
        iterations: 210_000,
        hash: 'SHA-256',
      },
      keyMaterial,
      { name: 'AES-GCM', length: 256 },
      false,
      ['encrypt', 'decrypt']
    );
    return { key: derivedKey, salt: saltB64, kdf: 'PBKDF2-SHA256' };
  }

  if (!cachedSessionKey) {
    cachedSessionKey = await subtle.generateKey(
      { name: 'AES-GCM', length: 256 },
      false,
      ['encrypt', 'decrypt']
    );
  }
  return { key: cachedSessionKey, kdf: 'SESSION-KEY' };
}

export function isEncryptedEnvelope(value: unknown): value is EncryptedEnvelope {
  if (!value || typeof value !== 'object') return false;
  const v = value as Record<string, unknown>;
  return (
    v.v === 1 &&
    v.alg === 'AES-256-GCM' &&
    typeof v.iv === 'string' &&
    typeof v.aad === 'string' &&
    typeof v.ct === 'string' &&
    (v.kdf === 'PBKDF2-SHA256' || v.kdf === 'SESSION-KEY')
  );
}

export async function encryptSensitiveJson<T>(
  data: T,
  context: string
): Promise<EncryptedEnvelope> {
  const subtle = getSubtle();
  const enc = new TextEncoder();
  const iv = globalThis.crypto.getRandomValues(new Uint8Array(12));
  const { key, salt, kdf } = await getSessionOrDerivedKey();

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
    kdf,
    iv: toBase64Url(iv),
    ...(salt ? { salt } : {}),
    aad: context,
    ct: toBase64Url(new Uint8Array(ciphertextBuf)),
  };
}

export async function decryptSensitiveJson<T>(
  envelope: EncryptedEnvelope,
  expectedContext: string
): Promise<T> {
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

  const { key } = await getSessionOrDerivedKey(envelope.salt);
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
