import { useEffect, useState } from 'react';

import { getHealthz, getReadyz } from './api/client';
import { BrandLogo } from './BrandLogo';
import { JefaDashboard } from './JefaDashboard';
import { QaPanel } from './QaPanel';
import { SecretariaPanel } from './SecretariaPanel';

type AppMode = 'ingreso' | 'secretaria' | 'jefa' | 'qa';
type ProbeStatus = 'loading' | 'ok' | 'error';

function statusPillClass(status: ProbeStatus): string {
  if (status === 'ok') return 'status-pill status-pill-ok';
  if (status === 'error') return 'status-pill status-pill-err';
  return 'status-pill status-pill-warn';
}

function statusPillText(label: string, status: ProbeStatus): string {
  if (status === 'ok') return `✓ ${label} OK`;
  if (status === 'error') return `✕ ${label} Error`;
  return `● ${label} ...`;
}

const MODE_LABELS: Record<AppMode, string> = {
  ingreso: 'Portal de Acceso',
  secretaria: 'Agenda Secretaria',
  jefa: 'Dashboard Jefa del Centro',
  qa: 'Modo QA',
};

export function App() {
  const [mode, setMode] = useState<AppMode>('ingreso');
  const [health, setHealth] = useState<ProbeStatus>('loading');
  const [ready, setReady] = useState<ProbeStatus>('loading');

  useEffect(() => {
    let active = true;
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

  const wide = mode === 'jefa' || mode === 'secretaria' || mode === 'qa';

  return (
    <div className="app-shell">
      <header className="aurora-navbar">
        <div className="navbar-inner">
          <div className="navbar-brand-group">
            <BrandLogo onClick={() => setMode('ingreso')} />
            <span className="navbar-divider" aria-hidden="true" />
            <span className="navbar-context">{MODE_LABELS[mode]}</span>
          </div>

          <div className="navbar-actions">
            {mode !== 'ingreso' ? (
              <button
                type="button"
                className="btn-nav-back"
                onClick={() => setMode('ingreso')}
              >
                <span aria-hidden="true">←</span>
                <span>Inicio</span>
              </button>
            ) : null}

            <div className="nav-status" aria-label="Estado de servicios">
              <span className={statusPillClass(health)}>{statusPillText('API', health)}</span>
              <span className={statusPillClass(ready)}>{statusPillText('BD', ready)}</span>
            </div>
          </div>
        </div>
      </header>

      <main className="main-area">
        <div className={wide ? 'container container-wide' : 'container'}>
          {mode === 'ingreso' ? (
            <>
              <section className="portal-hero">
                <div className="portal-hero-text">
                  <span className="portal-kicker">Red de Salud Ambulatoria · Chile</span>
                  <h1>Gestión de Agenda Ambulatoria y Lista de Espera</h1>
                  <p>
                    Plataforma clínica para reducir el ausentismo (no-show), reasignar cupos
                    liberados con trazabilidad inmutable y priorizar recordatorios según la Norma
                    Técnica N°231.
                  </p>
                </div>
                <div className="portal-meta">
                  <div className="portal-meta-item">
                    <span>Fecha de corte</span>
                    <strong>16/12/2026</strong>
                  </div>
                  <div className="portal-meta-item">
                    <span>Centros activos</span>
                    <strong>CEN-01 · CEN-02</strong>
                  </div>
                  <div className="portal-meta-item">
                    <span>Estándar</span>
                    <strong>NT N°231</strong>
                  </div>
                </div>
              </section>

              <section className="mode-grid" aria-label="Modos de ingreso">
                <article className="card mode-card mode-card-primary">
                  <div>
                    <div className="mode-card-head">
                      <div className="mode-icon icon-primary" aria-hidden="true">
                        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                          <rect x="3" y="4" width="18" height="18" rx="2" />
                          <path d="M16 2v4M8 2v4M3 10h18" />
                        </svg>
                      </div>
                      <span className="badge badge-ok">✓ Disponible</span>
                    </div>
                    <h2>Modo Secretaria</h2>
                    <p className="kv">
                      Agenda diaria por boxes en formato calendario (09:00 a 19:00) para admisión y
                      reasignación de cupos.
                    </p>
                    <ul className="mode-features">
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Filtros en cascada: Región, Comuna y Centro DEIS</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Transiciones R1 y liberación de cupos R2</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Lista de espera R3/R4 y ofertas inmutables R5</span>
                      </li>
                    </ul>
                  </div>
                  <button
                    type="button"
                    className="btn btn-primary btn-full"
                    onClick={() => setMode('secretaria')}
                  >
                    Ingresar a Agenda Secretaria →
                  </button>
                </article>

                <article className="card mode-card mode-card-teal">
                  <div>
                    <div className="mode-card-head">
                      <div className="mode-icon icon-teal" aria-hidden="true">
                        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                          <path d="M3 3v18h18" />
                          <rect x="7" y="10" width="3" height="7" />
                          <rect x="12" y="6" width="3" height="11" />
                          <rect x="17" y="13" width="3" height="4" />
                        </svg>
                      </div>
                      <span className="badge badge-ok">✓ Disponible</span>
                    </div>
                    <h2>Modo Jefa del Centro</h2>
                    <p className="kv">
                      Dashboard ejecutivo en tiempo real con métricas de recuperación, causas de
                      pérdida y auditoría clínica.
                    </p>
                    <ul className="mode-features">
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>KPIs y gráficos SVG por especialidad NT N°231</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Historial inmutable de ofertas (R5)</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Recordatorios priorizados de riesgo (R7)</span>
                      </li>
                    </ul>
                  </div>
                  <button
                    type="button"
                    className="btn btn-teal btn-full"
                    onClick={() => setMode('jefa')}
                  >
                    Ingresar a Dashboard Jefa →
                  </button>
                </article>

                <article className="card mode-card mode-card-navy">
                  <div>
                    <div className="mode-card-head">
                      <div className="mode-icon icon-navy" aria-hidden="true">
                        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
                          <path d="M9 11l3 3L22 4" />
                          <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />
                        </svg>
                      </div>
                      <span className="badge badge-ok">✓ Disponible</span>
                    </div>
                    <h2>Modo QA</h2>
                    <p className="kv">
                      Banco interactivo para verificar cada criterio de aceptación directamente
                      contra los endpoints REST.
                    </p>
                    <ul className="mode-features">
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Pruebas en vivo para CA1, CA1-R4, CA2, CA3, CA4 y CA5</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Validación HTTP exacta y payload JSON</span>
                      </li>
                      <li>
                        <span className="mode-check" aria-hidden="true">✓</span>
                        <span>Ejecución segura (CA2 solo con clic explícito)</span>
                      </li>
                    </ul>
                  </div>
                  <button
                    type="button"
                    className="btn btn-navy btn-full"
                    onClick={() => setMode('qa')}
                  >
                    Ingresar a Modo QA →
                  </button>
                </article>
              </section>
            </>
          ) : mode === 'secretaria' ? (
            <SecretariaPanel />
          ) : mode === 'jefa' ? (
            <JefaDashboard />
          ) : (
            <QaPanel />
          )}
        </div>
      </main>
    </div>
  );
}
