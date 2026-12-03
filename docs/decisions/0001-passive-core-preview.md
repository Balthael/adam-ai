# ADR 0001 — Vista previa local de Adam-AI Core

**Estado: aceptado para U1.** Base: `Gentleman-Programming/gentle-ai`,
`v5.0.0`, commit `4716b3cbca158c35c3b316dbd517f54e5f240f97`. Se conservan la
licencia MIT y el aviso de copyright del upstream en `LICENSE`.

**Decisión.** `cmd/adam-ai` es una entrada al módulo Go existente, no otro
instalador. Sin argumentos o con `preview`, presenta la identidad de Linux,
la presencia de un ejecutable OpenCode en `PATH` y la composición prevista de
Core. `--help` y `--version` no necesitan descubrimiento. Reutiliza el lector
de distribución de `internal/system`, `DetectTools` y los tipos del catálogo;
la entrada, la selección descriptiva y su presentación son propias de Adam-AI.

**Alternativa descartada.** Usar `app.RunArgs`, `tui.Model` o el dry-run del
instalador arrastraría sondeos, consultas de actualización o reconciliación
de estado. Una pantalla estática no necesita esos efectos ni un pipeline.
El arranque no lee configuraciones de hosts, memoria ni estado de Gentle AI.

**Comprobación y límite.** `go build -o ./adam-ai ./cmd/adam-ai && ./adam-ai`.
La prueba Linux en `e2e/adam_preview` observa el binario con un HOME aislado.
Encontrar un ejecutable no acredita su versión ni su compatibilidad. Esta
salida no aplica Scope, no demuestra que Core esté instalado y no constituye
un Installation Plan. La interacción se evaluará en U2, no en este cambio.
