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
  const rawMax = Math.max(
    1,
    ...data.map((d) => Math.max(d.noAsistio, d.liberados, d.recuperados)),
  );
  const step = rawMax <= 6 ? 1 : rawMax <= 12 ? 2 : Math.ceil(rawMax / 5);
  const maxVal = Math.ceil(rawMax / step) * step;
  const ticks: number[] = [];
  for (let v = 0; v <= maxVal; v += step) {
    ticks.push(v);
  }

  const labelWidth = 235;
  const chartWidth = 290;
  const rightPad = 36;
  const rowHeight = 50;
  const topPad = 14;
  const bottomPad = 28;
  const height = topPad + Math.max(1, data.length) * rowHeight + bottomPad;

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
              <rect width="10" height="10" rx="2" fill="#6b1f7c" />
            </svg>{' '}
            Liberados
          </span>
          <span>
            <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
              <rect width="10" height="10" rx="2" fill="#007a70" />
            </svg>{' '}
            Recuperados
          </span>
        </div>
      </div>

      {data.length === 0 ? (
        <p className="kv">Sin datos para graficar.</p>
      ) : (
        <svg
          viewBox={`0 0 ${labelWidth + chartWidth + rightPad} ${height}`}
          className="bar-svg"
          role="img"
          aria-label={title}
        >
          {ticks.map((tick) => {
            const x = labelWidth + (tick / maxVal) * chartWidth;
            return (
              <g key={tick}>
                <line
                  x1={x}
                  y1={topPad - 4}
                  x2={x}
                  y2={height - bottomPad + 2}
                  stroke={tick === 0 ? '#cbd5e1' : '#e2e8f0'}
                  strokeDasharray={tick === 0 ? undefined : '3 3'}
                />
                <text x={x} y={height - 8} textAnchor="middle" className="axis-label">
                  {tick}
                </text>
              </g>
            );
          })}

          {data.map((d, idx) => {
            const y = topPad + idx * rowHeight;
            const shortLabel = d.label.length > 34 ? `${d.label.slice(0, 33)}…` : d.label;
            const wNo = (d.noAsistio / maxVal) * chartWidth;
            const wLib = (d.liberados / maxVal) * chartWidth;
            const wRec = (d.recuperados / maxVal) * chartWidth;
            return (
              <g key={d.label}>
                <title>{`${d.label}: ${d.noAsistio} no asistió, ${d.liberados} liberados, ${d.recuperados} recuperados`}</title>
                {idx > 0 ? (
                  <line
                    x1={0}
                    y1={y - 6}
                    x2={labelWidth + chartWidth + rightPad - 8}
                    y2={y - 6}
                    stroke="#f1f5f9"
                  />
                ) : null}
                <text x={labelWidth - 12} y={y + 21} textAnchor="end" className="bar-label">
                  {shortLabel}
                </text>

                <rect x={labelWidth} y={y + 1} width={chartWidth} height="9" rx="3" fill="#f1f5f9" />
                {d.noAsistio > 0 ? (
                  <>
                    <rect x={labelWidth} y={y + 1} width={wNo} height="9" rx="3" fill="#dc2626" />
                    <text x={labelWidth + wNo + 6} y={y + 9} className="bar-value">
                      {d.noAsistio}
                    </text>
                  </>
                ) : null}

                <rect x={labelWidth} y={y + 13} width={chartWidth} height="9" rx="3" fill="#f1f5f9" />
                {d.liberados > 0 ? (
                  <>
                    <rect x={labelWidth} y={y + 13} width={wLib} height="9" rx="3" fill="#6b1f7c" />
                    <text x={labelWidth + wLib + 6} y={y + 21} className="bar-value">
                      {d.liberados}
                    </text>
                  </>
                ) : null}

                <rect x={labelWidth} y={y + 25} width={chartWidth} height="9" rx="3" fill="#f1f5f9" />
                {d.recuperados > 0 ? (
                  <>
                    <rect x={labelWidth} y={y + 25} width={wRec} height="9" rx="3" fill="#007a70" />
                    <text x={labelWidth + wRec + 6} y={y + 33} className="bar-value">
                      {d.recuperados}
                    </text>
                  </>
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
        stroke={clamped >= 50 ? '#007a70' : clamped > 0 ? '#d97706' : '#6b1f7c'}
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
