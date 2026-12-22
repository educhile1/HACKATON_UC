import { useState } from 'react';

type TestStatus = 'idle' | 'running' | 'pass' | 'fail';

interface CaseResult {
  readonly status: TestStatus;
  readonly httpStatus?: number;
  readonly summary: string;
  readonly raw?: unknown;
}

interface HttpCallResult {
  readonly status: number;
  readonly body: unknown;
}

async function callJson(
  method: 'GET' | 'POST',
  path: string,
  body?: unknown,
): Promise<HttpCallResult> {
  const headers = new Headers({
    Accept: 'application/json, application/problem+json',
  });
  if (body !== undefined) {
    headers.set('Content-Type', 'application/json');
  }
  const res = await fetch(path, {
    method,
    headers,
    credentials: 'include',
    cache: 'no-store',
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  let parsed: unknown;
  try {
    parsed = (await res.json()) as unknown;
  } catch {
    parsed = null;
  }
  return { status: res.status, body: parsed };
}

function badgeClass(status: TestStatus): string {
  if (status === 'pass') return 'badge badge-ok';
  if (status === 'fail') return 'badge badge-err';
  if (status === 'running') return 'badge badge-warn';
  return 'badge badge-neutral';
}

function badgeLabel(status: TestStatus): string {
  if (status === 'pass') return '✓ PASS';
  if (status === 'fail') return '✕ FAIL';
  if (status === 'running') return '⏱ PROBANDO...';
  return '● PENDIENTE';
}

export function QaPanel() {
  const [results, setResults] = useState<Record<string, CaseResult>>({});
  const [runningAll, setRunningAll] = useState(false);

  // Editable params for CA2 (mutating POST — runs only on explicit click)
  const [ca2CitaId, setCa2CitaId] = useState('68');
  const [ca2PacienteId, setCa2PacienteId] = useState('22');
  const [ca2Respuesta, setCa2Respuesta] = useState('rechaza');
  const [ca2FechaHora, setCa2FechaHora] = useState('17/12/2026 10:00:00');

  function updateResult(id: string, next: CaseResult) {
    setResults((prev) => ({ ...prev, [id]: next }));
  }

  async function runCA1(): Promise<void> {
    const id = 'CA1';
    updateResult(id, { status: 'running', summary: 'Consultando candidatos de Cardiología...' });
    try {
      const res = await callJson(
        'GET',
        '/api/v1/demo/agenda/centro/1/especialidad/3/candidatos?cita_id=68',
      );
      const list = Array.isArray(res.body)
        ? (res.body as Array<{ numero_identificador?: string }>)
        : [];
      const order = list.slice(0, 3).map((x) => x.numero_identificador ?? '');
      const ok =
        res.status === 200 &&
        order[0] === 'PAC-022' &&
        order[1] === 'PAC-014' &&
        order[2] === 'PAC-031';
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? `Orden exacto verificado: ${order.join(' → ')} (PAC-070 excluido por centro 2)`
          : `Orden inesperado: ${order.join(' → ')}`,
        raw: list.slice(0, 4),
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runCA1Derma(): Promise<void> {
    const id = 'CA1-R4';
    updateResult(id, { status: 'running', summary: 'Consultando candidatos de Dermatología...' });
    try {
      const res = await callJson(
        'GET',
        '/api/v1/demo/agenda/centro/1/especialidad/12/candidatos?cita_id=88',
      );
      const list = Array.isArray(res.body)
        ? (res.body as Array<{ numero_identificador?: string }>)
        : [];
      const first = list[0]?.numero_identificador ?? '';
      const hasPac060 = list.some((x) => x.numero_identificador === 'PAC-060');
      const ok = res.status === 200 && first === 'PAC-061' && !hasPac060;
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? '1° candidato: PAC-061 (PAC-060 saltado por choque horario con CIT-0086)'
          : `1° candidato: ${first || 'ninguno'} · incluye PAC-060: ${String(hasPac060)}`,
        raw: list,
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runCA2(): Promise<void> {
    const id = 'CA2';
    updateResult(id, { status: 'running', summary: 'Registrando respuesta en app.ofertas_cupo...' });
    try {
      const res = await callJson(
        'POST',
        `/api/v1/demo/ofertas-cupo/cita/${encodeURIComponent(ca2CitaId.trim())}/responder`,
        {
          paciente_id: Number(ca2PacienteId),
          respuesta: ca2Respuesta.trim(),
          fecha_hora: ca2FechaHora.trim(),
        },
      );
      const data = res.body as {
        total_ofertas_cita?: number;
        siguiente_oferta?: { numero_identificador?: string } | null;
      } | null;
      const ok = res.status === 200;
      const nextPac = data?.siguiente_oferta?.numero_identificador ?? 'ninguno';
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? `Ofertas registradas: ${String(data?.total_ofertas_cita ?? 0)} · Siguiente: ${nextPac}`
          : `Error HTTP ${String(res.status)}`,
        raw: res.body,
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runCA3(): Promise<void> {
    const id = 'CA3';
    updateResult(id, { status: 'running', summary: 'Evaluando ventana de 60 minutos...' });
    try {
      const res = await callJson('POST', '/api/v1/demo/agenda/evaluar-cancelacion', {
        cita_inicio: '17/12/2026 10:00:00',
        cancelada_en: '17/12/2026 09:30:00',
      });
      const data = res.body as {
        cupo_liberado?: boolean;
        minutos_anticipacion?: number;
      } | null;
      const ok =
        res.status === 200 &&
        data?.cupo_liberado === false &&
        data?.minutos_anticipacion === 30;
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? 'Correcto: 30 min de anticipación → cupo_liberado = false'
          : `Respuesta inesperada: cupo_liberado=${String(data?.cupo_liberado)}`,
        raw: res.body,
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runCA4(): Promise<void> {
    const id = 'CA4';
    updateResult(id, { status: 'running', summary: 'Validando transición atendida → no_asistio...' });
    try {
      const res = await callJson('POST', '/api/v1/demo/agenda/validar-transicion', {
        estado_actual: 'atendida',
        intento: 'no_asistio',
      });
      const data = res.body as { permitido?: boolean; resultado?: string } | null;
      const ok =
        res.status === 409 && data?.permitido === false && data?.resultado === 'rechazado';
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? 'Correcto: HTTP 409 — transición atendida → no_asistio rechazada'
          : `Respuesta inesperada: HTTP ${String(res.status)}`,
        raw: res.body,
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runCA5(): Promise<void> {
    const id = 'CA5';
    updateResult(id, { status: 'running', summary: 'Calculando riesgo de PAC-052...' });
    try {
      const res = await callJson(
        'GET',
        '/api/v1/demo/pacientes/52/riesgo-inasistencia?fecha=16/12/2026',
      );
      const data = res.body as {
        riesgo_inasistencia?: boolean;
        inasistencias_ultimos_90_dias?: number;
        inasistencias_en_historial?: string[];
      } | null;
      const fechas = Array.isArray(data?.inasistencias_en_historial)
        ? data.inasistencias_en_historial.join(', ')
        : '';
      const ok =
        res.status === 200 &&
        data?.riesgo_inasistencia === true &&
        data?.inasistencias_ultimos_90_dias === 2;
      updateResult(id, {
        status: ok ? 'pass' : 'fail',
        httpStatus: res.status,
        summary: ok
          ? `Correcto: riesgo_inasistencia = true (2 inasistencias: ${fechas})`
          : `Respuesta inesperada: riesgo=${String(data?.riesgo_inasistencia)}`,
        raw: res.body,
      });
    } catch (err) {
      updateResult(id, {
        status: 'fail',
        summary: err instanceof Error ? err.message : 'Error de red',
      });
    }
  }

  async function runAllNonMutating(): Promise<void> {
    setRunningAll(true);
    try {
      await Promise.all([runCA1(), runCA1Derma(), runCA3(), runCA4(), runCA5()]);
    } finally {
      setRunningAll(false);
    }
  }

  const renderResult = (id: string) => {
    const res = results[id];
    if (!res) return null;
    return (
      <div className="qa-result">
        <p className="kv">
          <span className={badgeClass(res.status)}>{badgeLabel(res.status)}</span>{' '}
          {res.httpStatus ? <span className="pill-http">HTTP {res.httpStatus}</span> : null}{' '}
          <span>{res.summary}</span>
        </p>
        {res.raw !== undefined ? <pre>{JSON.stringify(res.raw, null, 2)}</pre> : null}
      </div>
    );
  };

  const renderMethodEndpoint = (method: 'GET' | 'POST', path: string) => (
    <div className="qa-endpoint">
      <span className={method === 'GET' ? 'qa-method qa-method-get' : 'qa-method qa-method-post'}>
        {method}
      </span>
      <code>{path}</code>
    </div>
  );

  const passedCount = Object.values(results).filter((r) => r.status === 'pass').length;
  const failedCount = Object.values(results).filter((r) => r.status === 'fail').length;
  const pendingCount = 6 - passedCount - failedCount;

  return (
    <section aria-label="Ejecutor de pruebas QA">
      <article className="card qa-summary-bar">
        <div className="qa-summary-left">
          <div className="qa-summary-pills" aria-label="Resumen de resultados">
            <span className="pill-info">6 casos</span>
            {passedCount > 0 ? <span className="badge badge-ok">✓ {passedCount} PASS</span> : null}
            {failedCount > 0 ? <span className="badge badge-err">✕ {failedCount} FAIL</span> : null}
            <span className="badge badge-neutral">● {pendingCount} pendientes</span>
          </div>
          <p className="qa-summary-note">
            Ejecución directa contra los endpoints REST del Backend Go. <strong>CA2</strong> solo se ejecuta con clic explícito porque escribe en BD.
          </p>
        </div>
        <div className="qa-summary-actions">
          {Object.keys(results).length > 0 ? (
            <button type="button" className="btn btn-secondary" onClick={() => setResults({})}>
              Limpiar
            </button>
          ) : null}
          <button
            type="button"
            className="btn btn-primary"
            disabled={runningAll}
            onClick={() => void runAllNonMutating()}
          >
            {runningAll ? 'Ejecutando...' : '▶ Ejecutar suite segura (CA1, CA3, CA4, CA5)'}
          </button>
        </div>
      </article>

      <div className="qa-grid">
        <article className="card qa-card">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill">CA1</span>
              <span className="qa-rule-pill">R3 / R4</span>
            </div>
            <span className={badgeClass(results['CA1']?.status ?? 'idle')}>
              {badgeLabel(results['CA1']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Orden de candidatos en lista de espera</h2>
          {renderMethodEndpoint('GET', '/api/v1/demo/agenda/centro/1/especialidad/3/candidatos?cita_id=68')}
          <p className="qa-desc">
            Cardiología en Centro 1 (<code>CIT-0068</code>). Excluye a <code>PAC-070</code> (Centro 2) y ordena: <code>PAC-022 → PAC-014 → PAC-031</code>.
          </p>
          <div className="qa-card-foot">
            <button type="button" className="btn btn-primary" onClick={() => void runCA1()}>
              Probar CA1
            </button>
          </div>
          {renderResult('CA1')}
        </article>

        <article className="card qa-card">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill">CA1-R4</span>
              <span className="qa-rule-pill">R4</span>
            </div>
            <span className={badgeClass(results['CA1-R4']?.status ?? 'idle')}>
              {badgeLabel(results['CA1-R4']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Choque horario del paciente en Dermatología</h2>
          {renderMethodEndpoint('GET', '/api/v1/demo/agenda/centro/1/especialidad/12/candidatos?cita_id=88')}
          <p className="qa-desc">
            <code>CIT-0088</code> (<code>17/12/2026 11:00:00</code>). Salta a <code>PAC-060</code> porque ya tiene <code>CIT-0086</code> a la misma hora y deja a <code>PAC-061</code> como 1°.
          </p>
          <div className="qa-card-foot">
            <button type="button" className="btn btn-primary" onClick={() => void runCA1Derma()}>
              Probar CA1-R4
            </button>
          </div>
          {renderResult('CA1-R4')}
        </article>

        <article className="card qa-card">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill">CA3</span>
              <span className="qa-rule-pill">R2</span>
            </div>
            <span className={badgeClass(results['CA3']?.status ?? 'idle')}>
              {badgeLabel(results['CA3']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Cancelación con 30 minutos de anticipación</h2>
          {renderMethodEndpoint('POST', '/api/v1/demo/agenda/evaluar-cancelacion')}
          <p className="qa-desc">
            <code>cita_inicio = 17/12/2026 10:00:00</code> y <code>cancelada_en = 17/12/2026 09:30:00</code>. Esperado: <code>cupo_liberado: false</code>.
          </p>
          <div className="qa-card-foot">
            <button type="button" className="btn btn-primary" onClick={() => void runCA3()}>
              Probar CA3
            </button>
          </div>
          {renderResult('CA3')}
        </article>

        <article className="card qa-card">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill">CA4</span>
              <span className="qa-rule-pill">R1</span>
            </div>
            <span className={badgeClass(results['CA4']?.status ?? 'idle')}>
              {badgeLabel(results['CA4']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Rechazar transición inválida atendida → no_asistio</h2>
          {renderMethodEndpoint('POST', '/api/v1/demo/agenda/validar-transicion')}
          <p className="qa-desc">
            <code>estado_actual = atendida</code>, <code>intento = no_asistio</code>. Esperado: <code>HTTP 409</code> con <code>resultado: &quot;rechazado&quot;</code>.
          </p>
          <div className="qa-card-foot">
            <button type="button" className="btn btn-primary" onClick={() => void runCA4()}>
              Probar CA4
            </button>
          </div>
          {renderResult('CA4')}
        </article>

        <article className="card qa-card qa-card-wide">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill">CA5</span>
              <span className="qa-rule-pill">R7</span>
            </div>
            <span className={badgeClass(results['CA5']?.status ?? 'idle')}>
              {badgeLabel(results['CA5']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Riesgo de inasistencia de PAC-052 en 90 días</h2>
          {renderMethodEndpoint('GET', '/api/v1/demo/pacientes/52/riesgo-inasistencia?fecha=16/12/2026')}
          <p className="qa-desc">
            Inasistencias registradas el <code>05/10/2026</code> y <code>20/11/2026</code>. Esperado: <code>riesgo_inasistencia: true</code>.
          </p>
          <div className="qa-card-foot">
            <button type="button" className="btn btn-primary" onClick={() => void runCA5()}>
              Probar CA5
            </button>
          </div>
          {renderResult('CA5')}
        </article>

        <article className="card qa-card qa-card-wide qa-card-mutating">
          <div className="qa-card-top">
            <div className="qa-tags">
              <span className="qa-id-pill qa-id-pill-teal">CA2</span>
              <span className="qa-rule-pill">R5</span>
              <span className="badge badge-warn">⚠ Escritura en BD</span>
            </div>
            <span className={badgeClass(results['CA2']?.status ?? 'idle')}>
              {badgeLabel(results['CA2']?.status ?? 'idle')}
            </span>
          </div>
          <h2 className="qa-title">Registrar respuesta de oferta y avanzar al siguiente</h2>
          {renderMethodEndpoint('POST', `/api/v1/demo/ofertas-cupo/cita/${ca2CitaId}/responder`)}
          <p className="qa-desc">
            Registra la respuesta de forma inmutable en <code>app.ofertas_cupo</code>. Si rechaza o no contesta, avanza al siguiente candidato elegible de la lista.
          </p>
          <div className="qa-inputs">
            <label className="filter-field">
              <span>cita_id</span>
              <input
                type="text"
                value={ca2CitaId}
                onChange={(e) => setCa2CitaId(e.target.value)}
                placeholder="cita_id"
              />
            </label>
            <label className="filter-field">
              <span>paciente_id</span>
              <input
                type="text"
                value={ca2PacienteId}
                onChange={(e) => setCa2PacienteId(e.target.value)}
                placeholder="paciente_id"
              />
            </label>
            <label className="filter-field">
              <span>respuesta</span>
              <input
                type="text"
                value={ca2Respuesta}
                onChange={(e) => setCa2Respuesta(e.target.value)}
                placeholder="acepta | rechaza | sin_respuesta"
              />
            </label>
            <label className="filter-field">
              <span>fecha_hora (DD/MM/YYYY HH:MM:SS)</span>
              <input
                type="text"
                value={ca2FechaHora}
                onChange={(e) => setCa2FechaHora(e.target.value)}
                placeholder="DD/MM/YYYY HH:MM:SS"
              />
            </label>
            <button type="button" className="btn btn-teal" onClick={() => void runCA2()}>
              Ejecutar CA2 (POST)
            </button>
          </div>
          {renderResult('CA2')}
        </article>
      </div>
    </section>
  );
}
