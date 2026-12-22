export interface RuntimeConfig {
  readonly appName: string;
  readonly environment: string;
  readonly authMode: string;
  readonly apiBasePath: string;
  readonly authBasePath: string;
}

const DEFAULT_CONFIG: RuntimeConfig = {
  appName: 'HACKATON_UC Portal',
  environment: 'local',
  authMode: 'bff',
  apiBasePath: '/api/v1',
  authBasePath: '/auth',
};

function isRelativePath(value: unknown): value is string {
  return typeof value === 'string' && value.startsWith('/') && !value.startsWith('//');
}

export async function loadRuntimeConfig(): Promise<RuntimeConfig> {
  try {
    const res = await fetch('/config.json', {
      method: 'GET',
      cache: 'no-store',
      credentials: 'same-origin',
    });
    if (!res.ok) {
      return DEFAULT_CONFIG;
    }
    const data: unknown = await res.json();
    if (typeof data !== 'object' || data === null) {
      return DEFAULT_CONFIG;
    }
    const rec = data as Record<string, unknown>;
    return {
      appName: typeof rec.appName === 'string' && rec.appName.length > 0 ? rec.appName : DEFAULT_CONFIG.appName,
      environment: typeof rec.environment === 'string' ? rec.environment : DEFAULT_CONFIG.environment,
      authMode: typeof rec.authMode === 'string' ? rec.authMode : DEFAULT_CONFIG.authMode,
      apiBasePath: isRelativePath(rec.apiBasePath) ? rec.apiBasePath : DEFAULT_CONFIG.apiBasePath,
      authBasePath: isRelativePath(rec.authBasePath) ? rec.authBasePath : DEFAULT_CONFIG.authBasePath,
    };
  } catch {
    return DEFAULT_CONFIG;
  }
}
