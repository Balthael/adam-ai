# Adam-AI — instrucciones del repositorio

`adam-ai.md` es la fuente de verdad del producto. Los ADR aceptados en
`docs/decisions/` registran sus decisiones arquitectónicas. Gentle AI™ es la
base histórica del configurador, no un remoto ni la definición de Adam-AI.
Si las fuentes discrepan, señala la contradicción antes de cambiar el producto.

Comunícate exclusivamente en español. Conserva los identificadores técnicos y
explica qué problema resuelve cada decisión y qué alternativa se descarta.
Implementar localmente no autoriza crear ramas, commits, push, pull requests,
merges, releases ni publicaciones. Cada operación requiere autorización
explícita e independiente del propietario. Las skills no otorgan esa autorización.

## Adam-Orchestrator en un proyecto instalado

Este archivo orienta a quien mantiene el configurador. Para cambiar lo que
recibe **Adam-Orchestrator** en un proyecto normal, consulta el
[contrato del agente](cmd/adam-ai/intake/project_core/AGENTS.md). El plan de
Core lo incorpora a `.opencode/agents/adam-orchestrator.md`; no copia estas
instrucciones sobre el `AGENTS.md` del operador ni cambia `default_agent`.

Las [cinco Core Skills](cmd/adam-ai/intake/skills/) describen cómo redactar un
engagement, interpretar su alcance, citar evidencia, distinguir hipótesis y
revisar un posible hallazgo. Son procedimientos documentales, no agentes ni
permisos. Para evaluar una respuesta, usa los
[casos sintéticos y sus criterios](cmd/adam-ai/README.md#check-the-operators-answer).
No confundas la entrega del contrato al modelo con la calidad de su respuesta.
El laboratorio de U7 conserva su conjunto histórico de cuatro skills.

En el Core de proyecto, el [workflow HTTP](cmd/adam-ai/intake/project_core/http-evidence.md)
añade dos procedimientos documentales: [política de transporte](cmd/adam-ai/intake/skills/adam-http-transport-review/SKILL.md)
y [atributos de cookies](cmd/adam-ai/intake/skills/adam-cookie-attribute-review/SKILL.md).
El [retest documental](cmd/adam-ai/intake/project_core/http-retest.md) distingue el resultado de las capturas del cierre del hallazgo. El plan instala también el atajo. No hay escáner, permisos de red ni copia manual.

## Gentle AI™ — Agent Skills Index (referencia upstream)

When working on this project, load the relevant skill(s) BEFORE writing any code.

Naming convention: `gentle-ai-*` skills are repo-specific workflow skills. Unprefixed skills are portable writing or work-unit skills and intentionally keep their canonical names.

## How to Use

1. Check the trigger column to find skills that match your current task
2. Load the skill by reading the SKILL.md file at the listed path
3. Follow ALL patterns and rules from the loaded skill
4. Multiple skills can apply simultaneously

## Skills

| Skill | Trigger | Path |
|-------|---------|------|
| `issue-creation` | When creating a GitHub issue, reporting a bug, or requesting a feature. | [`internal/assets/skills/issue-creation/SKILL.md`](internal/assets/skills/issue-creation/SKILL.md) |
| `gentle-ai-branch-pr` | When creating a pull request, opening a PR, or preparing changes for review. | [`skills/branch-pr/SKILL.md`](skills/branch-pr/SKILL.md) |
| `gentle-ai-chained-pr` | When a change is too large for one review, or when creating chained/stacked pull requests. | [`skills/chained-pr/SKILL.md`](skills/chained-pr/SKILL.md) |
| `cognitive-doc-design` | When writing docs that must reduce cognitive load for readers or reviewers. | [`skills/cognitive-doc-design/SKILL.md`](skills/cognitive-doc-design/SKILL.md) |
| `comment-writer` | When drafting human comments, PR feedback, issue replies, or async updates. | [`skills/comment-writer/SKILL.md`](skills/comment-writer/SKILL.md) |
| `work-unit-commits` | When splitting implementation work into deliverable commits or chained PRs. | [`skills/work-unit-commits/SKILL.md`](skills/work-unit-commits/SKILL.md) |
| `rdd-defect-workflow` | When RDD defects involve receipts, authority, recovery, delivery gates, or kill switches. | [`skills/rdd-defect-workflow/SKILL.md`](skills/rdd-defect-workflow/SKILL.md) |
| `rdd-advisory-transport` | When changing reviewer transport, adapters, lens prompts/schemas, or transport capability policy. | [`skills/rdd-advisory-transport/SKILL.md`](skills/rdd-advisory-transport/SKILL.md) |
| `issue-root-resolution` | When auditing backlog roots, proposing cluster fixes, or closing resolved/outdated issues. | [`skills/issue-root-resolution/SKILL.md`](skills/issue-root-resolution/SKILL.md) |
| `systemic-issue-triage` | When triaging issues, bugs, backlogs, root causes, dead ends, or blocked users. | [`skills/systemic-issue-triage/SKILL.md`](skills/systemic-issue-triage/SKILL.md) |
| `gentle-ai-bench` | When touching `bench/`, journeys, driven mode, the journey corpus, or bench axes. | [`skills/gentle-ai-bench/SKILL.md`](skills/gentle-ai-bench/SKILL.md) |
