# WorkBuddy Code support: rename with alias, RDD parity and 5.0 capabilities

Worktree /home/xavi/Projects/AI/gentle-ai-codebuddy-support · branch codebuddy-v5.3.1 · base 9ce08562b.
Authorized by the user: rename the agent to `workbuddy` with a legacy `codebuddy` alias, complete RDD (phase 5), WorkBuddy Code 5.0 capabilities, full-tier parity, docs and brand; audit reference is Pi + Gentle Shell. No push, PR or merge authorized.

## Specs

S1 — The adapter is specific and unique for the CodeBuddy/WorkBuddy CLI; this sandbox exists for it. Verbatim:
"About “Adapter Claude Code” (claude) in the “Arquitectura de gentle-ai (este checkout)” diagram (gentle-ai-architecture): para que sirve este adaptador de **claude code** lo que necesitamos es un adaptador especefico y unico para codeboddy cli por eso hemos creado este sandbox"

S2 — Reference model is Pi + Gentle Shell instead of Claude Code. Verbatim:
"en lugar de claude prefiero que lo habas contra gentle-shell o PI"
Decision: "Pi + Gentle Shell — Usar el adapter Pi y las convenciones de gentle-pi como referencia de guidance y ODD"

S3 — Total support for WorkBuddy Code. Verbatim:
"debemos darle soporte total a ** WorkBuddy Code**"

S4 — Identity: rename to workbuddy with alias. Verbatim decision:
"Renombrar a workbuddy con alias — Nuevo id/display workbuddy; compatibilidad con codebuddy y ~/.codebuddy para instalaciones existentes"

S5 — Scope of total support. Verbatim selected decisions:
- "RDD completo (fase 5) — Review transport, agentes review-* y boundary de reviewer inmutable validado"
- "Capacidades 5.0 — Guías/hooks/permisos para Goal mode, Fork/Steer, Browser Use, CDP y sandbox"
- "Paridad full-tier — Todos los componentes que recibe un agente full tier, verificados end-to-end"
- "Docs y marca — README, docs/agents.md, comando de instalación y display name WorkBuddy Code"

## Tasks

- [x] T1 — Rename agent identity to `workbuddy` with a legacy `codebuddy` alias across model, catalog, factory, CLI flags, install state and telemetry allowlist. S3, S4. Route: parent. Commit: db6ac36bd.
- [x] T2 — Rename the adapter package, embedded assets and managed markers to workbuddy while preserving legacy on-disk contracts (`~/.codebuddy`, markers, hook commands) with alias/migration. S1, S4. Route: parent. Commit: db6ac36bd.
- [x] T3 — Complete and verify RDD phase 5 under workbuddy: capability contracts, review-* assets, reviewerprovider transport, stop hook, receiptDrivenDevelopmentAgents and parity tests. S5. Route: parent. Commit: db6ac36bd.
- [x] T4 — Model WorkBuddy Code 5.0 capabilities honestly (Goal mode, Fork/Steer, Browser Use/CDP, sandbox) in guidance, hooks and permissions only where CLI behavior is verified. S5. Route: parent. Commit: 5d04c636c.
- [x] T5 — Full-tier parity: isolated end-to-end install/sync/uninstall and idempotency for workbuddy and the legacy alias. S5. Route: parent. Commit: db6ac36bd, 5d04c636c.
- [x] T6 — Docs and brand: README, docs/agents.md, install resolver, PR note; Pi + Gentle Shell audit narrative. S2, S5. Route: parent. Commit: db6ac36bd, 5d04c636c, docs commit.
- [x] T7 — Final verification: focused and full suites, differential checks for shared code, Risk line, native review assessment. S5. Route: parent + verifier. Commit: docs commit (this file).

## Log

L1 (user, verbatim): "About “Adapter Claude Code” (claude) in the “Arquitectura de gentle-ai (este checkout)” diagram (gentle-ai-architecture): para que sirve este adaptador de **claude code** lo que necesitamos es un adaptador especefico y unico para codeboddy cli por eso hemos creado este sandbox"

L2 (user, verbatim): "en lugar de claude prefiero que lo habas contra gentle-shell o PI, y debemos darle soporte total a ** WorkBuddy Code** .

 y tengo una pregunta estamos usando la codeBuddy o WorkBuddy Code (lanzado el 15 de diciembre de 2026 como la versión 5.0) marca el salto de un simple asistente de programación en el editor (CodeBuddy) a un agente autónomo completo capaz de operar navegadores, validar su propia interfaz y trabajar dentro de una plataforma unificada de productividad ?"

L3 (user decisions, verbatim): identidad "Renombrar a workbuddy con alias"; alcance "RDD completo (fase 5), Capacidades 5.0, Paridad full-tier, Docs y marca"; referencia "Pi + Gentle Shell".

L4 (evidence): Web primary sources confirm Tencent renamed CodeBuddy to WorkBuddy Code on 2026-12-15 with version 5.0; upgrades keep history, global memory, Skills and MCP config. npm package remains @tencent-ai/codebuddy-code and binary codebuddy; rename rollout is progressive (sources: news.cn 2026-12-16, workbuddy.cn/blog/34, workbuddy.ai/blog/36, tencentcloud.com/docs/1316/84416).
Explorer map (mxt40hrp-2-oceu / mxt40tp9-3-j9gk): RDD for codebuddy is already fully implemented in this branch (ContractReviewTransportV1 + ContractImmutableReviewExecutorV1 advertised, internal/reviewerprovider/codebuddy_adapter.go in-process, review-* assets, receiptDrivenDevelopmentAgents). No agent-ID alias mechanism exists today; closest patterns are kimi config-dir fallback and retired hook-command cleanup. Pi + Gentle Shell ownership: Pi runtime prompts/persona/delegation are owned by gentle-pi; gentle-ai provisions packages/MCP/overlays.

L5 (evidence, 2026-12-18): Implementation commits db6ac36bd (identity rename + alias + RDD/MCP/hooks) and 5d04c636c (5.0 guidance, background aliases, baselines) on branch codebuddy-v5.3.1; the original single commit c61371b was split after native review START refused it with lens_context_budget_exceeded (candidate evidence over the 200 KiB budget). Focused suites green for model, catalog, agents, assets, state, system, telemetry, installcmd, skillregistry, reviewerprovider, agentguidance, agenthooks, reviewassets, telemetryruntime, permissions, mcp, engram, cli, tui, app. Differential check against HEAD over install --agent claude-code/opencode, telemetry runtime codebuddy --json and review stop-hook --agent claude-code/codex produced identical stdout, stderr, exit code and generated files. Isolated HOME e2e: install --agent workbuddy (persona, skills, context7, permissions) writes ~/.codebuddy/mcp.json, ~/.codebuddy/agents/gentle-ai-orchestrator.md with the 5.0 section, review-* and JD agents, hooks --agent workbuddy; second run byte-idempotent; --agent codebuddy produces identical files and persists installed_agents ["workbuddy"]. gofmt and go vet clean. Full go test ./... (PATH without mise command-wrappers): only pre-existing environment-only failures TestEngramPathGuidanceDefault (cli), TestUserInstallFailsFastWhileAnotherOperationHoldsTheLock and TestUserFrozenLockAcquisition (shellinstaller, CapInh must be zero), all reproduced identically on HEAD base. CommonMark pandoc smoke in TestRejectedValidatorDispositionCompiledCLI skipped when pandoc is unavailable; with mise shim it fails on mise trust under overridden HOME (environmental).

L6 (slice boundary): harness reported 1182 authored changed lines across the branch range (lock files excluded), past the ~400-line advisory. This is one coherent work unit (identity rename + required compatibility + docs); review candidate is the committed range c61371b^..HEAD (before the ODD doc commit).

L7 (review budget): The first single implementation commit c61371b exceeded the native reviewer lens context budget (ApprovedRuntimeContextBudget = 200 KiB, measured over the complete --no-renames patch block). History was rebuilt into chained commits db6ac36bd (≈111 KB patch) and 5d04c636c (≈68 KB patch) plus the passive docs commit so each candidate fits under the budget; the embedded asset directory keeps its legacy `codebuddy` name because renaming it duplicated ~110 KB of unchanged review assets in reviewer evidence.

L8 (correction): Native review of commit A (lineage review-52de24686c40c0f7) raised R3-001 (CRITICAL, reliability): on the plain-token install path the legacy-hook prune compared the raw stored command against the unprefixed invocation body, so a sync kept the old codebuddy stop hook and added the workbuddy hook (duplicate reminders). Fixed in internal/components/agenthooks/claude.go by matching hookInvocationBody(cmd); regression test TestWorkBuddyPlainTokenInstallRetiresLegacyCodeBuddyStopHook added (RED observed before the fix). Commits rewritten: A=db6ac36bd, B=5d04c636c, docs commit updated.

L9 (native review, 2026-12-18): Slice A (range 9ce08562b..db6ac36bd) lineage review-52de24686c40c0f7: risk/readability/reliability lenses + provider refuter raised R3-001 (CRITICAL, plain-token legacy stop-hook duplicate); one bounded correction applied (internal/components/agenthooks/claude.go matches hookInvocationBody(cmd); test TestWorkBuddyPlainTokenInstallRetiresLegacyCodeBuddyStopHook observed RED then GREEN); targeted validator approved; acknowledge-approved completed and authority burned. Slice B (range db6ac36bd..5d04c636c) lineage review-c5ce6fadc26b3c7a: approved and acknowledged (burned); non-blocking advisory findings R2-001, R2-002, R2-003, R3-001 recorded in the review record as later follow-ups. Slice C (docs) assessed passive with reviewDue=false (structural readback is the complete check). Risk: item 3 (shared CLI/state/telemetry/hooks/parsers changed alongside the requested rename; differential checks prove sibling agents unchanged).

L10 (verification and 5.0 source evidence, 2026-12-18): Independent gentle-ai-verify on range 9ce08562b..10696873b returned S1 PASS, S2 PASS, S3 PASS, S4 PASS, S5 partial for missing primary-source evidence in the Log for the 5.0 guidance specifics and two stale internal paths in the PR note. Both are fixed in this docs commit: primary sources recorded here — rename/5.0 news.cn https://www.news.cn/sci-tech/20261216/453eee61df0f4a9684d7c9e485f9cc07/c.html ; https://www.workbuddy.cn/blog/34 ; https://www.workbuddy.ai/blog/36 ; npm https://www.npmjs.com/package/@tencent-ai/codebuddy-code ; config/MCP https://www.codebuddy.ai/docs/cli/codebuddy-dir and https://www.codebuddy.ai/docs/cli/mcp ; /goal https://www.codebuddy.ai/docs/cli/goal ; 5.0 migration effort/skillOverrides/deprecations https://www.tencentcloud.com/document/product/1316/87197 ; async hooks https://www.workbuddy.ai/docs/enterprise/222639533387513856 — and the PR note now names internal/assets/codebuddy and internal/components/agentguidance/codebuddy_background.go. Verifier confirmed build, focused tests, cli/tui/app/skillregistry suites, differential sibling equivalence, alias install parity, legacy hook retirement on both plain-token and baked-path forms, and RDD parity (S5 remainder PASS). Environment-only pre-existing failures remain: cli/TestEngramPathGuidanceDefault, shellinstaller lock/node e2e tests (CapInh must be zero in this sandbox; not touched by this diff). Structural readback of this docs-only delta is complete. Risk: item 3 (shared CLI/state/telemetry/hooks/parsers code changed alongside the requested rename; differential checks show sibling behavior identical). Advisory follow-ups recorded from native reviews (non-blocking, separate later work): telemetry collector schema event.schema.json maxItems 19 vs 20 agent enum values; telemetry host label overloaded for agent-definition directory selection; WorkBuddy background env source message collapses canonical/legacy variable name; resolveWorkBuddyBackgroundCLI doc comment placement; codebuddyAdapter test helper name; legacy ratchet comment wording.
