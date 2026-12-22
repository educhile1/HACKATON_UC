import { useCallback, useEffect, useState } from 'react';

import { DonutChart, GroupedBarChart, RecoveryGauge } from './Charts';

interface JefaDashboardProps {
  readonly onBack: () => void;
}

interface GrupoMetrics {
  readonly codigo: string;
  readonly nombre: string;
  readonly total_citas: number;
  readonly cupos_liberados: number;
  readonly cupos_recuperados: number;
  readonly no_asistio: number;
  readonly cancelada_tardia_lt_60: number;
  readonly cancelada_a_tiempo_sin_recuperar: number;
}

interface DashboardResumen {
  readonly fecha_referencia: string;
  readonly desde: string;
  readonly hasta: string;
  readonly total_citas: number;
  readonly cupos_liberados: number;
  readonly cupos_recuperados: number;
  readonly tasa_recuperacion_pct: number;
  readonly cupos_perdidos_irrecuperables: number;
  readonly perdidas: {
    readonly no_asistio: number;
    readonly cancelada_tardia_lt_60: number;
    readonly cancelada_a_tiempo_sin_recuperar: number;
  };
  readonly por_especialidad: GrupoMetrics[];
  readonly por_centro: GrupoMetrics[];
}

interface DashboardOferta {
  readonly oferta_id: number;
  readonly fecha_hora: string;
  readonly cita_codigo: string;
  readonly box: string;
  readonly especialidad_nt231: string;
  readonly numero_identificador: string;
  readonly prioridad_nombre: string;
  readonly estado_codigo: string;
  readonly estado_nombre: string;
  readonly gestionado_por: string;
}

interface DashboardRecordatorio {
  readonly cita_id: number;
  readonly cita_codigo: string;
  readonly box: string;
  readonly fecha_hora: string;
  readonly centro_nombre: string;
  readonly especialidad_nt231: string;
  readonly numero_identificador: string;
  readonly estado_nombre: string;
  readonly inasistencias_ultimos_90_dias: number;
  readonly riesgo_inasistencia: boolean;
}

const CENTROS_OPCIONES = [
  { id: '', label: 'Todos los centros' },
  { id: '1', label: 'CEN-01 — Centro Médico Aurora Providencia' },
  { id: '2', label: 'CEN-02 — Centro Médico Aurora Ñuñoa' },
];

const ESPECIALIDADES_OPCIONES = [
  { id: '', label: 'Todas las especialidades' },
  { id: '3', label: '07-003 - Cardiología' },
  { id: '12', label: '07-012 - Dermatología' },
  { id: '18', label: '07-018 - Gastroenterología Adulto' },
  { id: '30', label: '07-030 - Medicina Interna' },
  { id: '48', label: '07-048 - Psiquiatría Adulto' },
  { id: '53', label: '07-053 - Traumatología y Ortopedia' },
];

async function fetchJson<T>(url: string): Promise<T> {
  const res = await fetch(url, {
    credentials: 'include',
    cache: 'no-store',
    headers: { Accept: 'application/json, application/problem+json' },
  });
  const data = (await res.json()) as unknown;
  if (!res.ok) {
    const detail = (data as { detail?: string } | null)?.detail ?? `HTTP ${String(res.status)}`;
    throw new Error(detail);
  }
  return data as T;
}

function estadoOfertaBadge(codigo: string): string {
  if (codigo === 'aceptada') return 'badge badge-ok';
  if (codigo === 'rechazada') return 'badge badge-err';
  if (codigo === 'sin_respuesta') return 'badge badge-warn';
  return 'badge badge-neutral';
}

export function JefaDashboard({ onBack }: JefaDashboardProps) {
  const [centroId, setCentroId] = useState('');
  const [especialidadCodigo, setEspecialidadCodigo] = useState('');
  const [desde, setDesde] = useState('16/12/2026');
  const [hasta, setHasta] = useState('18/12/2026');
  const [estadoOferta, setEstadoOferta] = useState('');
  const [busquedaOferta, setBusquedaOferta] = useState('');

  const [resumen, setResumen] = useState<DashboardResumen | null>(null);
  const [ofertas, setOfertas] = useState<DashboardOferta[]>([]);
  const [recordatorios, setRecordatorios] = useState<DashboardRecordatorio[]>([]);
  const [loading, setLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const loadData = useCallback(async () => {
    setLoading(true);
    setErrorMsg(null);
    try {
      const baseParams = new URLSearchParams();
      if (centroId) baseParams.set('centro_id', centroId);
      if (especialidadCodigo) baseParams.set('especialidad_codigo', especialidadCodigo);
      if (desde.trim()) baseParams.set('desde', desde.trim());
      if (hasta.trim()) baseParams.set('hasta', hasta.trim());

      const ofertasParams = new URLSearchParams(baseParams);
      if (estadoOferta) ofertasParams.set('estado', estadoOferta);
      if (busquedaOferta.trim()) ofertasParams.set('q', busquedaOferta.trim());

      const recParams = new URLSearchParams();
      if (centroId) recParams.set('centro_id', centroId);
      if (especialidadCodigo) recParams.set('especialidad_codigo', especialidadCodigo);
      recParams.set('fecha_referencia', '16/12/2026');

      const [resData, ofData, recData] = await Promise.all([
        fetchJson<DashboardResumen>(`/api/v1/demo/dashboard/resumen?${baseParams.toString()}`),
        fetchJson<DashboardOferta[]>(`/api/v1/demo/dashboard/ofertas?${ofertasParams.toString()}`),
        fetchJson<DashboardRecordatorio[]>(
          `/api/v1/demo/dashboard/recordatorios-priorizados?${recParams.toString()}`,
        ),
      ]);
      setResumen(resData);
      setOfertas(ofData);
      setRecordatorios(recData);
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Error al consultar el dashboard');
    } finally {
      setLoading(false);
    }
  }, [busquedaOferta, centroId, desde, especialidadCodigo, estadoOferta, hasta]);

  useEffect(() => {
    let active = true;
    const baseParams = new URLSearchParams();
    if (centroId) baseParams.set('centro_id', centroId);
    if (especialidadCodigo) baseParams.set('especialidad_codigo', especialidadCodigo);
    if (desde.trim()) baseParams.set('desde', desde.trim());
    if (hasta.trim()) baseParams.set('hasta', hasta.trim());

    const ofertasParams = new URLSearchParams(baseParams);
    if (estadoOferta) ofertasParams.set('estado', estadoOferta);
    if (busquedaOferta.trim()) ofertasParams.set('q', busquedaOferta.trim());

    const recParams = new URLSearchParams();
    if (centroId) recParams.set('centro_id', centroId);
    if (especialidadCodigo) recParams.set('especialidad_codigo', especialidadCodigo);
    recParams.set('fecha_referencia', '16/12/2026');

    void Promise.all([
      fetchJson<DashboardResumen>(`/api/v1/demo/dashboard/resumen?${baseParams.toString()}`),
      fetchJson<DashboardOferta[]>(`/api/v1/demo/dashboard/ofertas?${ofertasParams.toString()}`),
      fetchJson<DashboardRecordatorio[]>(
        `/api/v1/demo/dashboard/recordatorios-priorizados?${recParams.toString()}`,
      ),
    ])
      .then(([resData, ofData, recData]) => {
        if (!active) return;
        setResumen(resData);
        setOfertas(ofData);
        setRecordatorios(recData);
        setErrorMsg(null);
      })
      .catch((err: unknown) => {
        if (!active) return;
        setErrorMsg(err instanceof Error ? err.message : 'Error al consultar el dashboard');
      });

    return () => {
      active = false;
    };
  }, [busquedaOferta, centroId, desde, especialidadCodigo, estadoOferta, hasta]);

  const totalImpactados =
    (resumen?.cupos_recuperados ?? 0) +
    (resumen?.perdidas.no_asistio ?? 0) +
    (resumen?.perdidas.cancelada_tardia_lt_60 ?? 0) +
    (resumen?.perdidas.cancelada_a_tiempo_sin_recuperar ?? 0);

  return (
    <section>
      <div className="qa-toolbar">
        <button type="button" className="button-secondary" onClick={onBack}>
          ← Volver al ingreso
        </button>
        <button type="button" disabled={loading} onClick={() => void loadData()}>
          {loading ? 'Actualizando...' : '↻ Actualizar en tiempo real'}
        </button>
      </div>

      <article className="card card-elevated">
        <div className="section-head">
          <h2>Filtros Globales</h2>
          {resumen ? (
            <span className="pill-info">
              Corte: {resumen.fecha_referencia} · {resumen.total_citas} citas
            </span>
          ) : null}
        </div>
        <div className="filter-grid">
          <label className="filter-field">
            <span>Centro</span>
            <select value={centroId} onChange={(e) => setCentroId(e.target.value)}>
              {CENTROS_OPCIONES.map((c) => (
                <option key={c.id || 'all'} value={c.id}>
                  {c.label}
                </option>
              ))}
            </select>
          </label>
          <label className="filter-field">
            <span>Especialidad (NT N°231)</span>
            <select
              value={especialidadCodigo}
              onChange={(e) => setEspecialidadCodigo(e.target.value)}
            >
              {ESPECIALIDADES_OPCIONES.map((eOpt) => (
                <option key={eOpt.id || 'all'} value={eOpt.id}>
                  {eOpt.label}
                </option>
              ))}
            </select>
          </label>
          <label className="filter-field">
            <span>Desde (DD/MM/YYYY)</span>
            <input
              type="text"
              value={desde}
              onChange={(e) => setDesde(e.target.value)}
              placeholder="16/12/2026"
            />
          </label>
          <label className="filter-field">
            <span>Hasta (DD/MM/YYYY)</span>
            <input
              type="text"
              value={hasta}
              onChange={(e) => setHasta(e.target.value)}
              placeholder="18/12/2026"
            />
          </label>
        </div>
        {errorMsg ? <div className="problem-box">{errorMsg}</div> : null}
      </article>

      {resumen ? (
        <>
          <section className="kpi-grid">
            <article className="card kpi-card kpi-blue">
              <div className="kpi-top">
                <span className="kpi-label">Cupos Liberados (≥ 60 min)</span>
                <span className="kpi-chip chip-blue">R2</span>
              </div>
              <strong className="kpi-value">{resumen.cupos_liberados}</strong>
              <span className="kpi-foot">Disponibles para reasignar</span>
            </article>

            <article className="card kpi-card kpi-ok">
              <div className="kpi-top">
                <span className="kpi-label">Cupos Recuperados</span>
                <span className="kpi-chip chip-ok">R5</span>
              </div>
              <strong className="kpi-value">{resumen.cupos_recuperados}</strong>
              <span className="kpi-foot">Aceptados desde lista de espera</span>
            </article>

            <article className="card kpi-card kpi-teal kpi-gauge-card">
              <div>
                <span className="kpi-label">Tasa de Recuperación</span>
                <span className="kpi-foot">Recuperados / Liberados</span>
              </div>
              <RecoveryGauge pct={resumen.tasa_recuperacion_pct} />
            </article>

            <article className="card kpi-card kpi-err">
              <div className="kpi-top">
                <span className="kpi-label">Perdidos Irrecuperables</span>
                <span className="kpi-chip chip-err">R2</span>
              </div>
              <strong className="kpi-value">{resumen.cupos_perdidos_irrecuperables}</strong>
              <span className="kpi-foot">No asistió + cancelación tardía</span>
            </article>
          </section>

          <section className="charts-grid">
            <article className="card card-elevated">
              <DonutChart
                title="Distribución de Pérdidas y Recuperación"
                centerValue={String(totalImpactados)}
                centerLabel="cupos"
                slices={[
                  { label: 'No asistió', value: resumen.perdidas.no_asistio, color: '#dc2626' },
                  {
                    label: 'Cancelada tardía (< 60m)',
                    value: resumen.perdidas.cancelada_tardia_lt_60,
                    color: '#f59e0b',
                  },
                  {
                    label: 'Sin recuperar (≥ 60m)',
                    value: resumen.perdidas.cancelada_a_tiempo_sin_recuperar,
                    color: '#2563eb',
                  },
                  { label: 'Recuperados', value: resumen.cupos_recuperados, color: '#16a34a' },
                ]}
              />
            </article>

            <article className="card card-elevated">
              <GroupedBarChart
                title="Desglose por Especialidad (NT N°231)"
                data={resumen.por_especialidad.map((g) => ({
                  label: g.nombre,
                  noAsistio: g.no_asistio,
                  liberados: g.cupos_liberados,
                  recuperados: g.cupos_recuperados,
                }))}
              />
            </article>
          </section>

          <article className="card card-elevated">
            <h2>Detalle por Especialidad y Centro</h2>
            <div className="table-wrap">
              <table className="dash-table">
                <thead>
                  <tr>
                    <th>Especialidad (NT N°231)</th>
                    <th>Total Citas</th>
                    <th>Liberados</th>
                    <th>Recuperados</th>
                    <th>No asistió</th>
                    <th>Cancelada tardía</th>
                    <th>Sin recuperar</th>
                  </tr>
                </thead>
                <tbody>
                  {resumen.por_especialidad.length === 0 ? (
                    <tr>
                      <td colSpan={7}>Sin datos para los filtros seleccionados.</td>
                    </tr>
                  ) : (
                    resumen.por_especialidad.map((g) => (
                      <tr key={g.codigo}>
                        <td>
                          <strong>{g.nombre}</strong>
                        </td>
                        <td>{g.total_citas}</td>
                        <td>
                          <span className="pill-num pill-blue">{g.cupos_liberados}</span>
                        </td>
                        <td>
                          <span className="pill-num pill-ok">{g.cupos_recuperados}</span>
                        </td>
                        <td>
                          <span className="pill-num pill-err">{g.no_asistio}</span>
                        </td>
                        <td>{g.cancelada_tardia_lt_60}</td>
                        <td>{g.cancelada_a_tiempo_sin_recuperar}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>

            <div className="table-wrap">
              <h3>Resumen por Centro</h3>
              <table className="dash-table">
                <thead>
                  <tr>
                    <th>Centro</th>
                    <th>Total Citas</th>
                    <th>Liberados</th>
                    <th>Recuperados</th>
                    <th>No asistió</th>
                    <th>Cancelada tardía</th>
                    <th>Sin recuperar</th>
                  </tr>
                </thead>
                <tbody>
                  {resumen.por_centro.length === 0 ? (
                    <tr>
                      <td colSpan={7}>Sin datos para los filtros seleccionados.</td>
                    </tr>
                  ) : (
                    resumen.por_centro.map((g) => (
                      <tr key={g.codigo}>
                        <td>
                          <strong>
                            {g.codigo} — {g.nombre}
                          </strong>
                        </td>
                        <td>{g.total_citas}</td>
                        <td>{g.cupos_liberados}</td>
                        <td>{g.cupos_recuperados}</td>
                        <td>{g.no_asistio}</td>
                        <td>{g.cancelada_tardia_lt_60}</td>
                        <td>{g.cancelada_a_tiempo_sin_recuperar}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </article>
        </>
      ) : null}

      <article className="card card-elevated">
        <div className="section-head">
          <h2>Historial Inmutable de Ofertas (Auditoría R5)</h2>
          <span className="badge badge-neutral">Solo lectura</span>
        </div>
        <div className="form-row dash-search">
          <input
            type="text"
            value={busquedaOferta}
            onChange={(e) => setBusquedaOferta(e.target.value)}
            placeholder="Buscar por paciente (ej. PAC-022) o cita (CIT-0068)"
          />
          <select value={estadoOferta} onChange={(e) => setEstadoOferta(e.target.value)}>
            <option value="">Todos los estados</option>
            <option value="aceptada">Aceptada</option>
            <option value="rechazada">Rechazada</option>
            <option value="sin_respuesta">Sin respuesta</option>
            <option value="pendiente">Pendiente</option>
          </select>
        </div>
        <div className="table-wrap">
          <table className="dash-table">
            <thead>
              <tr>
                <th>Fecha/Hora</th>
                <th>Cita / Box</th>
                <th>Especialidad (NT N°231)</th>
                <th>Paciente</th>
                <th>Prioridad</th>
                <th>Respuesta</th>
                <th>Gestionado por</th>
              </tr>
            </thead>
            <tbody>
              {ofertas.length === 0 ? (
                <tr>
                  <td colSpan={7} className="empty-cell">
                    Aún no hay ofertas registradas para estos filtros. Prueba respondiendo una
                    oferta en <strong>Modo QA → CA2</strong> y vuelve a actualizar.
                  </td>
                </tr>
              ) : (
                ofertas.map((o) => (
                  <tr key={o.oferta_id}>
                    <td>{o.fecha_hora}</td>
                    <td>
                      <strong>{o.cita_codigo}</strong> / {o.box}
                    </td>
                    <td>{o.especialidad_nt231}</td>
                    <td>{o.numero_identificador}</td>
                    <td>{o.prioridad_nombre}</td>
                    <td>
                      <span className={estadoOfertaBadge(o.estado_codigo)}>{o.estado_nombre}</span>
                    </td>
                    <td>{o.gestionado_por}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </article>

      <article className="card card-elevated">
        <div className="section-head">
          <h2>Recordatorios Priorizados (Regla R7)</h2>
          <span className="badge badge-err">{recordatorios.length} en riesgo</span>
        </div>
        <p className="kv">
          Próximas citas <code>agendada</code> o <code>confirmada</code> de pacientes con{' '}
          <strong>2 o más inasistencias</strong> en los 90 días previos al <code>16/12/2026</code>.
        </p>
        <div className="table-wrap">
          <table className="dash-table">
            <thead>
              <tr>
                <th>Fecha/Hora</th>
                <th>Cita / Box</th>
                <th>Especialidad (NT N°231)</th>
                <th>Paciente</th>
                <th>Estado</th>
                <th>Inasistencias (90d)</th>
                <th>Alerta</th>
              </tr>
            </thead>
            <tbody>
              {recordatorios.length === 0 ? (
                <tr>
                  <td colSpan={7}>Sin próximas citas de riesgo para estos filtros.</td>
                </tr>
              ) : (
                recordatorios.map((rec) => (
                  <tr key={rec.cita_id}>
                    <td>{rec.fecha_hora}</td>
                    <td>
                      <strong>{rec.cita_codigo}</strong> / {rec.box}
                    </td>
                    <td>{rec.especialidad_nt231}</td>
                    <td>
                      <strong>{rec.numero_identificador}</strong>
                    </td>
                    <td>{rec.estado_nombre}</td>
                    <td>
                      <span className="pill-num pill-err">{rec.inasistencias_ultimos_90_dias}</span>
                    </td>
                    <td>
                      <span className="badge badge-err">Riesgo de inasistencia</span>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </article>
    </section>
  );
}
