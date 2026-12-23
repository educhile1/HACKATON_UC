import { useEffect, useId, useMemo, useRef, useState } from 'react';

interface ChileDatePickerProps {
  readonly label: string;
  readonly value: string; // DD/MM/YYYY
  readonly onChange: (nextValue: string) => void;
  readonly min?: string; // DD/MM/YYYY
  readonly max?: string; // DD/MM/YYYY
}

const MESES = [
  'Enero',
  'Febrero',
  'Marzo',
  'Abril',
  'Mayo',
  'Junio',
  'Julio',
  'Agosto',
  'Septiembre',
  'Octubre',
  'Noviembre',
  'Diciembre',
];

const DIAS_SEMANA = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sá', 'Do'];
const QUICK_DATES = ['16/12/2026', '17/12/2026', '18/12/2026'];

function parseClDate(value: string): { year: number; month: number; day: number } | null {
  const parts = value.trim().split('/');
  if (parts.length !== 3) return null;
  const day = Number(parts[0]);
  const month = Number(parts[1]);
  const year = Number(parts[2]);
  if (!Number.isInteger(day) || !Number.isInteger(month) || !Number.isInteger(year)) return null;
  if (year < 1900 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31) return null;
  const check = new Date(year, month - 1, day);
  if (check.getFullYear() !== year || check.getMonth() !== month - 1 || check.getDate() !== day) {
    return null;
  }
  return { year, month, day };
}

function formatClDate(year: number, month: number, day: number): string {
  return `${String(day).padStart(2, '0')}/${String(month).padStart(2, '0')}/${String(year)}`;
}

function toKey(d: { year: number; month: number; day: number }): number {
  return d.year * 10000 + d.month * 100 + d.day;
}

export function ChileDatePicker({ label, value, onChange, min, max }: ChileDatePickerProps) {
  const parsedValue = useMemo(() => parseClDate(value), [value]);
  const minKey = useMemo(() => {
    const p = min ? parseClDate(min) : null;
    return p ? toKey(p) : null;
  }, [min]);
  const maxKey = useMemo(() => {
    const p = max ? parseClDate(max) : null;
    return p ? toKey(p) : null;
  }, [max]);

  const [open, setOpen] = useState(false);
  const [viewYear, setViewYear] = useState(parsedValue?.year ?? 2026);
  const [viewMonth, setViewMonth] = useState(parsedValue?.month ?? 12);
  const rootRef = useRef<HTMLDivElement>(null);
  const popupId = useId();

  useEffect(() => {
    if (!open) return;
    function handlePointerDown(event: MouseEvent) {
      if (rootRef.current && !rootRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        setOpen(false);
      }
    }
    document.addEventListener('mousedown', handlePointerDown);
    document.addEventListener('keydown', handleKeyDown);
    return () => {
      document.removeEventListener('mousedown', handlePointerDown);
      document.removeEventListener('keydown', handleKeyDown);
    };
  }, [open]);

  function toggleOpen() {
    if (!open && parsedValue) {
      setViewYear(parsedValue.year);
      setViewMonth(parsedValue.month);
    }
    setOpen((prev) => !prev);
  }

  function stepMonth(delta: number) {
    let nextMonth = viewMonth + delta;
    let nextYear = viewYear;
    if (nextMonth < 1) {
      nextMonth = 12;
      nextYear -= 1;
    } else if (nextMonth > 12) {
      nextMonth = 1;
      nextYear += 1;
    }
    setViewYear(nextYear);
    setViewMonth(nextMonth);
  }

  function isDisabled(year: number, month: number, day: number): boolean {
    const key = toKey({ year, month, day });
    if (minKey !== null && key < minKey) return true;
    if (maxKey !== null && key > maxKey) return true;
    return false;
  }

  function selectDate(year: number, month: number, day: number) {
    if (isDisabled(year, month, day)) return;
    onChange(formatClDate(year, month, day));
    setOpen(false);
  }

  const calendarCells = useMemo(() => {
    const firstDay = new Date(viewYear, viewMonth - 1, 1);
    const mondayOffset = (firstDay.getDay() + 6) % 7;
    const daysInMonth = new Date(viewYear, viewMonth, 0).getDate();
    const cells: Array<{ day: number | null; key: string }> = [];
    for (let i = 0; i < mondayOffset; i += 1) {
      cells.push({ day: null, key: `e-${String(i)}` });
    }
    for (let d = 1; d <= daysInMonth; d += 1) {
      cells.push({ day: d, key: `d-${String(d)}` });
    }
    return cells;
  }, [viewMonth, viewYear]);

  const selectedKey = parsedValue ? toKey(parsedValue) : null;

  return (
    <div className="dp-root" ref={rootRef}>
      <button
        type="button"
        className={open ? 'dp-trigger dp-trigger-open' : 'dp-trigger'}
        aria-haspopup="dialog"
        aria-expanded={open}
        aria-controls={open ? popupId : undefined}
        aria-label={`${label}: ${value || 'sin fecha'}`}
        onClick={toggleOpen}
      >
        <span className="dp-value">{value || 'DD/MM/YYYY'}</span>
        <svg
          className="dp-icon"
          width="17"
          height="17"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          aria-hidden="true"
        >
          <rect x="3" y="4" width="18" height="18" rx="2" />
          <path d="M16 2v4M8 2v4M3 10h18" />
        </svg>
      </button>

      {open ? (
        <div
          id={popupId}
          role="dialog"
          aria-label={`Seleccionar fecha para ${label}`}
          className="dp-popover"
        >
          <div className="dp-head">
            <button
              type="button"
              className="dp-nav-btn"
              aria-label="Mes anterior"
              onClick={() => stepMonth(-1)}
            >
              ‹
            </button>
            <strong className="dp-month-label">
              {MESES[viewMonth - 1]} {viewYear}
            </strong>
            <button
              type="button"
              className="dp-nav-btn"
              aria-label="Mes siguiente"
              onClick={() => stepMonth(1)}
            >
              ›
            </button>
          </div>

          <div className="dp-weekdays" aria-hidden="true">
            {DIAS_SEMANA.map((wd) => (
              <span key={wd}>{wd}</span>
            ))}
          </div>

          <div className="dp-days">
            {calendarCells.map((cell) => {
              if (cell.day === null) {
                return <span key={cell.key} className="dp-day-empty" />;
              }
              const dayNum = cell.day;
              const disabled = isDisabled(viewYear, viewMonth, dayNum);
              const isSelected = selectedKey === toKey({ year: viewYear, month: viewMonth, day: dayNum });
              return (
                <button
                  key={cell.key}
                  type="button"
                  disabled={disabled}
                  className={isSelected ? 'dp-day dp-day-selected' : 'dp-day'}
                  aria-label={formatClDate(viewYear, viewMonth, dayNum)}
                  aria-pressed={isSelected}
                  onClick={() => selectDate(viewYear, viewMonth, dayNum)}
                >
                  {dayNum}
                </button>
              );
            })}
          </div>

          <div className="dp-quick">
            {QUICK_DATES.map((qd) => {
              const p = parseClDate(qd);
              const disabled = p ? isDisabled(p.year, p.month, p.day) : true;
              const isSelected = value === qd;
              return (
                <button
                  key={qd}
                  type="button"
                  disabled={disabled}
                  className={isSelected ? 'dp-quick-btn dp-quick-btn-active' : 'dp-quick-btn'}
                  onClick={() => {
                    onChange(qd);
                    setOpen(false);
                  }}
                >
                  {qd.slice(0, 5)}
                </button>
              );
            })}
          </div>
        </div>
      ) : null}
    </div>
  );
}
