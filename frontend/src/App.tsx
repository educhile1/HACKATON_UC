import { useEffect, useState } from 'react';

import { getHealthz, getReadyz } from './api/client';
import { loadRuntimeConfig, type RuntimeConfig } from './config/runtimeConfig';
import { JefaDashboard } from './JefaDashboard';
import { QaPanel } from './QaPanel';
import { SecretariaPanel } from './SecretariaPanel';

type AppMode = 'ingreso' | 'secretaria' | 'jefa' | 'qa';
type ProbeStatus = 'loading' | 'ok' | 'error';

export function App() {
  const [mode, setMode] = useState<AppMode>('ingreso');
  const [config, setConfig] = useState<RuntimeConfig | null>(null);
  const [health, setHealth] = useState<ProbeStatus>('loading');
  const [ready, setReady] = useState<ProbeStatus>('loading');

  useEffect(() => {
    let active = true;
    void loadRuntimeConfig().then((cfg) => {
      if (!active) return;
      setConfig(cfg);
    });
    void getHealthz()
      .then(() => {
        if (active) setHealth('ok');
      })
      .catch(() => {
        if (active) setHealth('error');
      });
    void getReadyz()
      .then(() => {
        if (active) setReady('ok');
      })
      .catch(() => {
        if (active) setReady('error');
      });
    return () => {
      active = false;
    };
  }, []);

  const badgeClass = (status: ProbeStatus) =>
    status === 'ok' ? 'badge badge-ok' : status === 'error' ? 'badge badge-err' : 'badge badge-warn';

  const subtitle =
    mode === 'qa'
      ? 'Modo QA · Ejecutor en vivo de casos de aceptación CA1 a CA5'
      : mode === 'jefa'
        ? 'Dashboard de la Jefa del Centro · Métricas en tiempo real, auditoría R5 y recordatorios R7'
        : mode === 'secretaria'
          ? 'Agenda secretaria 16/12/2026 · Admisión Ambulatoria por Boxes'
          : 'Agenda Ambulatoria No-Show · Norma Técnica N°231 · Selecciona tu perfil';

  const wide = mode === 'jefa' || mode === 'secretaria';

  return (
    <div className="app-shell">
      <header className="hero-banner">
        <div className={wide ? 'container container-wide' : 'container'}>
          <div className="hero-top">
            <div>
              <span className="hero-kicker">Red de Salud Ambulatoria · Chile</span>
              <h1>{config?.appName ?? 'Aurora Salud'}</h1>
              <p className="hero-subtitle">{subtitle}</p>
            </div>
            <div className="hero-status">
              <div className="status-pill">
                <span>API Go</span>
                <span className={badgeClass(health)}>{health.toUpperCase()}</span>
              </div>
              <div className="status-pill">
                <span>PostgreSQL</span>
                <span className={badgeClass(ready)}>{ready.toUpperCase()}</span>
              </div>
            </div>
          </div>
        </div>
      </header>

      <main className={wide ? 'container container-wide main-area' : 'container main-area'}>
        {mode === 'ingreso' ? (
          <section className="mode-grid">
            <article className="card mode-card mode-featured mode-navy">
              <div>
                <div className="mode-icon icon-navy" aria-hidden="true">
                  <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                    <rect x="3" y="4" width="18" height="18" rx="2" />
                    <path d="M16 2v4M8 2v4M3 10h18" />
                  </svg>
                </div>
                <span className="badge badge-ok">Disponible</span>
                <h2>Modo Secretaria</h2>
                <p className="kv">
                  Agenda diaria por boxes (<code>B1..B8</code>), gestión de estados R1, liberación R2
                  y ofertas R5.
                </p>
              </div>
              <div className="actions">
                <button type="button" onClick={() => setMode('secretaria')}>
                  Ingresar a Agenda →
                </button>
              </div>
            </article>

            <article className="card mode-card mode-featured mode-teal">
              <div>
                <div className="mode-icon icon-teal" aria-hidden="true">
                  <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                    <path d="M3 3v18h18" />
                    <rect x="7" y="10" width="3" height="7" />
                    <rect x="12" y="6" width="3" height="11" />
                    <rect x="17" y="13" width="3" height="4" />
                  </svg>
                </div>
                <span className="badge badge-ok">Disponible</span>
                <h2>Modo Jefa</h2>
                <p className="kv">
                  Dashboard gráfico en tiempo real: liberados, recuperados, pérdidas, auditoría R5 y
                  recordatorios R7.
                </p>
              </div>
              <div className="actions">
                <button type="button" className="btn-teal" onClick={() => setMode('jefa')}>
                  Ingresar a Dashboard →
                </button>
              </div>
            </article>

            <article className="card mode-card mode-featured mode-navy">
              <div>
                <div className="mode-icon icon-navy" aria-hidden="true">
                  <svg width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                    <path d="M9 11l3 3L22 4" />
                    <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />
                  </svg>
                </div>
                <span className="badge badge-ok">Disponible</span>
                <h2>Modo QA</h2>
                <p className="kv">
                  Ejecuta y verifica los casos de aceptación <strong>CA1 a CA5</strong> directamente
                  contra cada servicio REST.
                </p>
              </div>
              <div className="actions">
                <button type="button" onClick={() => setMode('qa')}>
                  Ingresar a Modo QA →
                </button>
              </div>
            </article>
          </section>
        ) : mode === 'secretaria' ? (
          <SecretariaPanel onBack={() => setMode('ingreso')} />
        ) : mode === 'jefa' ? (
          <JefaDashboard onBack={() => setMode('ingreso')} />
        ) : (
          <QaPanel onBack={() => setMode('ingreso')} />
        )}
      </main>
    </div>
  );
}
