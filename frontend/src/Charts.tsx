export interface DonutSlice {
  readonly label: string;
  readonly value: number;
  readonly color: string;
}

interface DonutChartProps {
  readonly title: string;
  readonly centerValue: string;
  readonly centerLabel: string;
  readonly slices: DonutSlice[];
}

export function DonutChart({ title, centerValue, centerLabel, slices }: DonutChartProps) {
  const total = slices.reduce((acc, s) => acc + s.value, 0);
  const radius = 64;
  const strokeWidth = 22;
  const circumference = 2 * Math.PI * radius;

  const segments = slices.reduce<{
    offset: number;
    items: Array<DonutSlice & { dash: number; offset: number; pct: number }>;
  }>(
    (state, slice) => {
      if (total === 0 || slice.value <= 0) {
        return { offset: state.offset, items: [...state.items, { ...slice, dash: 0, offset: state.offset, pct: 0 }] };
      }
      const fraction = slice.value / total;
      const dash = fraction * circumference;
      const next = {
        ...slice,
        dash,
        offset: state.offset,
        pct: Math.round(fraction * 1000) / 10,
      };
      return { offset: state.offset + dash, items: [...state.items, next] };
    },
    { offset: 0, items: [] },
  ).items;

  return (
    <div className="chart-panel">
      <h3 className="chart-title">{title}</h3>
      <div className="donut-layout">
        <svg viewBox="0 0 180 180" className="donut-svg" role="img" aria-label={title}>
          <circle
            cx="90"
            cy="90"
            r={radius}
            fill="none"
            stroke="#e2e8f0"
            strokeWidth={strokeWidth}
          />
          {segments.map((seg) =>
            seg.dash > 0 ? (
              <circle
                key={seg.label}
                cx="90"
                cy="90"
                r={radius}
                fill="none"
                stroke={seg.color}
                strokeWidth={strokeWidth}
                strokeDasharray={`${seg.dash} ${circumference - seg.dash}`}
                strokeDashoffset={-seg.offset}
                transform="rotate(-90 90 90)"
                className="donut-segment"
              />
            ) : null,
          )}
          <text x="90" y="86" textAnchor="middle" className="donut-center-value">
            {centerValue}
          </text>
          <text x="90" y="106" textAnchor="middle" className="donut-center-label">
            {centerLabel}
          </text>
        </svg>

        <ul className="chart-legend">
          {segments.map((seg) => (
            <li key={seg.label} className="legend-item">
              <span className="legend-meta">
                <svg width="12" height="12" viewBox="0 0 12 12" aria-hidden="true">
                  <rect width="12" height="12" rx="3" fill={seg.color} />
                </svg>
                <span>{seg.label}</span>
              </span>
              <strong>
                {seg.value} <span className="legend-pct">({seg.pct}%)</span>
              </strong>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}

export interface BarDatum {
  readonly label: string;
  readonly noAsistio: number;
  readonly liberados: number;
  readonly recuperados: number;
}

interface GroupedBarChartProps {
  readonly title: string;
  readonly data: BarDatum[];
}

export function GroupedBarChart({ title, data }: GroupedBarChartProps) {
  const maxVal = Math.max(
    1,
    ...data.map((d) => Math.max(d.noAsistio, d.liberados, d.recuperados)),
  );
  const labelWidth = 175;
  const chartWidth = 280;
  const rowHeight = 46;
  const topPad = 24;
  const height = topPad + Math.max(1, data.length) * rowHeight + 16;

  return (
    <div className="chart-panel">
      <div className="chart-head-inline">
        <h3 className="chart-title">{title}</h3>
        <div className="mini-legend">
          <span>
            <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
              <rect width="10" height="10" rx="2" fill="#dc2626" />
            </svg>{' '}
            No asistió
          </span>
          <span>
            <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
              <rect width="10" height="10" rx="2" fill="#2563eb" />
            </svg>{' '}
            Liberados
          </span>
          <span>
            <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
              <rect width="10" height="10" rx="2" fill="#16a34a" />
            </svg>{' '}
            Recuperados
          </span>
        </div>
      </div>

      {data.length === 0 ? (
        <p className="kv">Sin datos para graficar.</p>
      ) : (
        <svg
          viewBox={`0 0 ${labelWidth + chartWidth + 40} ${height}`}
          className="bar-svg"
          role="img"
          aria-label={title}
        >
          {[0, 0.5, 1].map((tick) => {
            const x = labelWidth + tick * chartWidth;
            return (
              <g key={tick}>
                <line
                  x1={x}
                  y1={10}
                  x2={x}
                  y2={height - 16}
                  stroke="#e2e8f0"
                  strokeDasharray="3 3"
                />
                <text x={x} y={height - 2} textAnchor="middle" className="axis-label">
                  {Math.round(tick * maxVal)}
                </text>
              </g>
            );
          })}

          {data.map((d, idx) => {
            const y = topPad + idx * rowHeight;
            const shortLabel = d.label.length > 26 ? `${d.label.slice(0, 25)}…` : d.label;
            const wNo = (d.noAsistio / maxVal) * chartWidth;
            const wLib = (d.liberados / maxVal) * chartWidth;
            const wRec = (d.recuperados / maxVal) * chartWidth;
            return (
              <g key={d.label}>
                <text x={labelWidth - 10} y={y + 14} textAnchor="end" className="bar-label">
                  {shortLabel}
                </text>
                <rect x={labelWidth} y={y} width={Math.max(wNo, 2)} height="8" rx="3" fill="#dc2626" opacity={d.noAsistio > 0 ? 1 : 0.18} />
                {d.noAsistio > 0 ? (
                  <text x={labelWidth + wNo + 5} y={y + 8} className="bar-value">
                    {d.noAsistio}
                  </text>
                ) : null}
                <rect x={labelWidth} y={y + 11} width={Math.max(wLib, 2)} height="8" rx="3" fill="#2563eb" opacity={d.liberados > 0 ? 1 : 0.18} />
                {d.liberados > 0 ? (
                  <text x={labelWidth + wLib + 5} y={y + 19} className="bar-value">
                    {d.liberados}
                  </text>
                ) : null}
                <rect x={labelWidth} y={y + 22} width={Math.max(wRec, 2)} height="8" rx="3" fill="#16a34a" opacity={d.recuperados > 0 ? 1 : 0.18} />
                {d.recuperados > 0 ? (
                  <text x={labelWidth + wRec + 5} y={y + 30} className="bar-value">
                    {d.recuperados}
                  </text>
                ) : null}
              </g>
            );
          })}
        </svg>
      )}
    </div>
  );
}

interface RecoveryGaugeProps {
  readonly pct: number;
}

export function RecoveryGauge({ pct }: RecoveryGaugeProps) {
  const clamped = Math.max(0, Math.min(100, pct));
  const r = 30;
  const circ = 2 * Math.PI * r;
  const dash = (clamped / 100) * circ;
  return (
    <svg viewBox="0 0 80 80" className="gauge-svg" role="img" aria-label={`Tasa ${clamped}%`}>
      <circle cx="40" cy="40" r={r} fill="none" stroke="#e2e8f0" strokeWidth="8" />
      <circle
        cx="40"
        cy="40"
        r={r}
        fill="none"
        stroke={clamped >= 50 ? '#16a34a' : clamped > 0 ? '#d97706' : '#0f766e'}
        strokeWidth="8"
        strokeLinecap="round"
        strokeDasharray={`${dash} ${circ - dash}`}
        transform="rotate(-90 40 40)"
      />
      <text x="40" y="45" textAnchor="middle" className="gauge-text">
        {clamped}%
      </text>
    </svg>
  );
}
