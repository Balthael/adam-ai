# Adam-AI v0.1.6-preview · CI repair and persistent engagement work
Base: `v0.1.5-preview` (`ea0f8a082`), detached worktree `adam-ai-worktrees/v016-evidence`. Delivery: ask-on-risk; forecast ~1500 authored lines. Repository rule: no branch, commit, push, tag or release without separate owner authorization.
Runner: `GOTOOLCHAIN=local GOWORK=off GOPROXY=off go -C cmd/adam-ai test -mod=readonly -count=1 ./...` (focused `-run` first); `go -C cmd/adam-ai vet ./...`.

## Specs
- S1. «Identificar la causa de los tres fallos MCP.» «Preparar las dependencias necesarias del runner, incluido bubblewrap cuando corresponda.»
- S2. «Resolver la dependencia inesperada internal/versions detectada por TestPassiveExecutable.» Owner choice: «Registrar ambas dependencias (Recomendado)».
- S3. «No eliminar pruebas ni relajar sus condiciones.» «No repetir LAB-01 ni las validaciones funcionales ya aceptadas.» «Conserva v0.1.5-preview publicada e intacta.»
- S4. «Persistencia de evidencias por engagement.»
- S5. «Persistencia de hallazgos e informes.» «Utilizar Markdown para los informes técnicos.»
- S6. «Recuperación del trabajo desde una nueva sesión.»
- S7. «Reutilizar los almacenes de U4 y U6.» «No crear otra interfaz ni otro motor de almacenamiento.» «OpenCode debe seguir siendo el entorno de trabajo.»
- S8. «Mantener la aprobación humana y el aislamiento.» Owner choices: «Borradores en adam-work/ (Recomendado)» — the agent writes only inside `adam-work/` with native `edit`/`read` set to `ask`; the operator archives from the palette after reviewing size, SHA-256 and destination. «Solo aprobados (Recomendado)» — the agent drafts `adam-work/engagement.json`; the operator registers it in U4; only an `approved` engagement with declared authorization accepts archived work.
- S9. «Entregar funcionalidades nuevas, no otro laboratorio equivalente al anterior.»

Assumptions (not owner requirements): findings are stored as candidates and never promoted automatically (adam-ai.md §29); validation stays a later human decision. Recovery copies only Markdown findings/reports back to `adam-work/resume/` for the agent; evidence bytes stay in the managed store and are listed by metadata. Engram remains optional; recovery uses the local store.

### Design contract (shared by T2–T6)
- Draft engagement `adam-work/engagement.json`: strict JSON, ≤64 KiB, unknown keys rejected: `ID, Name, Client, Objectives, Reference?, Window{Start,End}, Scope{Include[],Exclude[]}, Rules{Allowed[],Prohibited[],Restrictions[],Limits[],Approvals[],Work{Start,End}}`. Registration sets `Created/Updated`; the operator chooses draft or approved (approved requires `Reference`, sets `Authorization: declared`). U4 `Create` stays immutable.
- Archivable sources: canonical workspace-relative regular files under `adam-work/` (not `adam-work/resume/`), ≤4 MiB. Kinds `evidence` (any file), `finding` and `report` (`.md`, valid UTF-8). Stored as U6 records under the selected engagement.
- Helper protocol (one line per request, ≤512 B): `engagements`, `candidates`, `register <path>` → review → `confirm|cancel`, `archive <engagement> <kind> <path>` → review → `confirm|cancel`, `records <engagement>`, `resume <engagement>` → review → `confirm|cancel`. Existing demo verbs unchanged.
- Resume writes a new `adam-work/resume/<engagement>-<UTC>/` with `index.md` and copies of verified finding/report Markdown; never overwrites.

## Tasks
- T1 · S1–S3 · inline · done locally: workflow installs strace+bubblewrap and grants userns only to `/usr/bin/bwrap` (official Ubuntu profile preferred); filemerge/versions registered; e2e version derived from `install.sh`. Independent verifier: no blockers (L3). Runner proof needs a push (not authorized). Risk: item 5.
- T2 · S4,S7,S8 · inline · done: U4 project `List`; `SelectRegistration/ConfirmRegistration` from `adam-work/engagement.json` (L5).
- T3 · S4,S5,S7,S8 · inline · done: `NewProjectWork`, `WorkSource`, `SelectArchive/ConfirmArchive` (approved only), kinds evidence/finding/report (L5).
- T4 · S6 · inline · done: `Records` (re-verified, no Engram) and `SelectResume/ConfirmResume` exporting `adam-work/resume/<id>-<UTC>/` (L5).
- T5 · S4–S8 · inline · done: helper verbs (L6) and palette commands Register/Archive/Resume in `tui.ts`; helper reply cap 8 KiB→256 KiB in `operator.ts`. TS checked with `node --experimental-strip-types --check` only; no OpenCode run (L7).
- T6 · S8 · inline · done: project definition adds `read`/`edit` ask on `adam-work/*` and `edit` deny on `adam-work/resume/*` behind `workDrafts`; v0.1.4/v0.1.5 generation recognized for upgrade (L7). Risk: item 2.
- T8 · L10,L17 · inline · published (L18). Was: release candidate prepared, not committed (install.sh on main stays on v0.1.4-preview.1 until publication): version v0.1.6-preview in main.go/main_test.go/install-test scripts, install.sh hashes, package and SHA256SUMS in dist/, Kali kit (L15).
- T7 · S9 · inline · done: ADR 0009, configurator README, `docs/releases/v0.1.6-preview.md` draft; independent verification without blockers (L8); warnings addressed (L9). Risk: items 1–2. No commit: not authorized.

## Log
L1 · 2026-12-22 · Original request:

```text
Conserva v0.1.5-preview publicada e intacta.

Realiza una corrección focalizada de CI:

- Identificar la causa de los tres fallos MCP.
- Preparar las dependencias necesarias del runner,
  incluido bubblewrap cuando corresponda.
- Resolver la dependencia inesperada internal/versions
  detectada por TestPassiveExecutable.
- No eliminar pruebas ni relajar sus condiciones.
- No repetir LAB-01 ni las validaciones funcionales
  ya aceptadas.

Después, continúa con v0.1.6-preview:

- Persistencia de evidencias por engagement.
- Persistencia de hallazgos e informes.
- Recuperación del trabajo desde una nueva sesión.
- Reutilizar los almacenes de U4 y U6.
- Utilizar Markdown para los informes técnicos.
- Mantener la aprobación humana y el aislamiento.

No crear otra interfaz ni otro motor de almacenamiento.
OpenCode debe seguir siendo el entorno de trabajo.

Entregar funcionalidades nuevas, no otro laboratorio
equivalente al anterior.
```

L2 · CI root causes: runner `ubuntu-24.04` lacks `/usr/bin/bwrap`; Adam's MCP launchers fail closed. `filemerge` (linked since v0.1.1 for user MCP JSONC) imports constant-only `internal/versions`. Hidden failure: e2e expected `Adam-AI dev`; binary reports the release pinned in `install.sh`/`main_test.go`. Local: `go -C cmd/adam-ai vet ./...` exit 0; full `cmd/adam-ai` suite exit 0.

L3 · Independent verifier: all S1–S3 met; baseline copy fails with `internal/versions`, change passes. Warning about `flags=(unconfined)` addressed by preferring Ubuntu's `bwrap-userns-restrict` profile. bubblewrap ≥0.8 on noble not confirmed without the runner.

L4 · Map (Engram #6277): project mode only knows engagement `demo`; U4 form is lab-only; agent tool takes no arguments; no Finding/Report type. Owner selected adam-work drafts and approved-only engagements.

L5 · T2–T4 implemented in `evidencestore/work_linux.go`, `projectdocs/work_linux.go`, small edits to `evidencestore/{project,store}_linux.go`, `engagementstore/{store,project}_linux.go`, `projectdocs/document_linux.go`. Tests `projectdocs/work_linux_test.go` written after code; mutation checks: removing the approved check fails `TestArchiveRequiresApprovedEngagement`; accepting `adam-work/resume/` fails two tests. Existing `evidencestore`, `engagementstore`, `projectdocs` suites pass.

L6 · Helper verbs in `work_helper_linux.go`; `maxDocumentRequest` 128→512. `work_helper_linux_test.go` plus existing `TestDocumentHelperOperatorProtocol` pass under `umask 0022` (under the default `0002` the product refuses group-writable test directories, as designed).

L7 · Permission tests that pinned the exact production header were updated to require the new exact rules (project: one `read`, two `edit`; user: none). Upgrade regression found and fixed: the reconstruction loop did not apply the review description/objective of the v0.1.4/v0.1.5 generation; `TestReleasedProjectDefinitionUpgradesToWorkDrafts` (digests f6515b93…/9ebd2d76… measured from the `ea0f8a08` code in scratch) failed with «unrecognized ownership record» before the fix and passes after. Full `cmd/adam-ai` suite and `go vet ./...` pass under `umask 0022`. Binary version and `install.sh` unchanged (release step not authorized).

L8 · Independent verifier: all S1–S9 met, no blockers. Probes (unsafe sources incl. symlink/hardlink/linked parents/modes/depth/size, approval binding, plan exclusion, engagement record replaced, resume integrity/no-overwrite/limits/0700 parents, strict draft JSON, helper edges) pass. User definition byte-identical to baseline; project diff additive. Unverified: OpenCode runtime matching of `adam-work/*` and the live TUI (needs a real OpenCode session).

L9 · Addressed warnings: (1) the adam-work paragraph now states it is the only exception to later "do not read files / record a finding" text, which stays in force outside adam-work/ (embedded texts unchanged so prior generations stay recognizable); (2) removed the dead `workDrafts` limit variant; (3) registration dialog shows window, scope include/exclude and allowed/prohibited methods; (5) UTF-8 validation now reads after Preview and requires the preview hash; (6) TUI checks registration ID, resume engagement and directory prefix. Not changed: (4) `verify` with a 130–512 byte ID answers `unverified` instead of `invalid-request` (exit 1 both; unreachable from the TUI). Verifier probes added as `projectdocs/work_probe_linux_test.go` and `work_helper_probe_linux_test.go` plus `TestWorkProbeFindingRejectsNonUTF8`. Final: `go -C cmd/adam-ai vet ./...` exit 0; full suite exit 0 (`umask 0022`). Scratch removed.

L10 · 2026-12-22 · Owner authorization:

```text
Autorizo expresamente el commit de v0.1.6-preview
y el push a origin/main para ejecutar GitHub Actions,
siempre que se cumplan los controles obligatorios.

Mantén intactas las versiones anteriores.
No utilices force push ni desactives controles.
No repitas LAB-01 ni las pruebas locales acreditadas.

Comprueba los resultados de la CI real y corrige
únicamente los fallos atribuibles a este incremento.

Mantén install.sh apuntando a un paquete disponible
hasta que publiquemos la nueva versión, para no romper
las instalaciones desde main.

Una vez superada la CI:

- Prepara el binario Linux amd64 de v0.1.6-preview.
- Actualiza la versión y las huellas de distribución.
- Prepara el paquete y SHA256SUMS.
- Entrégame una prueba funcional breve para Kali.

No crear todavía el tag ni publicar la release.
Solicita esa autorización cuando esté preparada.
```

L11 · Commits `dae2909ae` (CI) and `6c5e7596a` (feature) pushed normally to main (ea0f8a082..6c5e7596a); v0.1.5-preview tag unchanged. RDD review-84135dbd21bbe520 (owner chose «Revisar este cambio»): risk, resilience and reliability admitted with warnings only (no blocker); readability refused by the host transport (output not admissible, then lens_already_in_progress); no receipt. Base CI/Windows Full Suite already fail on every main commit since v0.1.2 (internal/update SignPath tests, internal/catalog README badge).

L12 · Follow-up for reviewer warnings: archiving is refused at 256 records (`ErrRecordLimit`, helper `record-limit`) so Records/Resume never brick; candidate listing truncates at 64 with a flag instead of failing; TUI reports whether an uncertain archive is present in Records; registry-tamper probe is now mandatory; helper recheck between review and confirmation is actually tested. Not addressed: no automated TUI test (requires OpenCode), runtime glob semantics unverified.

L13 · CI run 51239981838 (6c5e7596a): bubblewrap provisioning and both global MCP settings tests now pass; `TestUserMCPBindsActiveProject` failed with «private CodeGraph indexing: exit status 1». Root cause: noble ships bubblewrap 0.9.0, while `--overlay-src`/`--tmp-overlay` (CodeGraph sandbox, `cmd/adam-ai/mcp_linux.go`) need ≥0.11.0 (upstream NEWS.md). Local host has 0.11.1. Fix: build pinned upstream 0.13.1 (SHA-256 0e85c870…7c4d, equal to GitHub's asset digest) when `/usr/bin/bwrap` lacks overlay support; the probe now exercises an overlay mount. Product-level note (pre-existing since v0.1.3, not changed here): Ubuntu 24.04 users with the stock 0.9.0 package cannot run the CodeGraph MCP.

L14 · CI run 51240630071 (ad91d61fe): bubblewrap 0.13.1 built and verified, overlay probe passes, the whole `cmd/adam-ai` suite passes on the real runner. The job still fails in «Test shared packages» on `TestReadmeAgentsBadgeMatchesCatalog` (internal/catalog), which also fails in the base v0.1.5-preview upstream CI and was previously masked by the earlier step; not attributable to this increment and left untouched per L10.

L15 · Release candidate: `go build -trimpath -buildvcs=false -ldflags='-s -w'` with Go 1.26.8 reproduces the published v0.1.4-preview.1 binary byte for byte (b79b4dcc…), so the same procedure was used. v0.1.6 binary 536d6538…; reproducible across two builds; dependency set identical to v0.1.4-preview.1, so licenses are reused and each was compared with its module-cache, third_party or Debian Go source. Package 7ba0e3b9… with identical paths, modes and owners; only the executable digest changes in the inner SHA256SUMS. install.sh: version v0.1.6-preview, new hashes, v0.1.4-preview.1 recognized as previous. `scripts/test-adam-release-install.sh` (offline install/update/tamper) and `scripts/test-adam-workspace-install.sh` pass; version tests pass. Kali kit: `dist/v0.1.6-preview/{LEEME-KALI.md,install-candidate.sh}`; release body `GITHUB-RELEASE.md`. No tag, no release.

L16 · Upstream workflows on ad91d61fe: `CI` (Unit Tests) and `Windows Full Suite (rest)` fail on exactly the same set as base ea0f8a082 — `TestSignPathPremergeFixturesAreSecretFree`, `TestSignPathWorkflowProvenanceAndGates` (internal/update) and `TestReadmeAgentsBadgeMatchesCatalog` (internal/catalog). No new failure; none attributable to this increment. Next: owner authorization for tag + release (commit the version bump with it).

L17 · 2026-12-23 · Owner publication authorization:

```text
Autorizo la publicación de v0.1.6-preview,
siempre que se cumplan los controles obligatorios.

Realiza la publicación en este orden:

1. Crear el commit local definitivo de distribución.
2. Crear el tag anotado v0.1.6-preview sobre ese commit.
3. Enviar el tag a GitHub sin actualizar main todavía.
4. Publicar la prerelease con el paquete Linux amd64
   y SHA256SUMS, verificando el tag existente.
5. Comprobar la descarga pública y sus huellas.
6. Actualizar origin/main mediante push normal.

Así evitamos que install.sh de main apunte a un
paquete inexistente.

Documenta los fallos heredados de CI, la ausencia
del recibo RDD y la limitación de bubblewrap 0.9.0.
No desactives controles ni modifiques tags anteriores.

No repitas LAB-01 ni las pruebas acreditadas.

Entrégame el comando de instalación limpia y una
prueba funcional breve para Kali.

Después de mi validación, avanzaremos con
v0.1.7-preview: enrutamiento efectivo de modelos.
```

L18 · Published in the authorized order: commit f1309f9c8 (reproduces executable 536d6538…); RDD review-b3b2ae87bb44fad2 (risk, reliability) approved with two advisory findings and acknowledged (receipt for the distribution commit only; the feature range review-84135dbd21bbe520 has none); annotated tag v0.1.6-preview (object 9108c55ee) pushed alone while main stayed at ad91d61fe; prerelease 494720917 (not Latest) with the package (digest 7ba0e3b9…) and SHA256SUMS; anonymous public download, inner SHA256SUMS and executable verified; then main ad91d61fe..f1309f9c8 by normal push. Previous tags and releases unchanged. Clean install from a fresh public clone installs Adam-AI v0.1.6-preview (536d6538…). Kali functional validation pending (owner).

L19 · 2026-12-23 · Owner's Kali report (step 2): Adam wrote the four drafts in the conversation and said «las herramientas autorizadas de escritura (write y edit) no están disponibles en esta sesión»; nothing was saved. The engagement draft used `"Objectives": ["Sin confirmar"]`.

L20 · Root cause reproduced on the real OpenCode 2.4.3 host (isolated bwrap, loopback provider, v0.1.6 project definition rendered from the tag): a generic model ID receives `read`, `write`, `edit`; a GPT model ID (`gpt-6.3-astra`) receives `read` and `patch` only. The v0.1.6 contract told the agent to use `read`, `write` or `edit`, so a GPT model concluded it could not write. The permission rules themselves work for both families: `write`/`patch` under `adam-work/` ask (`edit` resource) and write after approval; outside `adam-work/` and under `adam-work/resume/` they are denied without a prompt; `read` asks; a rejected write leaves no file. `opencode_worktree_remove` is listed (its action is `edit`) but its dispatch is denied. Second defect: the contract did not state field types; the published parser refuses `Objectives` as an array and accepts the same draft with a string (checked on the tag code).
Fix (local, uncommitted): the adam-work paragraph names `read` and `write`/`edit`/`patch`, tells the agent to show drafts in chat if no file tool is offered, and states the exact keys and types of the engagement draft; the v0.1.6 wording is kept as a recognized generation for upgrade (digests bf580f30…/937bf4af… measured on the tag). New tests: `TestV016DefinitionUpgradesToFileToolWording` (fails with «unrecognized ownership record» when the v0.1.6 generation is removed) and the native host test `TestNativeWorkDraftSurface` + `scripts/adam-work-surface.py` (skipped without `ADAM_TEST_OPENCODE_ELF`; passes with the local 2.4.3 binary). Parser unchanged (still strict).

L21 · 2026-12-23 · Owner authorization for v0.1.6-preview.1:

```text
Acepto la corrección y autorizo expresamente la
publicación de v0.1.6-preview.1, siempre que se
cumplan los controles obligatorios.

Utiliza el mismo procedimiento de distribución:

1. Commit definitivo.
2. Tag anotado y push del tag.
3. Prerelease con el binario Linux amd64 y SHA256SUMS.
4. Verificación de la descarga pública.
5. Push normal a origin/main.

Conserva los permisos específicos de adam-work/,
la protección de resume/ y el aislamiento por proyecto.

El contrato debe reconocer las herramientas de archivo
realmente disponibles según el modelo seleccionado.

No realizaré la escritura manual de los borradores:
quiero comprobar que Adam-Orchestrator los genera
y guarda utilizando sus capacidades nativas.

No repitas las pruebas acreditadas ni modifiques
las versiones anteriores.

Entrégame el comando de actualización desde v0.1.6.
```

L22 · Fix commit 86966858b. Distribution: binary 5837f748…, reproducible, identical dependency set; package 8dd2ae0f… with the v0.1.6 structure and licenses; install.sh recognizes v0.1.6-preview (536d6538…) as previous. Offline release-install test with the published v0.1.6 binary as previous, and the umask-0002 workspace install test, pass; version tests pass.
