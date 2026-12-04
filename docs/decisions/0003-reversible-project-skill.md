# ADR 0003 — Una skill reversible en un proyecto de prueba

**Decisión implementada en U3.** Solo el laboratorio Linux permite instalar
`Engagement Intake`. Es un documento Markdown, no un agente, un permiso ni un
control de Scope. Fuera del laboratorio se conserva la vista previa de U2.
No se configura el cliente, no se ejecuta OpenCode y no se instala el resto de Core.

## Probarlo

Desde la raíz, en un terminal: `sh scripts/adam-u3-lab.sh`. Se necesitan
`bwrap`, Go 1.26 y los módulos ya disponibles en la caché local. Si la caché
está en otra ubicación, `ADAM_AI_MODULE_CACHE` selecciona la raíz de módulos;
también se admite `sh scripts/adam-u3-lab.sh /ruta/al/binario`. No hay descarga
de herramientas ni de módulos por red. El lanzador imprime dónde conserva los
dos directorios de prueba en disco. Dentro del aislamiento estos se ven como
`/tmp/adam-u3/home` y `/tmp/adam-u3/workspace`.

1. **Start setup → Engagement Intake → Installation Plan.** El resumen muestra
   qué se instalará, dónde, qué se conservará y si hay conflictos. **View details**
   (`d`) muestra rutas, hash, permisos, operaciones y recuperación del mismo plan.
   Consultarlo y volver con `Esc` no escribe ni renueva la aprobación.
2. **Install** (`Enter`) abre la confirmación. Solo `y` aplica ese plan; `n`
   cancela. Si el destino ha cambiado, se requiere un plan nuevo.
   Si el resumen completo no cabe, la pantalla pide ampliar el terminal y `y`
   no hace nada. Ampliarlo permite volver a revisar y confirmar el mismo plan.
3. **Installation complete** distingue la verificación del archivo de la carga
   en OpenCode, no comprobada. **Finish** vuelve al menú. **Manage installation**
   permite verificar de nuevo o revisar la retirada. Al solicitarla, Adam genera
   un plan nuevo para mostrar cualquier edición posterior a la consulta. La
   retirada requiere su propia confirmación y una última comprobación de vigencia.

Capturas del binario en una sesión de terminal VTE aislada:
[plan](../evidence/u3/ux/01-installation-plan.png) ·
[detalles](../evidence/u3/ux/02-advanced-details.png) ·
[instalación](../evidence/u3/ux/03-installation-complete.png) ·
[gestión](../evidence/u3/ux/04-manage-installation.png) ·
[confirmación de retirada](../evidence/u3/ux/05-removal-confirmation.png) ·
[retirada](../evidence/u3/ux/06-removal-complete.png).

## Qué se reutiliza

| Infraestructura | Uso y alternativa descartada |
|---|---|
| `internal/catalog`, `internal/model`, `internal/tui/layout` | Se conservan el catálogo informativo, los tipos y la presentación compartida. La skill es un único recurso fijo, no una nueva selección de componentes del instalador clásico. |
| `internal/pipeline` | Se usa `NewOrchestrator`, `StagePlan` y su rollback inverso. Solo recibe pasos de Adam: crear recursos, verificar contenido y registrar propiedad. No se construye el plan global ni se habilitan callbacks heredados. |
| `internal/managedownership` | Se reutiliza `Hash` para SHA-256. Un hash idéntico por sí solo no acredita propiedad: se exige además el registro privado y la identidad del archivo. |
| `internal/agents`, `agents/opencode`, `planner`, `components/skills` | No se inicia descubrimiento global, no se usa `SkillsDir(home)` ni se expande una selección de skills upstream. El único destino está fijado en el código; no requiere grafo ni resolución de dependencias. |
| `backup`, `components/mutationjournal`, `state`, `verify` | No se restaura sobre HOME, no se utilizan los escritores ni el estado de Gentle-AI. Se adapta la noción de estado anterior y compensación a creación exclusiva. La comprobación exige lectura real del único archivo, nunca un chequeo omitido. |

## Aprobación, coexistencia y recuperación

- La [documentación oficial](https://opencode.ai/docs/skills/) asigna el ID por
  directorio y el nombre visible por frontmatter. El único destino es
  `.opencode/skills/adam-engagement-intake/SKILL.md`, dentro del workspace.
  **Descubrimiento verificado en OpenCode 2.4.3**: se inició el servicio local en
  un laboratorio sin red externa, con HOME y workspace de prueba. En `GET /api/skill`
  se esperó a ver el control de disco `cognitive-doc-design`, instalado junto al
  componente. El control siguió visible antes, durante y después de la instalación
  (`1 → 1 → 1`); tras instalar y retirar desde la TUI, Engagement Intake dio
  `0 → 1 → 0`. El ID, el nombre visible, la ruta y el cuerpo devueltos coincidieron
  con el archivo instalado. La consulta puntual `--standalone` no llegó a listar
  **ninguna** de las dos skills instaladas. No prueba ausencia. No se invocó la
  skill ni ningún modelo. La TUI comprueba el archivo, no inicia este servicio.
- El registro vive en `$XDG_STATE_HOME/adam-ai/adam-engagement-intake.json`
  (por defecto, `~/.local/state/adam-ai/` en el HOME de prueba). U3 admite un
  único workspace por laboratorio. Se registran host, componente, versión,
  workspace, destino, hash, identidad, directorios creados y verificación.
  Los directorios nuevos son `0700` y ambos archivos `0600`. No hay datos del
  engagement en el registro. El estado previo del archivo es **ausente**:
  crear un backup vacío no permitiría recuperar nada.
- Preview y Apply comparan tipo, identidad, modo, estado y contenido relevante.
  Apply toma un bloqueo no bloqueante sobre el directorio del laboratorio.
  No se sigue ningún enlace simbólico en el recorrido; las escrituras de
  archivos son exclusivas y relativas al descriptor del padre. Un archivo ajeno,
  incluso idéntico, no se adopta. Si cambia la revisión, hace falta otro plan.
- Ante un error de escritura se intenta retirar la creación parcial identificada.
  Si falla la verificación o el registro, el pipeline compensa los pasos que
  tuvieron éxito. Una retirada comprueba identidad y bytes, mueve sin
  reemplazo al nombre hermano `.adam-withdraw`, comprueba de nuevo y retira.
  Los directorios existentes o ahora compartidos permanecen. Un conflicto se
  conserva y se informa, sin declarar éxito.
- Si falta el archivo pero queda un registro válido, **Manage installation**
  permite revisar la limpieza del registro. Un archivo sin registro, un
  `.adam-withdraw` residual o un registro dañado no se reconcilian por
  conjetura. Se conservan para inspección manual. No se promete una transacción
  atómica entre dos sistemas de archivos ni recuperación automática tras un
  corte de alimentación. El laboratorio privado no es una frontera contra un
  proceso hostil que ya controle la misma cuenta.
