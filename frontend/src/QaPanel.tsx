import { useState } from 'react';

type TestStatus = 'idle' | 'running' | 'pass' | 'fail';

interface CaseResult {
  readonly status: TestStatus;
  readonly httpStatus?: number;
  readonly summary: string;
  readonly raw?: unknown;
}

interface QaPanelProps {
  readonly onBack: () => void;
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
  if (status === 'pass') return 'PASS';
  if (status === 'fail') return 'FAIL';
  if (status === 'running') return 'PROBANDO...';
  return 'PENDIENTE';
}

export function QaPanel({ onBack }: QaPanelProps) {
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

  return (
    <section>
      <div className="qa-toolbar">
        <button type="button" className="button-secondary" onClick={onBack}>
          ← Volver al ingreso
        </button>
        <button type="button" disabled={runningAll} onClick={() => void runAllNonMutating()}>
          {runningAll ? 'Ejecutando...' : 'Ejecutar CA1, CA3, CA4 y CA5'}
        </button>
      </div>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA1 — Orden de candidatos en lista de espera (R3 / R4)</h2>
          <button type="button" onClick={() => void runCA1()}>
            Probar CA1
          </button>
        </div>
        <p className="qa-endpoint">
          <code>GET /api/v1/demo/agenda/centro/1/especialidad/3/candidatos?cita_id=68</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> Cardiología en Centro 1 (<code>CIT-0068</code>). Excluye a{' '}
          <code>PAC-070</code> (Centro 2) y ordena: <code>PAC-022 → PAC-014 → PAC-031</code>.
        </p>
        {renderResult('CA1')}
      </article>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA1 (R4) — Choque horario del paciente en Dermatología</h2>
          <button type="button" onClick={() => void runCA1Derma()}>
            Probar CA1-R4
          </button>
        </div>
        <p className="qa-endpoint">
          <code>GET /api/v1/demo/agenda/centro/1/especialidad/12/candidatos?cita_id=88</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> <code>CIT-0088</code> (<code>17/12/2026 11:00:00</code>).
          Salta a <code>PAC-060</code> porque ya tiene <code>CIT-0086</code> a la misma hora y
          deja a <code>PAC-061</code> como 1°.
        </p>
        {renderResult('CA1-R4')}
      </article>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA2 — Registrar respuesta de oferta y avanzar al siguiente (R5)</h2>
          <button type="button" onClick={() => void runCA2()}>
            Ejecutar CA2 (POST)
          </button>
        </div>
        <p className="qa-endpoint">
          <code>POST /api/v1/demo/ofertas-cupo/cita/{ca2CitaId}/responder</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> Registra la respuesta en <code>app.ofertas_cupo</code> (no se
          puede borrar). Si rechaza o no contesta, avanza al siguiente de la lista.{' '}
          <em>(No se ejecuta en el botón masivo porque escribe en BD.)</em>
        </p>
        <div className="form-row qa-inputs">
          <input
            type="text"
            value={ca2CitaId}
            onChange={(e) => setCa2CitaId(e.target.value)}
            aria-label="cita_id"
            placeholder="cita_id"
          />
          <input
            type="text"
            value={ca2PacienteId}
            onChange={(e) => setCa2PacienteId(e.target.value)}
            aria-label="paciente_id"
            placeholder="paciente_id"
          />
          <input
            type="text"
            value={ca2Respuesta}
            onChange={(e) => setCa2Respuesta(e.target.value)}
            aria-label="respuesta"
            placeholder="acepta | rechaza | sin_respuesta"
          />
          <input
            type="text"
            value={ca2FechaHora}
            onChange={(e) => setCa2FechaHora(e.target.value)}
            aria-label="fecha_hora"
            placeholder="DD/MM/YYYY HH:MM:SS"
          />
        </div>
        {renderResult('CA2')}
      </article>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA3 — Cancelación con 30 minutos de anticipación (R2)</h2>
          <button type="button" onClick={() => void runCA3()}>
            Probar CA3
          </button>
        </div>
        <p className="qa-endpoint">
          <code>POST /api/v1/demo/agenda/evaluar-cancelacion</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> <code>cita_inicio = 17/12/2026 10:00:00</code> y{' '}
          <code>cancelada_en = 17/12/2026 09:30:00</code>. Esperado:{' '}
          <code>cupo_liberado: false</code>.
        </p>
        {renderResult('CA3')}
      </article>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA4 — Rechazar transición inválida atendida → no_asistio (R1)</h2>
          <button type="button" onClick={() => void runCA4()}>
            Probar CA4
          </button>
        </div>
        <p className="qa-endpoint">
          <code>POST /api/v1/demo/agenda/validar-transicion</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> <code>estado_actual = atendida</code>,{' '}
          <code>intento = no_asistio</code>. Esperado: <code>HTTP 409</code> con{' '}
          <code>resultado: &quot;rechazado&quot;</code>.
        </p>
        {renderResult('CA4')}
      </article>

      <article className="card qa-card">
        <div className="qa-head">
          <h2>CA5 — Riesgo de inasistencia de PAC-052 en 90 días (R7)</h2>
          <button type="button" onClick={() => void runCA5()}>
            Probar CA5
          </button>
        </div>
        <p className="qa-endpoint">
          <code>GET /api/v1/demo/pacientes/52/riesgo-inasistencia?fecha=16/12/2026</code>
        </p>
        <p className="kv">
          <strong>Qué prueba:</strong> Inasistencias del <code>05/10/2026</code> y{' '}
          <code>20/11/2026</code>. Esperado: <code>riesgo_inasistencia: true</code>.
        </p>
        {renderResult('CA5')}
      </article>
    </section>
  );
}
