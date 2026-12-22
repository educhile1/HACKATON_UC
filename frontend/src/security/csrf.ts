const DEFAULT_CSRF_COOKIE = 'csrf_token';

/**
 * Reads the non-HttpOnly double-submit CSRF cookie solely to populate the
 * X-CSRF-Token request header on state-changing BFF requests.
 * Session/access tokens live exclusively in HttpOnly cookies managed by Go BFF.
 */
export function readCsrfToken(cookieName: string = DEFAULT_CSRF_COOKIE): string | null {
  if (typeof document === 'undefined' || !document.cookie) {
    return null;
  }
  const prefix = `${cookieName}=`;
  const parts = document.cookie.split(';');
  for (const part of parts) {
    const trimmed = part.trim();
    if (trimmed.startsWith(prefix)) {
      const raw = trimmed.slice(prefix.length);
      try {
        return raw.length > 0 ? decodeURIComponent(raw) : null;
      } catch {
        return null;
      }
    }
  }
  return null;
}
