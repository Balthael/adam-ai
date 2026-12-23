# Adam-Orchestrator functional capabilities · v0.1.5-preview
Laboratory baseline: `v0.1.4-preview` (`a6d4d29bd`). Release parent: `v0.1.4-preview.1` (`cea39a0d2`). Distribution: owner-selected direct push, size exception for this release only (L14–L15).
Checks: focused Go tests and isolated Linux/OpenCode functional probes. No installer validation, release operation or use of a signed-in remote model.

## Specs
- S1. «Inspeccionar la definición generada de Adam-Orchestrator y los permisos efectivos de OpenCode.»
- S2. «Identificar qué capacidades ofrece realmente cada MCP al agente y cuáles están restringidas.»
- S3. «Implementar el acceso controlado a capacidades útiles: - Engram: memoria aislada por proyecto. - CodeGraph: consulta de código autorizado. - Playwright: comprobaciones en un laboratorio local. - Lectura: archivos expresamente autorizados.»
- S4. «Utilizar las capacidades y permisos nativos de OpenCode. No construir otro runtime, broker o servidor MCP.»
- S5. «Mantener la aprobación humana, el aislamiento por proyecto y las restricciones sobre acciones externas.»
- S6. «Demostrar el recorrido completo con un proyecto sintético: lectura autorizada, análisis de código, evidencia, hallazgo e informe generado por el agente.»
- S7. «Verificar las herramientas realmente disponibles para Adam-Orchestrator, no solamente su estado Connected.»
- S8. «Conservar la instalación global, las preferencias de modelos, las skills y los MCP existentes.»
- S9. «No repetir las validaciones del instalador. No limitar la entrega a documentación o configuración. Necesitamos una demostración funcional del agente.»
- S10. «Preparar v0.1.5-preview para distribución por GitHub una vez verificado el incremento.»
- S11. «adam_user_engram», «adam_user_codegraph», «adam_user_playwright»: «manteniendo el aislamiento por proyecto y los permisos específicos de cada capacidad.» «No modificar nuevamente el instalador. No ampliar permisos de otros agentes.»
- S12. «Si no existe, documenta la limitación del Host Adapter y conserva los MCP afectados como conectados, pero no disponibles para Adam-Orchestrator.»
- S13. «Continúa inmediatamente con la capacidad de lectura autorizada que ya funciona.» «Completa el recorrido real con un proyecto sintético: lectura, análisis, evidencia, hallazgo, recomendaciones e informe generado por el modelo.»
- S14. «No construyas un broker, runtime ni servidor propio para evitar las restricciones del host.» «No repitas las pruebas anteriores ni modifiques nuevamente el instalador.» «Prepara el resultado funcional y la siguiente entrega para GitHub.»
- S15. «Durante la prueba, adam-hypothesis-handling presentó una denegación de permisos. Revisa esta regresión respecto al catálogo de Core Skills autorizado.»
- S16. «No repetir LAB-01 ni reabrir unidades cerradas.» «Consolida el incremento v0.1.5-preview y prepara su publicación en GitHub.» «Documenta como pendientes la persistencia automática de evidencias, el acceso efectivo a los MCP y el enrutamiento de modelos por fase.»
- S17. «Autorizo expresamente el commit, push a origin/main, tag anotado y publicación de la prerelease en GitHub, siempre que ningún control obligatorio lo impida.» «Documenta la ausencia del recibo RDD y la limitación de go vet. No desactives controles.» «Conserva las versiones anteriores.» «Entrega el commit, la versión publicada y el comando de actualización.»

## Tasks
- T1 · S1–S5,S7,S8,S11,S12 · inline · documented the native adapter limit in `docs/architecture/adam-opencode-capabilities.md` using retained dispatch evidence; no MCP retest, registration or permission change · no commit.
- T2 · S6,S7,S9,S13,S14 · inline · functional execution confirmed by the operator in Kali, including native read, unique marker, E1, H-01, recommendation and limits; closed without replay.
- T3 · S8,S10,S14,S16 · inline · final companion archive, checksum and GitHub release text prepared locally and checked against sources (L13); no commit, tag or publication.
- T4 · S15,S16 · inline · project template corrected; focused RED→GREEN and independent structural verification (L12). No second Kali session. Risk: item 2 (project-only permission exception).
- T5 · S17 · inline · integrate the validated companion on the actual `main` parent and publish only under ordinary repository controls. The annotated tag, release assets and their verification identify delivery; no binary upgrade.

## Log
L1 · Original request:

```text
ADAM-AI — v0.1.5-preview
PRIORIDAD: CAPACIDADES FUNCIONALES DEL AGENTE

La prueba real en Kali confirma que Engram, CodeGraph
y Playwright están conectados, pero Adam-Orchestrator
no tiene acceso a ninguno.

Actualmente solo puede utilizar skills documentales.
Ni siquiera puede consultar su configuración.

No hay un problema de conexión de los MCP.
No necesitamos modificar nuevamente el instalador.

Requisitos:

1. Inspeccionar la definición generada de Adam-Orchestrator
   y los permisos efectivos de OpenCode.

2. Identificar qué capacidades ofrece realmente cada MCP
   al agente y cuáles están restringidas.

3. Implementar el acceso controlado a capacidades útiles:
   - Engram: memoria aislada por proyecto.
   - CodeGraph: consulta de código autorizado.
   - Playwright: comprobaciones en un laboratorio local.
   - Lectura: archivos expresamente autorizados.

4. Utilizar las capacidades y permisos nativos de OpenCode.
   No construir otro runtime, broker o servidor MCP.

5. Mantener la aprobación humana, el aislamiento por
   proyecto y las restricciones sobre acciones externas.

6. Demostrar el recorrido completo con un proyecto
   sintético: lectura autorizada, análisis de código,
   evidencia, hallazgo e informe generado por el agente.

7. Verificar las herramientas realmente disponibles para
   Adam-Orchestrator, no solamente su estado Connected.

8. Conservar la instalación global, las preferencias
   de modelos, las skills y los MCP existentes.

No repetir las validaciones del instalador.
No limitar la entrega a documentación o configuración.
Necesitamos una demostración funcional del agente.

Preparar v0.1.5-preview para distribución por GitHub
una vez verificado el incremento.
```

L2 · The original checkout has pre-existing changes; work only in the separate detached worktree. OpenCode documents native MCP permission resources as `*`; server-side confinement or an equivalent enforceable boundary must be demonstrated, not assumed from a tool name or `ask`. Sources: https://opencode.ai/docs/permissions and the local binaries.

L3 · Confirmed on OpenCode 2.4.3 with the generated global Adam agent, a real Engram process, an offline network namespace, a local scripted provider and no installer run. Baseline: connected, yet provider received only `skill`. Adding an exact project `ask` made the `adam_user_engram_mem_search` schema visible; the actual attempt was rejected by the existing global `tool.use` policy. Exact native `read` on a synthetic `audit_event.py` withheld its random contents on test-client `reject` and returned them on `once`. No production approval, real model reasoning or finding is claimed. Reproduction: `TestNativeOrchestratorSurface`, with `ADAM_TEST_OPENCODE_ELF` and `ADAM_TEST_ENGRAM_ELF` set to local binaries.

L4 · The stock project launch limits Engram to `mem_save`, `mem_search`, `mem_get_observation` and a separate database; CodeGraph serves a workspace index; Playwright runs without the host network/profile (`cmd/adam-ai/mcp_linux.go:39–59`). A separate upstream inventory observed `projectPath` on CodeGraph, navigation/evaluation/upload and optional snapshot filenames on Playwright, and project selection on Engram. Do not grant a whole namespace or infer an argument boundary from `ask`. The generated global namespace hard deny is in `cmd/adam-ai/user_mcp_settings_linux.go` and is independent of agent permissions. No alternate server name, global exception, alias, test credential reuse or release operation was introduced. Release preparation is blocked on the functional proof, not on installer checks.

L5 · 2026-12-22 · Operator clarification:

```text
Los tres identificadores exactos son:

adam_user_engram
adam_user_codegraph
adam_user_playwright

Los tres aparecen Connected en OpenCode.
Corresponden a la instalación global de usuario.

Continúa con v0.1.5-preview utilizando estos
identificadores, manteniendo el aislamiento por
proyecto y los permisos específicos de cada capacidad.

No modificar nuevamente el instalador.
No ampliar permisos de otros agentes.
```

L6 · Native regression: all three real local servers reported `connected`; the stock global Adam definition offered only `skill`. An exact project rule for each of `adam_user_engram_mem_search`, `adam_user_codegraph_codegraph_explore` and `adam_user_playwright_browser_snapshot` exposed its schema. Both `adam-orchestrator` and the unmodified `build` agent then received `Blocked by configuration policy` for all three. The first CodeGraph probe omitted required `projectPath`; that input-validation error was not counted. The passing probe included `/workspace` and checked the specific policy error. `read` produced no bytes on simulated `reject`, and returned the random fixture on `once`. No real operator approval, positive MCP action, model-generated finding, or release is claimed.

L7 · Reproduction: run `go -C cmd/adam-ai test -mod=readonly -count=1 ./intake -run '^TestNativeOrchestratorSurface$' -v` with local `ADAM_TEST_OPENCODE_ELF`, `ADAM_TEST_ENGRAM_ELF`, `ADAM_TEST_CODEGRAPH_BUNDLE` (contains `bin/codegraph` and `node`) and `ADAM_TEST_PLAYWRIGHT_MODULES` (contains `@playwright/mcp/cli.js`). The sandbox receives only test resources, starts a private host and does not run an installer or use a real model. Without both optional bundle directories only Engram is exercised. The declarative policy boundary was separately checked against https://opencode.ai/docs/policies and https://opencode.ai/docs/permissions. No global permission or existing registration was changed. Resume positive verification only with an enforceable agent-and-project-bound authorization at the policy layer.

L8 · 2026-12-22 · Owner's revised delivery scope:

```text
ADAM-AI — CONTINUACIÓN DE v0.1.5-preview

No autorizo eliminar el veto global indiscriminadamente
ni ampliar los permisos de otros agentes.

1. Comprueba si OpenCode dispone de un mecanismo nativo
   soportado para aplicar permisos por agente, proyecto
   y capacidad.

2. Si existe, utiliza ese mecanismo manteniendo las
   restricciones globales y el aislamiento requerido.

3. Si no existe, documenta la limitación del Host Adapter
   y conserva los MCP afectados como conectados,
   pero no disponibles para Adam-Orchestrator.

4. Continúa inmediatamente con la capacidad de lectura
   autorizada que ya funciona.

5. Completa el recorrido real con un proyecto sintético:
   lectura, análisis, evidencia, hallazgo, recomendaciones
   e informe generado por el modelo.

6. No construyas un broker, runtime ni servidor propio
   para evitar las restricciones del host.

7. No repitas las pruebas anteriores ni modifiques
   nuevamente el instalador.

Necesitamos entregar funcionalidades incrementales,
sin bloquear todo el desarrollo por una limitación
específica de OpenCode.

Prepara el resultado funcional y la siguiente entrega
para GitHub.
```

L9 · Implemented `labs/defensive-review/prepare.sh`: a fresh private case, original permission template and unique, nonsecret source marker; no OpenCode execution or profile writes. New test only: `python3 -IB scripts/test-adam-read-case.py` failed before the preparer existed and passed afterward. Shell syntax and the new guide's local links passed. No installer or previous host test was repeated.

L10 · The development-session model read one prepared file and wrote the independent analysis in `docs/evidence/v0.1.5-preview-lectura-de-contraste.md`; lines 4–7 trace `private_note` to the returned `detail`. No log, transmission or native Adam inference was observed. No tool-capable local inference runtime/weights were identified in the checked locations; no real provider profile, credentials or signed-in session was accessed. GitHub candidate assets: `dist/v0.1.5-preview-read-lab/{adam-ai-v0.1.5-preview-read-lab.tar.gz,SHA256SUMS}`; SHA-256 `970a29245d1c26c531b5d98462e8d813ebe258017bcfb555d421921297bb50c5`. The four archive files were extracted and verified byte-for-byte; the report and answer are not in the case. Risk: none (new synthetic preparer only; no change to the enforced policy or delivery machinery).

L11 · 2026-12-22 · Operator's validation and disposition (report recorded separately in `docs/evidence/v0.1.5-preview-validacion-kali.md`):

```text
LAB-01 ejecutado personalmente en Kali con Adam-Orchestrator
y GPT-6.3 Astra.

El agente identificó correctamente el flujo de datos,
citó las líneas, presentó la evidencia E1, sustentó
el hallazgo y elaboró recomendaciones verificables.

La lectura nativa y la marca única fueron confirmadas.

Durante la prueba, adam-hypothesis-handling presentó
una denegación de permisos. Revisa esta regresión
respecto al catálogo de Core Skills autorizado.

No repetir LAB-01 ni reabrir unidades cerradas.

Consolida el incremento v0.1.5-preview y prepara
su publicación en GitHub.

Documenta como pendientes la persistencia automática
de evidencias, el acceso efectivo a los MCP y el
enrutamiento de modelos por fase.
```

L12 · The original template failed `TestReadLabPolicyMatchesBaseSkillCatalog` because `adam-hypothesis-handling` was absent. The corrected template passed. Independent comparison with `a6d4d29` and a parent spot check found exactly one additional `skill` grant for Adam; the default deny and single-file `read`/`ask` were unchanged. The regression check also requires the hypothesis skill and rejects empty or wildcard skill IDs. Formatting and the final focused Go test passed. The verifier could not run its separate scratch Go invocation or `go vet`; its independent evidence is the JSON/baseline comparison, not a new agent session. No repeat of closed suites, installer validation or LAB-01.

L13 · Final release preparation: **use `dist/v0.1.5-preview/`, not the earlier L10 directory**. `adam-ai-v0.1.5-preview-read-lab.tar.gz` has SHA-256 `639d4b37a729073c125663392c4fc67599365f74b76cbd62caec9253ce77568f`. Its four regular files matched the final lab sources byte for byte. `SHA256SUMS` was checked; `GITHUB-RELEASE.md` is the prepared release body, not an asset to install. Its source links refer to the future tag. Pending product capabilities are recorded in the release notes. No release exists as a result of this preparation; Git and publication operations remain separate owner decisions.

L14 · Owner's acceptance and publication request:

```text
Acepto técnicamente v0.1.5-preview dentro del alcance
funcional demostrado en LAB-01.

Autorizo expresamente el commit, push a origin/main,
tag anotado y publicación de la prerelease en GitHub,
siempre que ningún control obligatorio lo impida.

Publica el paquete Linux amd64 y SHA256SUMS.
Documenta la ausencia del recibo RDD y la limitación
de go vet. No desactives controles.

No repitas LAB-01 ni las pruebas ya acreditadas.
Conserva las versiones anteriores.

Entrega el commit, la versión publicada y el comando
de actualización.
```

L15 · Owner selected «Publicar complemento con gh» and «Mantener el push directo». Preserve `v0.1.4-preview.1` as the release parent rather than replacing its installer or workspace changes with the older laboratory baseline. All four packaged files are unchanged; only the release notes, task history and integration of the README text need to account for the newer base. No repeated lab run, forced ref update, check bypass, or claim of an RDD receipt.
