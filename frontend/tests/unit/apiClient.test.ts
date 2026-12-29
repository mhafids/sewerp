import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { apiClient, generateIdempotencyKey, getAccessToken, setAccessToken } from '@/shared/APIs/client';
import { API_ENDPOINTS } from '@/shared/APIs/endpoints';
import { ProblemDetailsException } from '@/shared/APIs/types';

function jsonResponse(body: unknown, status = 200, contentType = 'application/json') {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': contentType },
  });
}

describe('apiClient', () => {
  beforeEach(() => {
    setAccessToken(null);
  });

  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('builds query params, auth header, JSON content type, and preserves custom idempotency key', async () => {
    setAccessToken('token-1');
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: { ok: true } }));
    vi.stubGlobal('fetch', fetchMock);

    const res = await apiClient<{ data: { ok: boolean } }>('/api/v1/items?existing=1', {
      method: 'POST',
      params: { q: 'kaos', page: 2, active: true, skip: undefined },
      idempotent: true,
      headers: { 'Idempotency-Key': 'custom-key' },
      body: JSON.stringify({ name: 'A' }),
    });

    expect(res).toEqual({ data: { ok: true } });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/v1/items?existing=1&q=kaos&page=2&active=true');
    const headers = init.headers as Headers;
    expect(headers.get('Authorization')).toBe('Bearer token-1');
    expect(headers.get('Content-Type')).toBe('application/json');
    expect(headers.get('Idempotency-Key')).toBe('custom-key');
  });

  it('generates an RFC 9562 UUIDv7 idempotency key when none is supplied', async () => {
    const fetchMock = vi.fn().mockResolvedValue(new Response(null, { status: 204 }));
    vi.stubGlobal('fetch', fetchMock);

    const res = await apiClient('/api/v1/items', { method: 'POST', idempotent: true });
    expect(res).toEqual({ data: {} });
    const headers = fetchMock.mock.calls[0][1].headers as Headers;
    const key = headers.get('Idempotency-Key') ?? '';
    expect(key).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
    expect(generateIdempotencyKey()).not.toBe(generateIdempotencyKey());
  });

  it('omits Content-Type for FormData bodies', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: {} }));
    vi.stubGlobal('fetch', fetchMock);
    const form = new FormData();
    form.append('file', 'x');

    await apiClient('/api/v1/upload', { method: 'POST', body: form });
    const headers = fetchMock.mock.calls[0][1].headers as Headers;
    expect(headers.has('Content-Type')).toBe(false);
  });

  it('maps ProblemDetails JSON errors into ProblemDetailsException', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse(
          {
            title: 'Validasi gagal',
            status: 422,
            detail: 'Nama wajib diisi',
            code: 'VALIDATION',
            invalid_params: [{ name: 'name', reason: 'required' }],
          },
          422,
          'application/problem+json'
        )
      )
    );

    await expect(apiClient('/api/v1/items')).rejects.toMatchObject({
      name: 'ProblemDetailsException',
      message: 'Nama wajib diisi',
      problem: {
        title: 'Validasi gagal',
        status: 422,
        code: 'VALIDATION',
        invalid_params: [{ name: 'name', reason: 'required' }],
      },
    });
  });

  it('maps non-JSON error responses and network failures to ProblemDetailsException', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(new Response('Server down', { status: 503, statusText: 'Service Unavailable' }))
        .mockRejectedValueOnce(new TypeError('network'))
    );

    await expect(apiClient('/api/v1/a')).rejects.toMatchObject({
      problem: { status: 503, detail: 'Server down', title: 'Terjadi Kesalahan' },
    });
    await expect(apiClient('/api/v1/b')).rejects.toMatchObject({
      problem: { status: 0, title: 'Kesalahan Jaringan' },
    });
  });

  it('rejects malformed JSON and empty JSON payloads with explicit errors', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce(
          new Response('{not-json', { status: 200, headers: { 'Content-Type': 'application/json' } })
        )
        .mockResolvedValueOnce(new Response('', { status: 200, headers: { 'Content-Type': 'application/json' } }))
    );

    await expect(apiClient('/api/v1/a')).rejects.toMatchObject({
      problem: { title: 'Respons Tidak Valid', status: 200 },
    });
    await expect(apiClient('/api/v1/b')).rejects.toMatchObject({
      problem: { title: 'Respons Tidak Valid', status: 200 },
    });
  });

  it('returns non-JSON success bodies as text', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('<html>ok</html>', { status: 200 })));
    await expect(apiClient('/page')).resolves.toEqual({ data: '<html>ok</html>' });
  });

  it('retries once after 401 when refresh succeeds, using the new access token', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url === API_ENDPOINTS.REFRESH) {
        return jsonResponse({ data: { tokens: { access_token: 'fresh-token' } } });
      }
      const auth = new Headers(init?.headers).get('Authorization');
      if (auth === 'Bearer fresh-token') {
        return jsonResponse({ data: { ok: true } });
      }
      return jsonResponse({ title: 'Unauthorized', status: 401 }, 401);
    });
    vi.stubGlobal('fetch', fetchMock);

    const result = await apiClient<{ data: { ok: boolean } }>('/api/v1/protected');
    expect(result).toEqual({ data: { ok: true } });
    expect(getAccessToken()).toBe('fresh-token');
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it('dispatches logout and clears token when refresh fails or returns no token', async () => {
    const listener = vi.fn();
    window.addEventListener('sewerp:logout', listener);

    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        if (String(input) === API_ENDPOINTS.REFRESH) {
          return jsonResponse({ title: 'Refresh invalid' }, 401);
        }
        return jsonResponse({ title: 'Unauthorized', status: 401 }, 401);
      })
    );
    setAccessToken('old');

    await expect(apiClient('/api/v1/protected')).rejects.toBeInstanceOf(ProblemDetailsException);
    expect(getAccessToken()).toBeNull();
    expect(listener).toHaveBeenCalledTimes(1);
    window.removeEventListener('sewerp:logout', listener);
  });

  it('maps network failures during the 401 retry to a network ProblemDetailsException', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url === API_ENDPOINTS.REFRESH) {
        return jsonResponse({ data: { tokens: { access_token: 'fresh' } } });
      }
      const auth = new Headers(init?.headers).get('Authorization');
      if (auth === 'Bearer fresh') throw new TypeError('offline');
      return jsonResponse({ title: 'Unauthorized', status: 401 }, 401);
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(apiClient('/api/v1/protected')).rejects.toMatchObject({
      problem: { status: 0, title: 'Kesalahan Jaringan' },
    });
  });

  it('shares a single refresh request across concurrent 401 responses', async () => {
    let refreshCount = 0;
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url === API_ENDPOINTS.REFRESH) {
        refreshCount += 1;
        await new Promise((resolve) => setTimeout(resolve, 5));
        return jsonResponse({ data: { tokens: { access_token: 'shared-token' } } });
      }
      const auth = new Headers(init?.headers).get('Authorization');
      if (auth === 'Bearer shared-token') return jsonResponse({ data: { url } });
      return jsonResponse({ title: 'Unauthorized', status: 401 }, 401);
    });
    vi.stubGlobal('fetch', fetchMock);

    const [a, b] = await Promise.all([apiClient('/api/v1/a'), apiClient('/api/v1/b')]);
    expect(refreshCount).toBe(1);
    expect(a).toEqual({ data: { url: '/api/v1/a' } });
    expect(b).toEqual({ data: { url: '/api/v1/b' } });
  });
});
