import { type FormEvent, useCallback, useEffect, useState } from 'react';

import {
  getHealthz,
  getMe,
  getReadyz,
  getSystemClock,
  postSecurityValidate,
  putSystemClock,
  type MeResponse,
  type SystemClockResponse,
  type ValidateResponse,
} from './api/client';
import { ApiProblemError, type ProblemDetail } from './api/problem';
import { loadRuntimeConfig, type RuntimeConfig } from './config/runtimeConfig';

type ProbeStatus = 'loading' | 'ok' | 'error';

export function App() {
  const [config, setConfig] = useState<RuntimeConfig | null>(null);
  const [health, setHealth] = useState<ProbeStatus>('loading');
  const [ready, setReady] = useState<ProbeStatus>('loading');
  const [me, setMe] = useState<MeResponse | null>(null);
  const [meProblem, setMeProblem] = useState<ProblemDetail | null>(null);

  const [label, setLabel] = useState('');
  const [validateResult, setValidateResult] = useState<ValidateResponse | null>(null);
  const [validateProblem, setValidateProblem] = useState<ProblemDetail | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [clockState, setClockState] = useState<SystemClockResponse | null>(null);
  const [clockInput, setClockInput] = useState('16/12/2026 12:00:00');
  const [clockProblem, setClockProblem] = useState<ProblemDetail | null>(null);
  const [clockSaving, setClockSaving] = useState(false);

  const refreshStatus = useCallback(async (cfg: RuntimeConfig) => {
    setHealth('loading');
    setReady('loading');
    setMe(null);
    setMeProblem(null);

    try {
      await getHealthz();
      setHealth('ok');
    } catch {
      setHealth('error');
    }

    try {
      await getReadyz();
      setReady('ok');
    } catch {
      setReady('error');
    }

    try {
      const profile = await getMe(cfg.apiBasePath);
      setMe(profile);
    } catch (err) {
      if (err instanceof ApiProblemError) {
        setMeProblem(err.problem);
      } else {
        setMeProblem({ type: 'about:blank', title: 'Connection Error', status: 0 });
      }
    }

    try {
      const clk = await getSystemClock(cfg.apiBasePath);
      setClockState(clk);
      setClockProblem(null);
    } catch (err) {
      if (err instanceof ApiProblemError) {
        setClockProblem(err.problem);
      }
    }
  }, []);

  useEffect(() => {
    let active = true;
    void loadRuntimeConfig().then((cfg) => {
      if (!active) return;
      setConfig(cfg);
      void refreshStatus(cfg);
    });
    return () => {
      active = false;
    };
  }, [refreshStatus]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!config) return;
    setSubmitting(true);
    setValidateResult(null);
    setValidateProblem(null);
    try {
      const res = await postSecurityValidate({ label }, config.apiBasePath);
      setValidateResult(res);
    } catch (err) {
      if (err instanceof ApiProblemError) {
        setValidateProblem(err.problem);
      } else {
        setValidateProblem({ type: 'about:blank', title: 'Request Error', status: 0 });
      }
    } finally {
      setSubmitting(false);
    }
  }

  async function handleClockUpdate(nextValue: string) {
    if (!config) return;
    setClockSaving(true);
    setClockProblem(null);
    try {
      const updated = await putSystemClock({ reference_time: nextValue }, config.apiBasePath);
      setClockState(updated);
    } catch (err) {
      if (err instanceof ApiProblemError) {
        setClockProblem(err.problem);
      } else {
        setClockProblem({ type: 'about:blank', title: 'Request Error', status: 0 });
      }
    } finally {
      setClockSaving(false);
    }
  }

  const badgeClass = (status: ProbeStatus) =>
    status === 'ok' ? 'badge badge-ok' : status === 'error' ? 'badge badge-err' : 'badge badge-warn';

  return (
    <main className="container">
      <header className="header">
        <h1>{config?.appName ?? 'HACKATON_UC Portal'}</h1>
        <p className="subtitle">
          Frontend estático endurecido (React 19.3.1 + Vite 8.4.4 + TS) · Patrón BFF · Portable AWS / GCP / OCI
        </p>
      </header>

      <section className="grid">
        <article className="card">
          <h2>Estado del Backend Go</h2>
          <p className="kv">
            Liveness (<code>/healthz</code>): <span className={badgeClass(health)}>{health.toUpperCase()}</span>
          </p>
          <p className="kv">
            Readiness DB TLS 1.3 PQC (<code>/readyz</code>):{' '}
            <span className={badgeClass(ready)}>{ready.toUpperCase()}</span>
          </p>
          <div className="actions">
            <button
              type="button"
              className="button-secondary"
              disabled={!config}
              onClick={() => {
                if (config) void refreshStatus(config);
              }}
            >
              Reverificar
            </button>
          </div>
        </article>

        <article className="card">
          <h2>Configuración Runtime (/config.json)</h2>
          <p className="kv">
            Entorno: <strong>{config?.environment ?? 'cargando...'}</strong>
          </p>
          <p className="kv">
            Perfil Auth: <strong>{config?.authMode ?? 'cargando...'}</strong>
          </p>
          <p className="kv">
            Rutas relativas: <code>{config?.apiBasePath ?? '/api/v1'}</code> ·{' '}
            <code>{config?.authBasePath ?? '/auth'}</code>
          </p>
        </article>
      </section>

      <section className="card">
        <h2>Sesión Autenticada (GET /api/v1/me)</h2>
        {me ? (
          <pre>{JSON.stringify(me, null, 2)}</pre>
        ) : meProblem ? (
          <div className="problem-box">
            <strong>
              HTTP {meProblem.status} — {meProblem.title}
            </strong>
            {meProblem.detail ? <div>{meProblem.detail}</div> : null}
            {meProblem.request_id ? (
              <div>
                request_id: <code>{meProblem.request_id}</code>
              </div>
            ) : null}
          </div>
        ) : (
          <p className="kv">Consultando sesión...</p>
        )}
        <div className="actions">
          <a className="link-btn" href={`${config?.authBasePath ?? '/auth'}/login`}>
            Iniciar sesión (BFF)
          </a>
        </div>
      </section>

      <section className="card">
        <h2>Prueba de Contrato Estricto (POST /api/v1/security/validate)</h2>
        <form className="form-row" onSubmit={(e) => void handleSubmit(e)}>
          <input
            type="text"
            value={label}
            onChange={(e) => setLabel(e.target.value)}
            placeholder="Etiqueta de prueba (1-120 caracteres)"
            maxLength={120}
            aria-label="Etiqueta de prueba"
          />
          <button type="submit" disabled={submitting || !config}>
            {submitting ? 'Enviando...' : 'Validar'}
          </button>
        </form>
        {validateResult ? <pre>{JSON.stringify(validateResult, null, 2)}</pre> : null}
        {validateProblem ? (
          <div className="problem-box">
            <strong>
              HTTP {validateProblem.status} — {validateProblem.title}
            </strong>
            {validateProblem.detail ? <div>{validateProblem.detail}</div> : null}
            {validateProblem.request_id ? (
              <div>
                request_id: <code>{validateProblem.request_id}</code>
              </div>
            ) : null}
          </div>
        ) : null}
      </section>

      <section className="card">
        <h2>Reloj de Simulación (America/Santiago)</h2>
        {clockState ? (
          <pre>{JSON.stringify(clockState, null, 2)}</pre>
        ) : (
          <p className="kv">Requiere sesión autenticada para leer/actualizar el reloj de negocio.</p>
        )}
        <form
          className="form-row"
          onSubmit={(e) => {
            e.preventDefault();
            void handleClockUpdate(clockInput);
          }}
        >
          <input
            type="text"
            value={clockInput}
            onChange={(e) => setClockInput(e.target.value)}
            placeholder="DD/MM/YYYY HH:MM:SS"
            aria-label="Fecha y hora de simulación"
          />
          <button type="submit" disabled={clockSaving || !config}>
            {clockSaving ? 'Guardando...' : 'Aplicar fecha'}
          </button>
          <button
            type="button"
            className="button-secondary"
            disabled={clockSaving || !config}
            onClick={() => {
              setClockInput('16/12/2026 12:00:00');
              void handleClockUpdate('16/12/2026 12:00:00');
            }}
          >
            Restablecer
          </button>
        </form>
        {clockProblem ? (
          <div className="problem-box">
            <strong>
              HTTP {clockProblem.status} — {clockProblem.title}
            </strong>
            {clockProblem.detail ? <div>{clockProblem.detail}</div> : null}
          </div>
        ) : null}
      </section>
    </main>
  );
}
