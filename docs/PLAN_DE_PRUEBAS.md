# Plan de Pruebas — GALE AURORA (Agenda Ambulatoria y No-Show)

Documento de planificación y verificación funcional, de reglas de negocio y de seguridad para **GALE AURORA (Centro Médico Aurora)**, alineado con la **Norma Técnica N°231**.

---

## 1. Objetivo y Alcance

Validar de extremo a extremo el comportamiento de la agenda ambulatoria, el cumplimiento estricto de las **7 reglas de negocio (R1–R7)**, los **criterios de aceptación (CA1–CA5)**, los **3 módulos de interfaz** y las **pruebas automatizadas de backend, frontend y seguridad**.

### Ambientes de prueba
| Ambiente | URL / Acceso | Base de Datos |
|---|---|---|
| **GCP Cloud Run (Demo activa)** | https://aurora-frontend-131876034273.southamerica-west1.run.app | Cloud SQL `aurora-pg18` (`hackaton_uc`, `Goose v20`) |
| **Local (Docker Compose)** | `http://127.0.0.1:3001` (API: `127.0.0.1:8081`) | `postgres:18.7-trixie` (`127.0.0.1:5433`, TLS 1.3 PQC) |

---

## 2. Precondiciones y Datos Base

- **Esquema activo:** `app` (**Goose `v20`**, `17` tablas, zona horaria `America/Santiago`, `datestyle = SQL, DMY`).
- **Volumen de datos inicial:**
  - `153` citas en `app.agenda` (`CIT-0001`..`CIT-0153`, centro `1` / Providencia, días `16/12/2026` al `18/12/2026`).
  - `132` pacientes en `app.pacientes` (`7` tipos de identificador).
  - `40` registros en `app.lista_espera`.
  - `396` registros en `app.historial_asistencia` (conservando el duplicado `PAC-206 | 02/11/2026`).
  - `8` profesionales (`PROF-01`..`PROF-08`), `76` especialidades NT N°231, `2` centros (`CEN-01`, `CEN-02`).
  - `0` registros iniciales en `app.ofertas_cupo` (secuencia en `1`).
- **Fecha de referencia del sistema:** `16/12/2026 12:00:00` (`app.fn_fecha_referencia()`).
- **Nota sobre CA2:** El caso **CA2** realiza escritura real e inmutable en `app.ofertas_cupo` (protegido por `trg_ofertas_cupo_no_delete`). Ejecutarlo al final o restaurar el respaldo limpio si se desea volver al estado inicial.

---

## 3. Matriz de Cobertura de Reglas de Negocio (R1–R7)

| Regla | Descripción | Capa de Validación | Casos Relacionados |
|---|---|---|---|
| **R1** | Flujo válido: `agendada → confirmada → llegó → atendida`. Desde `agendada` o `confirmada` → `cancelada` o `no_asistio`. Cualquier otro cambio se rechaza (`HTTP 409`). | Trigger BD `trg_agenda_validar_transicion_estado`, API Go, UI | `CA4`, `SEC-04`, `SEC-05` |
| **R2** | Un cupo se libera solo si la cancelación ocurre con **≥ 60 minutos** de anticipación. `no_asistio` nunca libera cupo. | API Go, SQL Dashboard, UI | `CA3`, `SEC-06`, `SEC-07`, `JEF-02` |
| **R3** | Orden de lista de espera: `Alta > Media > Baja` y luego `fecha_ingreso` más antigua primero. | SQL / API Go, UI | `CA1`, `SEC-08` |
| **R4** | Solo ofrecer a quien espere la **misma especialidad**, en el **mismo centro** y **sin otra cita a la misma hora**. | SQL / API Go, UI | `CA1`, `CA1-R4`, `SEC-08` |
| **R5** | Al rechazar o no contestar, el cupo avanza al siguiente elegible. Toda oferta es **inmutable** (no se puede borrar). | Trigger BD `trg_ofertas_cupo_no_delete`, permisos `app_runtime`, API, UI | `CA2`, `SEC-09`, `JEF-04`, `DB-02` |
| **R6** | Dos citas no pueden ocupar el mismo `box` a la misma hora en el mismo centro. | Restricción BD `excl_agenda_box_horario` (`btree_gist`) | `DB-01` |
| **R7** | Paciente con **≥ 2 `no_asistio`** en los últimos **90 días** respecto a la fecha de referencia lleva marca `Riesgo de inasistencia`. | SQL / API Go, UI | `CA5`, `SEC-03`, `JEF-05` |

---

## 4. Casos de Aceptación Existentes (CA1–CA5 + CA1-R4)

Todos pueden ejecutarse directamente desde el módulo **Modo QA** en la aplicación web.

| ID | Regla | Método y Endpoint | Entrada / Precondición | Resultado Esperado | Tipo |
|---|---|---|---|---|---|
| **CA1** | R3 / R4 | `GET /api/v1/demo/agenda/centro/1/especialidad/3/candidatos?cita_id=68` | Cita `CIT-0068` (Cardiología, `CEN-01`). `PAC-070` espera Cardiología pero en `CEN-02`. | `HTTP 200`. Excluye `PAC-070`. Orden exacto: **`PAC-022 → PAC-014 → PAC-031`**. | Solo lectura |
| **CA1-R4** | R4 | `GET /api/v1/demo/agenda/centro/1/especialidad/12/candidatos?cita_id=88` | Cita `CIT-0088` (Dermatología, `17/12/2026 11:00:00`). `PAC-060` ya tiene `CIT-0086` a esa misma hora. | `HTTP 200`. Salta a `PAC-060` y deja a **`PAC-061`** como `1°` candidato. | Solo lectura |
| **CA2** | R5 | `POST /api/v1/demo/ofertas-cupo/cita/{cita_id}/responder` | Body: `{ "paciente_id": 22, "respuesta": "rechaza", "fecha_hora": "17/12/2026 10:00:00" }` sobre `cita_id=68`. | `HTTP 200`. Registra ambas ofertas de forma inmutable en `app.ofertas_cupo` (`total_ofertas_cita: 2`) y avanza a **`PAC-014`**. | **Escritura BD** |
| **CA3** | R2 | `POST /api/v1/demo/agenda/evaluar-cancelacion` | Body: `{ "cita_inicio": "17/12/2026 10:00:00", "cancelada_en": "17/12/2026 09:30:00" }`. | `HTTP 200`. `minutos_anticipacion: 30`, **`cupo_liberado: false`**. | Solo lectura |
| **CA4** | R1 | `POST /api/v1/demo/agenda/validar-transicion` | Body: `{ "estado_actual": "atendida", "intento": "no_asistio" }`. | **`HTTP 409`**. `permitido: false`, `resultado: "rechazado"`. | Solo lectura |
| **CA5** | R7 | `GET /api/v1/demo/pacientes/52/riesgo-inasistencia?fecha=16/12/2026` | `PAC-052` tiene inasistencias el `05/10/2026` y `20/11/2026`. | `HTTP 200`. `inasistencias_ultimos_90_dias: 2`, **`riesgo_inasistencia: true`**. | Solo lectura |

---

## 5. Casos de Prueba Funcionales por Módulo

### 5.1 Portal de Acceso y Barra Superior (`POR-*`)
| ID | Escenario | Pasos | Resultado Esperado |
|---|---|---|---|
| **POR-01** | Carga inicial y estado de servicios | Abrir la URL principal de la app. | Se muestra el logo **Centro Médico Aurora**, hero **GALE AURORA** con `Fecha de corte 16/12/2026`, las 3 tarjetas de módulo y los indicadores **`✓ API OK`** y **`✓ BD OK`** en verde (vía `/readyz`). |
| **POR-02** | Navegación sin tabs | Ingresar a Secretaria, Jefa del Centro o Modo QA. | La barra superior muestra el contexto activo y el botón **`← Inicio`**; al hacer clic regresa al portal. |

### 5.2 Módulo Agenda Secretaria (`SEC-*`)
| ID | Escenario | Pasos | Resultado Esperado |
|---|---|---|---|
| **SEC-01** | Filtros territoriales en cascada | Abrir selector de sede (`Providencia (999001) ▾`) y cambiar Región / Comuna / Centro. | Solo se muestran regiones y comunas que tienen centros activos con agenda. |
| **SEC-02** | Calendario por boxes (`09:00`–`19:00`) | Seleccionar `16/12/2026`. | Columnas paralelas `B1`..`B8` ordenadas por hora, encabezados sticky con badge `BOX`, código NT N°231 (`07-003`), especialidad completa sin recortar y profesional (`PROF-01`..`PROF-08`). |
| **SEC-03** | Alerta visual de riesgo R7 | Revisar el `16/12/2026` o filtrar con chip `⚠ Riesgo`. | Aparecen los `5` casos del día en rojo sin descuadrar la tarjeta (incluye `PAC-052`). |
| **SEC-04** | Transición válida R1 | Abrir una cita `agendada` y presionar `Confirmar` o `Llegó` según botones habilitados. | Solo se muestran botones válidos para el estado actual; el cambio persiste en BD y actualiza los contadores de chips. |
| **SEC-05** | Transición inválida R1 bloqueada | Intentar `atendida → no_asistio` vía API (`PATCH /api/v1/demo/agenda/{id}/estado`). | Backend devuelve `HTTP 409` rechazado por el trigger de PostgreSQL. |
| **SEC-06** | Cancelación a tiempo (≥ 60 min) | Ajustar reloj de referencia a `16/12/2026 09:00:00` y cancelar una cita de las `11:00`. | Se marca como **Cupo liberado** y se habilita el botón para ofrecerlo a lista de espera. |
| **SEC-07** | Cancelación tardía (< 60 min) o `no_asistio` | Cancelar una cita faltando `30` min según el reloj de referencia. | Aparece como **No liberable** y no permite ofrecer el cupo. |
| **SEC-08** | Ranking de candidatos en Drawer (R3/R4) | Abrir el panel lateral de un cupo liberado. | Muestra candidatos del mismo centro y especialidad, sin choque horario, ordenados por prioridad y antigüedad. |
| **SEC-09** | Registro inmutable de ofertas (R5) | Registrar `Rechazó` o `No contestó` en el Drawer. | La oferta queda registrada sin botones de editar/eliminar y el cupo pasa al siguiente candidato. |
| **SEC-10** | Buscador y limpieza rápida | Buscar `PAC-052` o `Cardiología` y luego presionar `Limpiar`. | Filtra en tiempo real las tarjetas y restaura la vista completa al limpiar. |

### 5.3 Módulo Dashboard Jefa del Centro (`JEF-*`)
| ID | Escenario | Pasos | Resultado Esperado |
|---|---|---|---|
| **JEF-01** | Carga de KPIs iniciales (`16/12`–`18/12/2026`) | Entrar a **Jefa del Centro**. | Muestra en tiempo real desde PostgreSQL: `153` citas totales, `5` cupos liberados, `0` recuperados (`0%`), `9` no asistió. |
| **JEF-02** | Filtro por especialidad NT N°231 | Seleccionar `07-003 - Cardiología` y presionar `Aplicar Filtros`. | KPIs, dona, gráfico de barras y tablas se recalculan exactamente para Cardiología. |
| **JEF-03** | Gráficos proporcionados y ejes exactos | Revisar sección de gráficos en escritorio y móvil. | Dona centrada y proporcional; barras agrupadas con eje X en enteros exactos (`0, 1, 2, 3`), sin trazos falsos en `0` y etiquetas NT N°231 legibles. |
| **JEF-04** | Auditoría inmutable R5 | Revisar tabla **Historial de Ofertas** y probar filtros por estado/búsqueda. | Solo lectura (sin botones de eliminar ni editar). |
| **JEF-05** | Recordatorios priorizados R7 por fecha | Filtrar `Desde: 16/12/2026`, `Hasta: 16/12/2026`, luego `16/12`–`18/12/2026`. | Con solo `16/12` muestra `1` registro (`PAC-052`); con `16/12`–`18/12` muestra los `11` registros en riesgo ordenados por fecha y cantidad de inasistencias. |

### 5.4 Integridad en Base de Datos (`DB-*`)
| ID | Escenario | Resultado Esperado |
|---|---|---|
| **DB-01** | Insertar cita solapada en mismo centro, box y horario (**R6**) | PostgreSQL rechaza el `INSERT` por violar la restricción `excl_agenda_box_horario`. |
| **DB-02** | Intentar `DELETE FROM app.ofertas_cupo` (**R5**) | PostgreSQL rechaza la operación por el trigger `trg_ofertas_cupo_no_delete` y permisos de `app_runtime`. |
| **DB-03** | Intentar DDL (`CREATE TABLE`) con usuario `app_runtime` | PostgreSQL deniega el permiso en esquemas `app` y `public`. |

---

## 6. Pruebas Automatizadas y de Seguridad Existentes

| Suite / Comando | Qué valida | Último Resultado |
|---|---|---|
| `.\scripts\dev.ps1 test` | Tests unitarios Go + endpoints (`agenda`, `dashboard`, `casos_aceptacion`, `ofertas_cupo`, `lista_espera`, `historial_asistencia`, `pacientes`, `profesionales`, `territorio`, `clock`, `timex`). | **PASS** |
| `.\scripts\dev.ps1 security-check` | Suite negativa Go con `-race`, handshake **TLS 1.3 PQC (`X25519MLKEM768`)**, mínimo privilegio `app_runtime`, Anti-BOPLA (`400`), payload `> 1 MiB` (`413`), CORS estricto y headers. | **4/4 PASS** |
| `.\frontend\scripts\dev.ps1 security-check` | Escaneo estático sin XSS/SDKs cloud, auditoría npm sin vulnerabilidades, build offline (`--network=none`, cero `.map`), `vitest` (`client.test.ts`), imagen `UID 101` sin Node y headers CSP/Trusted Types. | **5/5 PASS** |
| `trivy image ... --severity HIGH,CRITICAL --exit-code 1` | Escaneo de vulnerabilidades del contenedor frontend (`alpine 3.24` actualizado con `apk upgrade --no-cache`). | **0 CVEs (PASS)** |
| **GitHub Actions** (`Frontend CI Security & Build`) | Gitleaks (sin secretos expuestos), build aislado, Trivy y generación de SBOM CycloneDX. | **Configurado en `.github/workflows/frontend-ci.yml`** |

---

## 7. Procedimiento para Volver al Estado Limpio

Para repetir pruebas desde cero (especialmente tras ejecutar **CA2**):

- **En local (PowerShell):**
  ```powershell
  docker cp .\db\backups\hackaton_uc_baseline_v19.dump hackaton_uc_postgres:/tmp/restore.dump
  docker exec -u postgres hackaton_uc_postgres pg_restore --clean --if-exists --no-owner -d hackaton_uc /tmp/restore.dump
  docker exec -u postgres hackaton_uc_postgres rm -f /tmp/restore.dump
  .\scripts\dev.ps1 migrate
  ```
- **En GCP (Cloud SQL):** restaurar el snapshot creado con `gcloud sql backups restore <BACKUP_ID> --restore-instance=aurora-pg18 --project=gdp-event-vody4v`.

---

## 8. Registro de Ejecución Manual (Plantilla QA)

| Fecha | Ambiente | Tester | Caso / Suite | Estado (`PASS` / `FAIL`) | Observaciones / Evidencia |
|---|---|---|---|---|---|
| `DD/MM/YYYY` | GCP / Local | | `CA1` | | |
| `DD/MM/YYYY` | GCP / Local | | `CA1-R4` | | |
| `DD/MM/YYYY` | GCP / Local | | `CA2` | | |
| `DD/MM/YYYY` | GCP / Local | | `CA3` | | |
| `DD/MM/YYYY` | GCP / Local | | `CA4` | | |
| `DD/MM/YYYY` | GCP / Local | | `CA5` | | |
| `DD/MM/YYYY` | GCP / Local | | `SEC-01..SEC-10` | | |
| `DD/MM/YYYY` | GCP / Local | | `JEF-01..JEF-05` | | |
| `DD/MM/YYYY` | GCP / Local | | `DB-01..DB-03` | | |
