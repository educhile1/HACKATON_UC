-- name: GetSystemClock :one
SELECT
  app.fn_fecha_referencia()::timestamptz AS reference_time,
  NOW()::timestamptz AS real_now,
  current_setting('TimeZone')::text AS db_timezone;

-- name: UpsertReferenceTime :one
INSERT INTO app.configuracion_sistema (clave, valor, actualizado_en)
VALUES ('fecha_referencia', $1, NOW())
ON CONFLICT (clave) DO UPDATE
  SET valor = EXCLUDED.valor,
      actualizado_en = NOW()
RETURNING
  valor::timestamptz AS reference_time,
  actualizado_en AS updated_at;
