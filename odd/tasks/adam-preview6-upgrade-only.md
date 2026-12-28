# Isolate preview.5 upgrade compatibility for Kali
Base: `v0.1.6-preview.5` (`c664de6a1`), isolated detached worktree. Local candidate only; no release or change to `main` before operator validation.
Delivery: one maintenance patch, checksum and Kali handoff. Go tests belong to the operator in Kali.

## Specs
- S1 · «continua», accepting «separar la corrección de actualización en una candidata que puedas instalar en Kali sin cambiar los permisos de la `.5`». Recognize the installed user and project variants of released static resources without bypassing the ownership receipt. No changes to the agent, its skills or its permissions.
- S2 · «todas las pruebas que vayamos hacer del agente las hare en kali». Deliver the regression and instructions without executing it or using a model account.

## Tasks
- T1 · S1 · inline, implemented; tests pending in Kali or CI · isolate mode-specific recognition; keep verification of the existing receipt and file intact. Risk: item 2 (ownership boundary). No implementation delegate: one coupled change.
- T2 · S1/S2 · inline, packaged; validation in Kali pending · prepare a local source candidate with checksum, exact Kali checks and limitations. Release remains pending. Functional proof belongs to the operator.

## Log
L1 · 2026-12-28 · «continua»
L2 · The checkout is clean at the .5 tag. Without changing the shipped skills there is no need to rewrite them on an ordinary update. The regression must exercise a change of static text, not mistake an already-current installation for a successful migration. Do not package the unrelated `web-skills` worktree or label an untested build as released.
L3 · 2026-12-28 · «haz el commit, y el push con lo nuevo para hacer la prueba desde cero»
L4 · Independent verification found a live gap that the first check here had missed: project installations from v0.1.0-preview to v0.1.4-preview.1 ship a `tui.ts` (797fe09c…) and an `operator.ts` (b88af730…) that every v0.1.6 preview refuses to update or withdraw. Confirmed in the published executables. User installations are not affected. For the web skills the defect was latent: it would appear in the first release that edits one.
L5 · Root fix: `releasedTexts` replaces the partial lists and covers all 22 static resources, computed from every Adam tag; the hashes accepted before stay. `userEdit` is the single definition of what a user installation changes and `releasedText` undoes it, so one hash recognizes both modes. A text the current mode would not write is refused, and the ownership receipt must still match.
L6 · Tests written, not run here by operator decision: every current text and the two missing ones are listed; all static resources upgrade and withdraw in both modes; edited or other-mode files are preserved. `gofmt`, `go vet` and the build pass. No RED was observed.
L7 · Building the .5 tag reproduces its published executable (9f1be506…). The .6 executable is 18fb22ee… in two builds; package 677ab4dd…, same structure, modes and dates as .5.
