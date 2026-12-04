# Adam-AI U2 — integración de Charm v2
Objetivo: migrar la U2 local ya existente sin modificar el maestro, ejecutar clientes ni implementar U3.
Rama actual: `bootstrap/adam-ai`; solo entrega local, sin staging ni commits. Pruebas: Go y PTY Linux, `umask 0022`.

## Specs
S1. «Diseño de dos paneles: navegación y contexto.» «Información contextual dinámica al cambiar la selección.» «Adaptación automática a terminales pequeños.»
S2. «Identidad Cyan.» «Bordes y selección destacada.» «Ayuda contextual de teclado.» «Mejora la identidad ASCII de ADAM-AI y utiliza una paleta semántica consistente. Prefiero texto principal blanco o gris claro, reservando el verde para estados positivos, el amarillo para advertencias y el rojo para errores.»
S3. «Reutiliza y adapta la infraestructura visual de Gentle-AI cuando sea viable.» «No te limites a copiar la PoC ni dediques esta unidad a perfeccionar detalles gráficos indefinidamente.»
S4. «Procede con la migración definitiva de U2 conforme a la autorización y criterios anteriores.» Conservar CLI estática, detección/catálogo pasivos, salidas de teclado y coexistencia. Usar el binario integrado, no el de la PoC, para las pruebas.

## Tasks
- T1 · S1–S4 · inline (una integración) · implementada y probada · sin commit.
- T2 · S1–S4 · binario y regresión clásica comprobados; verificación independiente completada (dependencias, ítem 5) · sin commit.

## Log
L1. He probado personalmente la demostración de Charm v2 y apruebo su dirección visual.

Conserva especialmente:

- Diseño de dos paneles: navegación y contexto.
- Información contextual dinámica al cambiar la selección.
- Adaptación automática a terminales pequeños.
- Identidad Cyan.
- Bordes y selección destacada.
- Ayuda contextual de teclado.

Mejora la identidad ASCII de ADAM-AI y utiliza una paleta semántica consistente. Prefiero texto principal blanco o gris claro, reservando el verde para estados positivos, el amarillo para advertencias y el rojo para errores.

Reutiliza y adapta la infraestructura visual de Gentle-AI cuando sea viable.

No te limites a copiar la PoC ni dediques esta unidad a perfeccionar detalles gráficos indefinidamente.

Procede con la migración definitiva de U2 conforme a la autorización y criterios anteriores.

L2. Base de Git `d5610d6c4`, más la U2 local de 11 archivos. La PoC aprobada es un testigo independiente, no un paquete del producto. Forecast: aproximadamente 400–650 líneas de diferencias frente a esa U2, incluido el reemplazo del bucle raw y sus pruebas. La compatibilidad Go de consumidores del módulo raíz debe comprobarse por separado.

L3. El propietario seleccionó «Aislar Adam (recomendado)»: módulo Go 1.26 en `cmd/adam-ai`, manteniendo el módulo raíz y la CI de Gentle Shell en Go 1.25.10. Nuevo comando desde la raíz: `go -C cmd/adam-ai build -o ../../adam-ai .`.

L4. «Aplicar parche local (recomendado)». `strace` mostró `nscd` y `tmux info` antes de `main`; solo Adam sustituye `colorprofile` v0.4.3 con licencia y detección automática sin E/S. Las pruebas U1/U2 se trasladaron juntas al módulo de Adam: elevar la versión del compilador para las pruebas del clásico no es necesario.

L5. RED observado para contexto dinámico y desplazamiento inverso al final de página; GREEN en el modelo, el proceso y el PTY. `go test`, `go vet` y `go mod verify` del módulo pasaron; también los paquetes raíz de catálogo, sistema, layout, pantallas y TUI. Cuarenta arranques silenciosos y 14 con `Z` pasaron. Pantallas clásicas idénticas frente a la U2 anterior en 7 anchos × 4 alturas, ambas variantes y sus selecciones. `go.mod`, `go.sum`, CI raíz y `adam-ai.md` sin cambios. No se ha ejecutado la suite global del upstream.

L6. Verificación independiente: S1–S4 cumplidos en el binario recompilado. Reprodujo ambos paneles y los límites de tamaño, colores con y sin `NO_COLOR`, salidas por teclado y señales, pasividad de `PATH`, y la equivalencia clásica en 20 000 entradas. La compilación raíz pasó con Go 1.26.8; no se ejecutó con el compilador exacto Go 1.25.10, no disponible localmente. La CI raíz no cubre el módulo anidado. Capturas y binario integrado en `/tmp/opencode/adam-u2-evidence.XMzcoadZ`.
