import { readCsrfToken } from '../security/csrf';
import { ApiProblemError, parseProblemResponse } from './problem';
import type { paths } from './schema';

export type HealthResponse = paths['/healthz']['get']['responses']['200']['content']['application/json'];
export type ReadyResponse = paths['/readyz']['get']['responses']['200']['content']['application/json'];
export type MeResponse = paths['/api/v1/me']['get']['responses']['200']['content']['application/json'];
export type ValidateRequest = paths['/api/v1/security/validate']['post']['requestBody']['content']['application/json'];
export type ValidateResponse =
  paths['/api/v1/security/validate']['post']['responses']['200']['content']['application/json'];
export type SystemClockResponse =
  paths['/api/v1/system/clock']['get']['responses']['200']['content']['application/json'];
export type UpdateSystemClockRequest =
  paths['/api/v1/system/clock']['put']['requestBody']['content']['application/json'];

const MUTATING_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE']);

function assertRelativePath(path: string): void {
  if (!path.startsWith('/') || path.startsWith('//')) {
    throw new Error('API client only permits same-origin relative paths.');
  }
}

export interface RequestOptions {
  readonly method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  readonly body?: unknown;
  readonly signal?: AbortSignal;
}

/**
 * Same-origin HTTP client aligned with BFF pattern (RFC 9700 / RFC 10017):
 * - Always sends credentials: 'include' (HttpOnly session cookies)
 * - Never persists tokens in browser Web Storage
 * - Automatically sends X-CSRF-Token on mutating HTTP methods
 * - Parses RFC 9457 (application/problem+json) errors
 */
export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  assertRelativePath(path);
  const method = options.method ?? 'GET';
  const headers = new Headers({
    Accept: 'application/json, application/problem+json',
  });

  if (options.body !== undefined) {
    headers.set('Content-Type', 'application/json');
  }

  if (MUTATING_METHODS.has(method)) {
    const csrf = readCsrfToken();
    if (csrf) {
      headers.set('X-CSRF-Token', csrf);
    }
  }

  const res = await fetch(path, {
    method,
    headers,
    credentials: 'include',
    cache: 'no-store',
    body: options.body !== undefined ? JSON.stringify(options.body) : undefined,
    signal: options.signal,
  });

  if (!res.ok) {
    const problem = await parseProblemResponse(res);
    throw new ApiProblemError(problem);
  }

  return (await res.json()) as T;
}

export function getHealthz(signal?: AbortSignal): Promise<HealthResponse> {
  return apiRequest<HealthResponse>('/healthz', { signal });
}

export function getReadyz(signal?: AbortSignal): Promise<ReadyResponse> {
  return apiRequest<ReadyResponse>('/readyz', { signal });
}

export function getMe(apiBasePath: string = '/api/v1', signal?: AbortSignal): Promise<MeResponse> {
  return apiRequest<MeResponse>(`${apiBasePath}/me`, { signal });
}

export function postSecurityValidate(
  payload: ValidateRequest,
  apiBasePath: string = '/api/v1',
  signal?: AbortSignal,
): Promise<ValidateResponse> {
  return apiRequest<ValidateResponse>(`${apiBasePath}/security/validate`, {
    method: 'POST',
    body: payload,
    signal,
  });
}

export function getSystemClock(
  apiBasePath: string = '/api/v1',
  signal?: AbortSignal,
): Promise<SystemClockResponse> {
  return apiRequest<SystemClockResponse>(`${apiBasePath}/system/clock`, { signal });
}

export function putSystemClock(
  payload: UpdateSystemClockRequest,
  apiBasePath: string = '/api/v1',
  signal?: AbortSignal,
): Promise<SystemClockResponse> {
  return apiRequest<SystemClockResponse>(`${apiBasePath}/system/clock`, {
    method: 'PUT',
    body: payload,
    signal,
  });
}
