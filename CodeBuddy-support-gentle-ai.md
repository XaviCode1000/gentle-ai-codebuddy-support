---
title: WorkBuddy Code en gentle-ai — resumen para revisión (borrador de PR)
date: 2026-12-18
status: borrador / pendiente de revisión
scope: rename con alias + RDD + WorkBuddy Code 5.0 + paridad full-tier + docs
repo: Gentleman-Programming/gentle-ai
branch: codebuddy-v5.3.1 (worktree gentle-ai-codebuddy-support)
---

# WorkBuddy Code en gentle-ai — resumen para revisión

## TL;DR

**WorkBuddy Code** es el nuevo nombre de **CodeBuddy Code** (rename anunciado por Tencent el 2026-12-15 junto con la versión **5.0**). El CLI sigue siendo el mismo: binario `codebuddy`, paquete npm `@tencent-ai/codebuddy-code`, raíz `~/.codebuddy`, `CODEBUDDY.md`, `CODEBUDDY_PROJECT_DIR`. Por eso gentle-ai ahora usa el id canónico **`workbuddy`** (display **WorkBuddy Code**) y conserva **`codebuddy`** como alias de compatibilidad en CLI, estado persistido, stop-hook y flags/env de background policy.

**Corrección a la nota anterior:** el RDD (fase 5) **ya está implementado y activo** en esta rama — no está diferido.

## Marco upstream (verificado el 2026-12-18; fuentes primarias al final de esta sección)

| Hecho | Valor |
|---|---|
| Rename | CodeBuddy → WorkBuddy Code, 2026-12-15 (news.cn 2026-12-16, workbuddy.cn/blog/34, workbuddy.ai/blog/36) |
| Versión | 5.0 (upgrade directo desde CodeBuddy; historial, memoria, Skills y MCP se conservan) |
| Paquete / binario | `@tencent-ai/codebuddy-code` (npm, 2.191.3) / `codebuddy` |
| Raíz de config | `~/.codebuddy` (global) y `.codebuddy` (proyecto); no existe `~/.workbuddy` |
| Memoria | `CODEBUDDY.md`; `AGENTS.md` como fallback; `CODEBUDDY_DISABLE_PARENT_MEMORY=1` |
| MCP | global `~/.codebuddy/mcp.json`; proyecto `<project>/.mcp.json` (`mcpServers`) |
| Hooks | settings.json; env `CODEBUDDY_PROJECT_DIR`; async `{async:true, asyncTimeout}` |
| Tool de delegación | `Agent` (antes `Task`) |
| 5.0 | `/goal`, Fork, Steer, `/btw`, Browser Use, CDP, sandbox/políticas de seguridad, `effort`, `skillOverrides` |

Fuentes primarias consultadas (2026-12-18): rename y 5.0 — news.cn, https://www.news.cn/sci-tech/20261216/453eee61df0f4a9684d7c9e485f9cc07/c.html ; https://www.workbuddy.cn/blog/34 ; https://www.workbuddy.ai/blog/36. Paquete npm y binario — https://www.npmjs.com/package/@tencent-ai/codebuddy-code. Directorio de configuración y MCP — https://www.codebuddy.ai/docs/cli/codebuddy-dir ; https://www.codebuddy.ai/docs/cli/mcp. Guía `/goal` — https://www.codebuddy.ai/docs/cli/goal. Migración 5.0 (`effort`, `skillOverrides`, deprecaciones, hooks) — https://www.tencentcloud.com/document/product/1316/87197 ; https://www.workbuddy.ai/docs/enterprise/222639533387513856.

## Alcance implementado

### 1. Identidad `workbuddy` con alias legacy

- `model.AgentWorkBuddy = "workbuddy"`; `model.AgentCodeBuddy` queda como alias de compilación y `model.NormalizeAgentID` mapea el valor legacy `"codebuddy"` → `workbuddy`.
- Catálogo: entrada única `workbuddy` / **WorkBuddy Code** / `~/.codebuddy`.
- Alias aceptado en `--agent`/`--agents`, en detección de configs, en `state.InstallState.InstalledAgents` (normalizado al leer, deduplicado, se persiste canónico), en `review stop-hook --agent`, y en `SelectionScopeFromInstallState`.
- Telemetría: `workbuddy` agregado al enum del contrato (se conserva `codebuddy` para binarios viejos); ambos valores aceptados.
- Flags/env de background policy: canónicos `--workbuddy-background-subagents` y `GENTLE_AI_WORKBUDDY_BACKGROUND_SUBAGENTS`; se aceptan los legacy `--codebuddy-background-subagents` y `GENTLE_AI_CODEBUDDY_BACKGROUND_SUBAGENTS`.
- Hooks instalados: la invocación nueva es `review stop-hook --agent workbuddy`; las invocaciones viejas `--agent codebuddy` siguen siendo comandos administrados y se retiran al reinstall/sync.

### 2. Adapter, assets y contratos en disco

- `internal/agents/workbuddy/` (antes `codebuddy/`), `internal/assets/codebuddy/` (directorio embebido conserva su nombre legacy para no duplicar assets sin cambios), `internal/reviewerprovider/workbuddy_adapter.go`, `internal/components/agentguidance/codebuddy_background.go` (función renombrada a WorkBuddy), `internal/cli/workbuddy_background.go`.
- Se preservan los contratos en disco existentes: `~/.codebuddy`, `CODEBUDDY.md`, marcadores `<!-- gentle-ai:codebuddy-background-subagents -->` (el bloque existente se reescribe en sitio, sin duplicar), y variables `CODEBUDDY_PROJECT_DIR`/`CODEBUDDY_DISABLE_PARENT_MEMORY`.
- **Fix MCP 5.0**: el MCP de usuario ahora se escribe en `~/.codebuddy/mcp.json` (la ruta que documenta el CLI); el proyecto sigue en `<project>/.mcp.json`. El viejo `~/.codebuddy/.mcp.json` no se toca.
- Runtime identity de RDD: `workbuddy` (el binario lanzado sigue siendo `codebuddy`).

### 3. RDD (fase 5) — ya presente y verificado

- `ContractReviewTransportV1` + `ContractImmutableReviewExecutorV1` anunciados para `workbuddy`.
- `WorkBuddyAdapter` (in-process, prompt-carried): lanza `codebuddy --print --tools "" --setting-sources "" --system-prompt ...` en un scratch vacío con puerto efímero.
- `receiptDrivenDevelopmentAgents` incluye `workbuddy`; `NativeAgentManifest` le instala los agentes `review-*` y Judgment Day; stop-hook in-process; paridad RDD verificada por tests.

### 4. WorkBuddy Code 5.0

- Guía nativa agregada al orquestador de WorkBuddy (`WorkBuddy Code 5.0 Native Capabilities`): `/goal <condition>` (`/goal clear`), Fork/Steer/`/btw`, Browser Use/CDP para validar UI con evidencia, políticas de seguridad/sandbox sin evadirlas, tool `Agent`, MCP con nombres `mcp__<server>__<tool>`, `effort` y `skillOverrides`.
- Hooks async: el esquema `async + asyncTimeout` ya se usaba para WorkBuddy y ahora está respaldado por la documentación 5.0.
- No se escribe configuración no verificada de sandbox/políticas: se documenta que el runtime las posee y gentle-ai las deja nativas.

### 5. Referencia de auditoría: Pi + Gentle Shell (en lugar de Claude Code)

Se auditó el adapter contra las convenciones de **Pi** (`internal/agents/pi`, `docs/pi.md`) y **Gentle Shell** (`gentle-pi`):

- **Ownership del runtime** (de Gentle Shell): el runtime dueño (WorkBuddy CLI) conserva prompts nativos, features 5.0 y delegación; gentle-ai solo escribe configuración administrada y guías — no reemplaza capacidades del CLI.
- **Redirección por entorno y rutas**: se documenta y prueba el contrato de env (`CODEBUDDY_PROJECT_DIR`) y se preservan raíces legacy, como Pi/Gentle Shell documentan su 🔑 `PI_CODING_AGENT_DIR`/`GENTLE_AI_PI_CONFIG_DIR`.
- **Contrato Adapter**: mismas reglas de capacidades (`Supports*` respaldadas por `CapabilityManifest`) y de instalación por archivos administrados.
- **Solo específico de WorkBuddy** (no copiado de Pi): el modelo de archivos (`~/.codebuddy`), hooks `settings.json`, transporte RDD prompt-carried in-process (Pi es host-relay vía `GENTLE_PI_REVIEW_RELAY_CONTRACT`), y `pi install` de paquetes compañeros.

### 6. Tests y ratchets

- Nuevos tests de alias: `asAgentIDs`/`defaultAgentsFromDetection` aceptan `codebuddy` → `workbuddy`; `state.Read` normaliza y deduplica `installed_agents`; stop-hook acepta `workbuddy` y el alias legacy; precedencia canonical > legacy en flag/env de background policy.
- Golden/ratchets actualizados deliberadamente: manifests y digests de capacidad, baseline de guías/orquestadores, schema de telemetría, documento de agentes.
- Validación manual aislada (HOME temporal): `install --agent workbuddy --component persona --component skills --component context7 --component permissions --scope global` → idempotente; `--agent codebuddy` → mismos archivos y estado `workbuddy`.

## Próximos pasos

1. Revisar el diff completo y la nota.
2. Correr `go test ./...` y `go vet ./...` en CI.
3. Abrir PR contra `Gentleman-Programming/gentle-ai` (y actualizar la nota si upstream cambia).
