import { afterEach, describe, expect, it, vi } from 'vitest';

import { apiRequest, putSystemClock } from './client';
import { ApiProblemError } from './problem';

describe('BFF API client security controls', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    Object.defineProperty(globalThis, 'document', {
      value: undefined,
      configurable: true,
      writable: true,
    });
  });

  it('always includes credentials and uses same-origin relative paths', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ status: 'ok' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );

    await apiRequest('/healthz');
    expect(fetchSpy).toHaveBeenCalledTimes(1);
    const [url, init] = fetchSpy.mock.calls[0]!;
    expect(url).toBe('/healthz');
    expect(init?.credentials).toBe('include');
    const headers = init?.headers as Headers;
    expect(headers.get('X-CSRF-Token')).toBeNull();
  });

  it('rejects absolute cross-origin or protocol-relative URLs', async () => {
    await expect(apiRequest('https://evil.example/api/v1/me')).rejects.toThrow();
    await expect(apiRequest('//evil.example/api/v1/me')).rejects.toThrow();
  });

  it('attaches X-CSRF-Token automatically on mutating methods', async () => {
    Object.defineProperty(globalThis, 'document', {
      value: { cookie: 'other=1; csrf_token=tok_abc123; another=2' },
      configurable: true,
      writable: true,
    });

    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify({ accepted: true, label: 'ok' }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );

    await apiRequest('/api/v1/security/validate', {
      method: 'POST',
      body: { label: 'ok' },
    });

    const [, init] = fetchSpy.mock.calls[0]!;
    const headers = init?.headers as Headers;
    expect(init?.credentials).toBe('include');
    expect(headers.get('X-CSRF-Token')).toBe('tok_abc123');
    expect(headers.get('Content-Type')).toBe('application/json');
  });

  it('parses RFC 9457 application/problem+json into ApiProblemError', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(
        JSON.stringify({
          type: 'https://datatracker.ietf.org/doc/html/rfc9110#section-15.5.2',
          title: 'Unauthorized',
          status: 401,
          detail: 'valid authentication credentials are required',
          request_id: 'req-123',
        }),
        {
          status: 401,
          headers: { 'Content-Type': 'application/problem+json; charset=utf-8' },
        },
      ),
    );

    await expect(apiRequest('/api/v1/me')).rejects.toSatisfy((err: unknown) => {
      if (!(err instanceof ApiProblemError)) return false;
      return (
        err.problem.status === 401 &&
        err.problem.title === 'Unauthorized' &&
        err.problem.request_id === 'req-123'
      );
    });
  });

  it('sends PUT with credentials and X-CSRF-Token when updating simulated clock', async () => {
    Object.defineProperty(globalThis, 'document', {
      value: { cookie: 'csrf_token=csrf_clock_99' },
      configurable: true,
      writable: true,
    });

    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(
        JSON.stringify({
          reference_time: '16/12/2026 14:30:00',
          real_now: '20/12/2026 20:45:00',
          timezone: 'America/Santiago',
          simulation_enabled: true,
        }),
        { status: 200, headers: { 'Content-Type': 'application/json' } },
      ),
    );

    await putSystemClock({ reference_time: '16/12/2026 14:30:00' });
    const [url, init] = fetchSpy.mock.calls[0]!;
    const headers = init?.headers as Headers;
    expect(url).toBe('/api/v1/system/clock');
    expect(init?.method).toBe('PUT');
    expect(init?.credentials).toBe('include');
    expect(headers.get('X-CSRF-Token')).toBe('csrf_clock_99');
  });
});
