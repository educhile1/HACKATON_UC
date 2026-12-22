# Baseline Backup — `hackaton_uc` (Goose v19)

Copia limpia tomada el `22/12/2026` en estado inicial:
- **Migraciones:** `00001` .. `00019` (`app.goose_db_version = 19`)
- **Datos:** `16` regiones, `346` comunas, `2` centros, `7` tipos de identificador, `76` especialidades, `2` tipos de consulta, `6` estados de cita, `7` transiciones R1, `3` prioridades de espera, `8` profesionales, `132` pacientes, `40` lista de espera, `396` historial de asistencia, `153` agenda, `4` estados de oferta, `0` ofertas de cupo (secuencia en `1`).
- **Triggers activos:** `trg_agenda_calcular_fecha_fin`, `trg_agenda_validar_transicion_estado` (R1), `trg_ofertas_cupo_no_delete` (R5).

## Archivos
- `hackaton_uc_baseline_v19.dump` — formato binario comprimido (`pg_dump -Fc`), ideal para `pg_restore`.
- `hackaton_uc_baseline_v19.sql` — SQL plano legible (`--clean --if-exists`), ideal para inspeccionar o abrir en DBeaver/pgAdmin.

## Cómo restaurar al estado inicial (PowerShell)
```powershell
docker cp .\db\backups\hackaton_uc_baseline_v19.dump hackaton_uc_postgres:/tmp/restore.dump
docker exec -u postgres hackaton_uc_postgres pg_restore --clean --if-exists --no-owner -d hackaton_uc /tmp/restore.dump
docker exec -u postgres hackaton_uc_postgres rm -f /tmp/restore.dump
```
