import { useCallback, useEffect, useMemo, useState } from 'react';

interface RegionItem {
  readonly region_codigo: number;
  readonly region_nombre: string;
}

interface ComunaItem {
  readonly comuna_codigo: number;
  readonly comuna_nombre: string;
}

interface CentroItem {
  readonly centro_id: number;
  readonly centro_nombre: string;
  readonly codigo_deis: string;
}

interface CitaItem {
  readonly cita_id: number;
  readonly cita_codigo: string;
  readonly centro_id: number;
  readonly centro_nombre: string;
  readonly fecha_hora: string;
  readonly duracion_min: number;
  readonly fecha_fin: string;
  readonly profesional_id: number;
  readonly profesional_name: string;
  readonly box: string;
  readonly especialidad_codigo: number;
  readonly especialidad_nombre: string;
  readonly tipo_consulta_nombre: string;
  readonly paciente_id: number;
  readonly numero_identificador: string;
  readonly estado_cita_id: number;
  readonly estado_codigo: string;
  readonly estado_nombre: string;
  readonly inasistencias_ultimos_90_dias?: number;
  readonly riesgo_inasistencia: boolean;
}

interface BoxGroup {
  readonly box: string;
  readonly total_citas: number;
  readonly citas: CitaItem[];
}

interface AgendaDiaResponse {
  readonly centro_id: number;
  readonly fecha: string;
  readonly timezone: string;
  readonly total_citas: number;
  readonly boxes: BoxGroup[];
}

interface CandidatoItem {
  readonly lista_espera_id: number;
  readonly paciente_id: number;
  readonly numero_identificador: string;
  readonly prioridad_id: number;
  readonly prioridad_nombre: string;
  readonly fecha_ingreso: string;
}

interface OfertaItem {
  readonly oferta_id: number;
  readonly cita_codigo: string;
  readonly paciente_id: number;
  readonly numero_identificador: string;
  readonly estado_codigo: string;
  readonly estado_nombre: string;
  readonly fecha_hora: string;
}

type QuickFilter =
  | 'todas'
  | 'agendada'
  | 'confirmada'
  | 'llego'
  | 'atendida'
  | 'liberadas'
  | 'riesgo';

const SECRETARIAS = [
  'María González (Admisión)',
  'Camila Torres (Admisión)',
  'Valentina Soto (Admisión)',
];

const FECHAS_DISPONIBLES = ['16/12/2026', '17/12/2026', '18/12/2026'];

const TIME_SLOTS: string[] = [];
for (let h = 9; h <= 19; h++) {
  TIME_SLOTS.push(`${String(h).padStart(2, '0')}:00`);
  if (h < 19) {
    TIME_SLOTS.push(`${String(h).padStart(2, '0')}:30`);
  }
}

const VALID_ACTIONS: Record<string, Array<{ label: string; codigo: string; variant: string }>> = {
  agendada: [
    { label: 'Confirmar', codigo: 'confirmada', variant: 'btn-teal' },
    { label: 'Cancelar', codigo: 'cancelada', variant: 'btn-danger-outline' },
    { label: 'No Asistió', codigo: 'no_asistio', variant: 'btn-secondary' },
  ],
  confirmada: [
    { label: 'Llegó', codigo: 'llego', variant: 'btn-teal' },
    { label: 'Cancelar', codigo: 'cancelada', variant: 'btn-danger-outline' },
    { label: 'No Asistió', codigo: 'no_asistio', variant: 'btn-secondary' },
  ],
  llego: [{ label: 'Marcar Atendida', codigo: 'atendida', variant: 'btn-ok' }],
  atendida: [],
  cancelada: [],
  no_asistio: [],
};

function parseChileDateTimeToMs(str: string): number | null {
  const m = /^(\d{2})\/(\d{2})\/(\d{4}) (\d{2}):(\d{2}):(\d{2})$/.exec(str.trim());
  if (!m) return null;
  const [, dd, mm, yyyy, hh, mi, ss] = m;
  const dt = new Date(
    Date.UTC(Number(yyyy), Number(mm) - 1, Number(dd), Number(hh), Number(mi), Number(ss)),
  );
  return Number.isNaN(dt.getTime()) ? null : dt.getTime();
}

function formatNT231(code: number, name: string): string {
  return `07-${String(code).padStart(3, '0')} - ${name}`;
}

function stateBadgeClass(codigo: string): string {
  if (codigo === 'atendida') return 'badge badge-ok';
  if (codigo === 'confirmada') return 'badge badge-info';
  if (codigo === 'llego') return 'badge badge-teal';
  if (codigo === 'cancelada') return 'badge badge-primary';
  if (codigo === 'no_asistio') return 'badge badge-warn';
  if (codigo === 'aceptada') return 'badge badge-ok';
  if (codigo === 'rechazada') return 'badge badge-err';
  if (codigo === 'sin_respuesta') return 'badge badge-warn';
  return 'badge badge-neutral';
}

function stateBadgeIcon(codigo: string): string {
  if (codigo === 'atendida' || codigo === 'aceptada') return '✔';
  if (codigo === 'confirmada') return '✓';
  if (codigo === 'llego') return '→';
  if (codigo === 'cancelada' || codigo === 'rechazada') return '✕';
  if (codigo === 'no_asistio') return '⚠';
  if (codigo === 'sin_respuesta') return '⏱';
  return '●';
}

function shortTime(fechaHora: string): string {
  const parts = fechaHora.split(' ');
  return parts[1] ? parts[1].slice(0, 5) : fechaHora;
}

async function fetchJson<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    credentials: 'include',
    cache: 'no-store',
    ...init,
    headers: {
      Accept: 'application/json, application/problem+json',
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...(init?.headers ?? {}),
    },
  });
  const data = (await res.json()) as unknown;
  if (!res.ok) {
    const detail = (data as { detail?: string } | null)?.detail ?? `HTTP ${String(res.status)}`;
    throw new Error(detail);
  }
  return data as T;
}

export function SecretariaPanel() {
  const [secretaria, setSecretaria] = useState(SECRETARIAS[0] ?? 'María González (Admisión)');
  const [refClock, setRefClock] = useState('16/12/2026 12:00:00');
  const [fecha, setFecha] = useState('16/12/2026');
  const [showSedeFilters, setShowSedeFilters] = useState(false);

  // Territorial cascade
  const [regiones, setRegiones] = useState<RegionItem[]>([]);
  const [regionCodigo, setRegionCodigo] = useState('13');
  const [comunas, setComunas] = useState<ComunaItem[]>([]);
  const [comunaCodigo, setComunaCodigo] = useState('13123');
  const [centros, setCentros] = useState<CentroItem[]>([]);
  const [centroId, setCentroId] = useState('1');

  // Board state
  const [agenda, setAgenda] = useState<AgendaDiaResponse | null>(null);
  const [search, setSearch] = useState('');
  const [filter, setFilter] = useState<QuickFilter>('todas');
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState<{ kind: 'ok' | 'err'; msg: string } | null>(null);

  // Drawer state
  const [selectedCita, setSelectedCita] = useState<CitaItem | null>(null);
  const [candidatos, setCandidatos] = useState<CandidatoItem[]>([]);
  const [ofertas, setOfertas] = useState<OfertaItem[]>([]);
  const [drawerLoading, setDrawerLoading] = useState(false);

  const refClockMs = useMemo(() => parseChileDateTimeToMs(refClock), [refClock]);

  const isLiberada = useCallback(
    (cita: CitaItem): boolean => {
      if (cita.estado_codigo !== 'cancelada') return false;
      const startMs = parseChileDateTimeToMs(cita.fecha_hora);
      if (startMs === null || refClockMs === null) return false;
      return (startMs - refClockMs) / 60000 >= 60;
    },
    [refClockMs],
  );

  // Load regions once
  useEffect(() => {
    let active = true;
    void fetchJson<RegionItem[]>('/api/v1/demo/regiones')
      .then((list) => {
        if (!active) return;
        setRegiones(list);
        if (list.length > 0 && !list.some((r) => String(r.region_codigo) === regionCodigo)) {
          setRegionCodigo(String(list[0]?.region_codigo ?? '13'));
        }
      })
      .catch(() => {
        if (active) setRegiones([]);
      });
    return () => {
      active = false;
    };
  }, [regionCodigo]);

  // Load comunas on region change
  useEffect(() => {
    if (!regionCodigo) return;
    let active = true;
    void fetchJson<ComunaItem[]>(`/api/v1/demo/regiones/${regionCodigo}/comunas`)
      .then((list) => {
        if (!active) return;
        setComunas(list);
        if (list.length > 0 && !list.some((c) => String(c.comuna_codigo) === comunaCodigo)) {
          setComunaCodigo(String(list[0]?.comuna_codigo ?? ''));
        }
      })
      .catch(() => {
        if (active) setComunas([]);
      });
    return () => {
      active = false;
    };
  }, [regionCodigo, comunaCodigo]);

  // Load centros on comuna change
  useEffect(() => {
    if (!comunaCodigo) return;
    let active = true;
    void fetchJson<CentroItem[]>(`/api/v1/demo/comunas/${comunaCodigo}/centros`)
      .then((list) => {
        if (!active) return;
        setCentros(list);
        if (list.length > 0 && !list.some((c) => String(c.centro_id) === centroId)) {
          setCentroId(String(list[0]?.centro_id ?? '1'));
        }
      })
      .catch(() => {
        if (active) setCentros([]);
      });
    return () => {
      active = false;
    };
  }, [comunaCodigo, centroId]);

  const loadAgenda = useCallback(async () => {
    if (!centroId || !fecha) return;
    setLoading(true);
    try {
      const data = await fetchJson<AgendaDiaResponse>(
        `/api/v1/demo/agenda/centro/${centroId}/dia?fecha=${encodeURIComponent(fecha)}`,
      );
      setAgenda(data);
    } catch (err) {
      setToast({
        kind: 'err',
        msg: err instanceof Error ? err.message : 'Error al cargar la agenda',
      });
    } finally {
      setLoading(false);
    }
  }, [centroId, fecha]);

  useEffect(() => {
    if (!centroId || !fecha) return;
    let active = true;
    void fetchJson<AgendaDiaResponse>(
      `/api/v1/demo/agenda/centro/${centroId}/dia?fecha=${encodeURIComponent(fecha)}`,
    )
      .then((data) => {
        if (active) setAgenda(data);
      })
      .catch((err: unknown) => {
        if (active) {
          setToast({
            kind: 'err',
            msg: err instanceof Error ? err.message : 'Error al cargar la agenda',
          });
        }
      });
    return () => {
      active = false;
    };
  }, [centroId, fecha]);

  const loadDrawerData = useCallback(async (cita: CitaItem) => {
    setDrawerLoading(true);
    try {
      const [cand, ofList] = await Promise.all([
        fetchJson<CandidatoItem[]>(
          `/api/v1/demo/agenda/centro/${cita.centro_id}/especialidad/${cita.especialidad_codigo}/candidatos?cita_id=${cita.cita_id}`,
        ),
        fetchJson<OfertaItem[]>(`/api/v1/demo/ofertas-cupo/cita/${cita.cita_id}`),
      ]);
      setCandidatos(cand);
      setOfertas(ofList);
    } catch (err) {
      setToast({
        kind: 'err',
        msg: err instanceof Error ? err.message : 'Error al cargar lista de espera',
      });
    } finally {
      setDrawerLoading(false);
    }
  }, []);

  function openDrawer(cita: CitaItem) {
    setSelectedCita(cita);
    void loadDrawerData(cita);
  }

  async function handleTransition(cita: CitaItem, nuevoEstado: string) {
    setToast(null);
    try {
      const updated = await fetchJson<CitaItem>(`/api/v1/demo/agenda/${cita.cita_id}/estado`, {
        method: 'PATCH',
        body: JSON.stringify({ estado_codigo: nuevoEstado }),
      });
      setToast({
        kind: 'ok',
        msg: `✓ ${cita.cita_codigo} actualizada a "${updated.estado_nombre}" por ${secretaria}.`,
      });
      await loadAgenda();
      if (selectedCita?.cita_id === cita.cita_id) {
        setSelectedCita({ ...cita, ...updated });
        await loadDrawerData({ ...cita, ...updated });
      }
    } catch (err) {
      setToast({
        kind: 'err',
        msg: err instanceof Error ? err.message : 'No se pudo cambiar el estado',
      });
    }
  }

  async function handleResponderOferta(
    cita: CitaItem,
    pacienteId: number,
    respuesta: 'acepta' | 'rechaza' | 'sin_respuesta',
  ) {
    setToast(null);
    try {
      const res = await fetchJson<{
        total_ofertas_cita: number;
        siguiente_oferta?: { numero_identificador: string } | null;
        cita_reasignada: boolean;
      }>(`/api/v1/demo/ofertas-cupo/cita/${cita.cita_id}/responder`, {
        method: 'POST',
        body: JSON.stringify({
          paciente_id: pacienteId,
          respuesta,
          fecha_hora: refClock.trim(),
        }),
      });
      if (res.cita_reasignada) {
        setToast({
          kind: 'ok',
          msg: `✓ ${cita.cita_codigo} reasignada exitosamente (${secretaria}).`,
        });
      } else {
        const sig = res.siguiente_oferta?.numero_identificador ?? 'ninguno disponible';
        setToast({
          kind: 'ok',
          msg: `✓ Respuesta registrada (${res.total_ofertas_cita} ofertas). Siguiente: ${sig}.`,
        });
      }
      await loadAgenda();
      await loadDrawerData(cita);
    } catch (err) {
      setToast({
        kind: 'err',
        msg: err instanceof Error ? err.message : 'No se pudo registrar la oferta',
      });
    }
  }

  function stepDate(delta: number) {
    const idx = FECHAS_DISPONIBLES.indexOf(fecha);
    const nextIdx = idx === -1 ? 0 : Math.max(0, Math.min(FECHAS_DISPONIBLES.length - 1, idx + delta));
    const next = FECHAS_DISPONIBLES[nextIdx];
    if (next) setFecha(next);
  }

  function handleResetQuickFilters() {
    setSearch('');
    setFilter('todas');
  }

  const allCitas = useMemo(
    () => (agenda ? agenda.boxes.flatMap((b) => b.citas) : []),
    [agenda],
  );

  const counts = useMemo(
    () => ({
      todas: allCitas.length,
      agendada: allCitas.filter((c) => c.estado_codigo === 'agendada').length,
      confirmada: allCitas.filter((c) => c.estado_codigo === 'confirmada').length,
      llego: allCitas.filter((c) => c.estado_codigo === 'llego').length,
      atendida: allCitas.filter((c) => c.estado_codigo === 'atendida').length,
      liberadas: allCitas.filter((c) => isLiberada(c)).length,
      riesgo: allCitas.filter((c) => c.riesgo_inasistencia).length,
    }),
    [allCitas, isLiberada],
  );

  const filteredBoxes = useMemo(() => {
    if (!agenda) return [];
    const q = search.trim().toLowerCase();
    return agenda.boxes.map((bg) => {
      const citas = bg.citas.filter((c) => {
        if (filter === 'liberadas' && !isLiberada(c)) return false;
        if (filter === 'riesgo' && !c.riesgo_inasistencia) return false;
        if (
          filter !== 'todas' &&
          filter !== 'liberadas' &&
          filter !== 'riesgo' &&
          c.estado_codigo !== filter
        ) {
          return false;
        }
        if (q) {
          const hay =
            c.box.toLowerCase().includes(q) ||
            c.profesional_name.toLowerCase().includes(q) ||
            c.numero_identificador.toLowerCase().includes(q) ||
            c.cita_codigo.toLowerCase().includes(q) ||
            c.especialidad_nombre.toLowerCase().includes(q) ||
            formatNT231(c.especialidad_codigo, c.especialidad_nombre).toLowerCase().includes(q);
          if (!hay) return false;
        }
        return true;
      });
      return { ...bg, citas };
    });
  }, [agenda, filter, isLiberada, search]);

  const activeCentro = useMemo(
    () => centros.find((c) => String(c.centro_id) === centroId) ?? null,
    [centros, centroId],
  );

  const hasQuickFilter = search.trim() !== '' || filter !== 'todas';

  const chips: Array<{ id: QuickFilter; label: string; count: number }> = [
    { id: 'todas', label: 'Todas', count: counts.todas },
    { id: 'agendada', label: 'Agendadas', count: counts.agendada },
    { id: 'confirmada', label: 'Confirmadas', count: counts.confirmada },
    { id: 'llego', label: 'Llegó', count: counts.llego },
    { id: 'atendida', label: 'Atendidas', count: counts.atendida },
    { id: 'liberadas', label: 'Liberados', count: counts.liberadas },
    { id: 'riesgo', label: '⚠ Riesgo', count: counts.riesgo },
  ];

  return (
    <section aria-label={`Agenda secretaria ${fecha}`}>
      <div className="card sec-controls">
        <div className="sec-bar-row1">
          <div className="sec-bar-left">
            <h1 className="sec-title">Agenda secretaria {fecha}</h1>
            <div className="date-nav" aria-label="Navegar fecha">
              <button
                type="button"
                className="btn btn-secondary btn-icon"
                aria-label="Día anterior"
                onClick={() => stepDate(-1)}
              >
                ◀
              </button>
              <select
                aria-label="Seleccionar fecha"
                value={fecha}
                onChange={(e) => setFecha(e.target.value)}
              >
                {FECHAS_DISPONIBLES.map((d) => (
                  <option key={d} value={d}>
                    {d}
                  </option>
                ))}
              </select>
              <button
                type="button"
                className="btn btn-secondary btn-icon"
                aria-label="Día siguiente"
                onClick={() => stepDate(1)}
              >
                ▶
              </button>
            </div>
          </div>

          <div className="sec-bar-right">
            <button
              type="button"
              className="btn btn-secondary sec-sede-toggle"
              aria-expanded={showSedeFilters}
              onClick={() => setShowSedeFilters((prev) => !prev)}
            >
              <span>
                {activeCentro ? activeCentro.centro_nombre.replace('Centro Médico Aurora ', '').replace(' (ficticio)', '') : 'Sede'}
                {activeCentro ? ` (${activeCentro.codigo_deis})` : ''}
              </span>
              <span aria-hidden="true">{showSedeFilters ? '▴' : '▾'}</span>
            </button>

            <select
              className="sec-secretaria-select"
              aria-label="Secretaria activa"
              value={secretaria}
              onChange={(e) => setSecretaria(e.target.value)}
            >
              {SECRETARIAS.map((s) => (
                <option key={s} value={s}>
                  {s}
                </option>
              ))}
            </select>

            <input
              type="text"
              className="sec-clock-input"
              aria-label="Reloj de referencia (DD/MM/YYYY HH:MM:SS)"
              title="Reloj de referencia (DD/MM/YYYY HH:MM:SS)"
              value={refClock}
              onChange={(e) => setRefClock(e.target.value)}
              placeholder="16/12/2026 12:00:00"
            />

            <button
              type="button"
              className="btn btn-primary btn-icon"
              aria-label="Refrescar agenda"
              title="Refrescar agenda"
              disabled={loading}
              onClick={() => void loadAgenda()}
            >
              ↻
            </button>
          </div>
        </div>

        {showSedeFilters ? (
          <div className="sec-sede-panel">
            <div className="filter-grid sec-sede-grid">
              <label className="filter-field">
                <span>Región</span>
                <select value={regionCodigo} onChange={(e) => setRegionCodigo(e.target.value)}>
                  {regiones.map((r) => (
                    <option key={r.region_codigo} value={String(r.region_codigo)}>
                      {r.region_nombre}
                    </option>
                  ))}
                </select>
              </label>
              <label className="filter-field">
                <span>Comuna</span>
                <select value={comunaCodigo} onChange={(e) => setComunaCodigo(e.target.value)}>
                  {comunas.map((c) => (
                    <option key={c.comuna_codigo} value={String(c.comuna_codigo)}>
                      {c.comuna_nombre}
                    </option>
                  ))}
                </select>
              </label>
              <label className="filter-field">
                <span>Centro Médico (DEIS)</span>
                <select value={centroId} onChange={(e) => setCentroId(e.target.value)}>
                  {centros.map((c) => (
                    <option key={c.centro_id} value={String(c.centro_id)}>
                      {c.centro_nombre} ({c.codigo_deis})
                    </option>
                  ))}
                </select>
              </label>
            </div>
          </div>
        ) : null}

        <div className="sec-bar-row2">
          <input
            type="text"
            className="sec-search-input"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            aria-label="Buscar citas"
            placeholder="Buscar médico, box, paciente, especialidad..."
          />

          <div className="chip-row" role="group" aria-label="Filtros rápidos por estado">
            {chips.map((ch) => (
              <button
                key={ch.id}
                type="button"
                className={filter === ch.id ? 'chip chip-active' : 'chip'}
                aria-pressed={filter === ch.id}
                onClick={() => setFilter(ch.id)}
              >
                {ch.label} <span className="chip-count">{ch.count}</span>
              </button>
            ))}
          </div>

          {hasQuickFilter ? (
            <button type="button" className="btn btn-secondary" onClick={handleResetQuickFilters}>
              Limpiar
            </button>
          ) : null}
        </div>

        {toast ? (
          <div className={toast.kind === 'ok' ? 'toast toast-ok' : 'toast toast-err'} role="status">
            {toast.kind === 'err' ? `⚠ ${toast.msg}` : toast.msg}
          </div>
        ) : null}
      </div>

      <div className="gcal-wrap">
        <div className="gcal-grid">
          <div className="gcal-time-col">
            <div className="gcal-corner">Hora</div>
            {TIME_SLOTS.map((slot) => (
              <div
                key={slot}
                className={slot.endsWith(':00') ? 'gcal-time-cell gcal-hour-line' : 'gcal-time-cell'}
              >
                {slot.endsWith(':00') ? slot : ''}
              </div>
            ))}
          </div>

          {filteredBoxes.map((bg) => {
            const head = agenda?.boxes.find((x) => x.box === bg.box)?.citas[0];
            const bySlot = new Map<string, CitaItem[]>();
            for (const c of bg.citas) {
              const key = shortTime(c.fecha_hora);
              const existing = bySlot.get(key) ?? [];
              existing.push(c);
              bySlot.set(key, existing);
            }
            return (
              <div key={bg.box} className="gcal-box-col">
                <div className="gcal-box-header">
                  <div className="gcal-box-top">
                    <span className="gcal-box-badge">BOX {bg.box}</span>
                    {head ? (
                      <span
                        className="gcal-box-code"
                        title={`Código Norma Técnica N°231: ${formatNT231(head.especialidad_codigo, head.especialidad_nombre)}`}
                      >
                        07-{String(head.especialidad_codigo).padStart(3, '0')}
                      </span>
                    ) : null}
                  </div>
                  <div
                    className="gcal-box-esp"
                    title={head ? head.especialidad_nombre : 'Sin citas asignadas'}
                  >
                    {head ? head.especialidad_nombre : 'Sin citas'}
                  </div>
                  <div
                    className="gcal-box-prof"
                    title={head ? head.profesional_name : 'Sin profesional asignado'}
                  >
                    <svg
                      width="13"
                      height="13"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      strokeWidth="2"
                      aria-hidden="true"
                    >
                      <circle cx="12" cy="8" r="4" />
                      <path d="M4 20c0-4 3.6-7 8-7s8 3 8 7" />
                    </svg>
                    <span>{head ? head.profesional_name : 'Sin profesional'}</span>
                  </div>
                </div>

                {TIME_SLOTS.map((slot) => {
                  const slotCitas = bySlot.get(slot) ?? [];
                  return (
                    <div
                      key={slot}
                      className={
                        slot.endsWith(':00') ? 'gcal-slot-cell gcal-hour-line' : 'gcal-slot-cell'
                      }
                    >
                      {slotCitas.map((c) => {
                        const liberada = isLiberada(c);
                        const actions = VALID_ACTIONS[c.estado_codigo] ?? [];
                        return (
                          <article
                            key={c.cita_id}
                            className={[
                              'gcal-event',
                              `gcal-event-${c.estado_codigo}`,
                              c.riesgo_inasistencia ? 'gcal-event-riesgo' : '',
                              selectedCita?.cita_id === c.cita_id ? 'cita-selected' : '',
                            ]
                              .filter(Boolean)
                              .join(' ')}
                            onClick={() => openDrawer(c)}
                          >
                            <div className="cita-top">
                              <span className="cita-time">
                                {shortTime(c.fecha_hora)}–{shortTime(c.fecha_fin)}
                              </span>
                              <span className={stateBadgeClass(c.estado_codigo)}>
                                {stateBadgeIcon(c.estado_codigo)} {c.estado_nombre.toUpperCase()}
                              </span>
                            </div>
                            <div className="cita-patient">
                              <strong>{c.numero_identificador}</strong> ·{' '}
                              <span className="cita-meta">{c.cita_codigo}</span>
                            </div>
                            {c.riesgo_inasistencia ? (
                              <div className="alert-riesgo">⚠ Riesgo (90d)</div>
                            ) : null}
                            {c.estado_codigo === 'cancelada' ? (
                              liberada ? (
                                <div className="alert-liberado">✓ ¡Cupo liberado!</div>
                              ) : (
                                <div className="alert-no-lib">✕ No liberable</div>
                              )
                            ) : null}
                            {actions.length > 0 ? (
                              <div className="cita-actions" onClick={(e) => e.stopPropagation()}>
                                {actions.map((act) => (
                                  <button
                                    key={act.codigo}
                                    type="button"
                                    className={`btn btn-xs ${act.variant}`}
                                    onClick={() => void handleTransition(c, act.codigo)}
                                  >
                                    {act.label}
                                  </button>
                                ))}
                              </div>
                            ) : null}
                          </article>
                        );
                      })}
                    </div>
                  );
                })}
              </div>
            );
          })}
        </div>
      </div>

      {selectedCita ? (
        <aside className="drawer-backdrop" onClick={() => setSelectedCita(null)}>
          <div
            className="drawer-panel"
            role="dialog"
            aria-modal="true"
            aria-label={`Detalle de cita ${selectedCita.cita_codigo}`}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="drawer-head">
              <div>
                <h3>
                  {selectedCita.cita_codigo} · {selectedCita.box}
                </h3>
                <p className="kv">
                  {selectedCita.fecha_hora} – {shortTime(selectedCita.fecha_fin)} ·{' '}
                  <strong>{selectedCita.numero_identificador}</strong>
                </p>
              </div>
              <button
                type="button"
                className="btn btn-secondary btn-icon"
                aria-label="Cerrar detalle"
                onClick={() => setSelectedCita(null)}
              >
                ✕
              </button>
            </div>

            <div className="drawer-section">
              <p className="kv">
                <strong>Estado actual:</strong>{' '}
                <span className={stateBadgeClass(selectedCita.estado_codigo)}>
                  {stateBadgeIcon(selectedCita.estado_codigo)} {selectedCita.estado_nombre}
                </span>
              </p>
              <p className="kv">
                <strong>Especialidad:</strong>{' '}
                {formatNT231(selectedCita.especialidad_codigo, selectedCita.especialidad_nombre)}
              </p>
              <p className="kv">
                <strong>Profesional:</strong> {selectedCita.profesional_name}
              </p>
              <div className="cita-actions">
                {(VALID_ACTIONS[selectedCita.estado_codigo] ?? []).map((act) => (
                  <button
                    key={act.codigo}
                    type="button"
                    className={`btn btn-sm ${act.variant}`}
                    onClick={() => void handleTransition(selectedCita, act.codigo)}
                  >
                    {act.label}
                  </button>
                ))}
              </div>
            </div>

            <div className="drawer-section">
              <h4>Lista de Espera Elegible (R3 / R4)</h4>
              {drawerLoading ? (
                <p className="kv">Consultando candidatos...</p>
              ) : candidatos.length === 0 ? (
                <p className="kv">No hay candidatos elegibles pendientes.</p>
              ) : (
                <ol className="cand-list">
                  {candidatos.map((cand, idx) => (
                    <li key={cand.lista_espera_id} className="cand-item">
                      <div>
                        <strong>
                          {idx + 1}. {cand.numero_identificador}
                        </strong>{' '}
                        <span className="cand-reason">
                          ({cand.prioridad_nombre} - Ingreso {cand.fecha_ingreso})
                        </span>
                      </div>
                      {idx === 0 && isLiberada(selectedCita) ? (
                        <div className="cand-actions">
                          <button
                            type="button"
                            className="btn btn-sm btn-ok"
                            onClick={() =>
                              void handleResponderOferta(selectedCita, cand.paciente_id, 'acepta')
                            }
                          >
                            ✓ Aceptó
                          </button>
                          <button
                            type="button"
                            className="btn btn-sm btn-danger-outline"
                            onClick={() =>
                              void handleResponderOferta(selectedCita, cand.paciente_id, 'rechaza')
                            }
                          >
                            ✕ Rechazó
                          </button>
                          <button
                            type="button"
                            className="btn btn-sm btn-secondary"
                            onClick={() =>
                              void handleResponderOferta(
                                selectedCita,
                                cand.paciente_id,
                                'sin_respuesta',
                              )
                            }
                          >
                            ⏱ No contestó
                          </button>
                        </div>
                      ) : null}
                    </li>
                  ))}
                </ol>
              )}
            </div>

            <div className="drawer-section">
              <h4>Historial Inmutable de Ofertas (R5)</h4>
              {ofertas.length === 0 ? (
                <p className="kv">Sin ofertas registradas para este cupo.</p>
              ) : (
                <ul className="offer-list">
                  {ofertas.map((of) => (
                    <li key={of.oferta_id} className="offer-item">
                      <strong>{of.numero_identificador}</strong> ·{' '}
                      <span className={stateBadgeClass(of.estado_codigo)}>
                        {stateBadgeIcon(of.estado_codigo)} {of.estado_nombre}
                      </span>
                      <div className="cita-meta">{of.fecha_hora}</div>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </div>
        </aside>
      ) : null}
    </section>
  );
}
