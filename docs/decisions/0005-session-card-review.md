# ADR 0005 · Revisar solicitudes sintéticas sin otorgar permisos al host

**Estado: implementado para evaluación local; pendiente de revisión y aceptación.** U5 añade una decisión humana de sesión a la evaluación offline de U4. «Policy satisfied» describe una ficha de inventario sintética; no autentica al agente, no acredita al proveedor y no autoriza una acción.

## Probar el recorrido

Desde un terminal Linux en la raíz, con los requisitos del [laboratorio U4](0004-offline-engagement-scope.md):

```sh
sh scripts/adam-u5-lab.sh
```

1. En **Engagements**, crea el ejemplo sintético y revisa sus datos antes de guardar el registro aprobado. Esto declara el engagement; todavía no existe ninguna solicitud de U5.
2. En el registro abre **P Permissions → C Create**. Cambia el objetivo con **T** o el número de fichas con **L**. **R Submit** evalúa y reemplaza la solicitud de esta sesión; **Esc** cancela la edición sin reemplazarla.
3. Una solicitud permitida queda **pendiente**. Lee sus datos, el límite y la expiración. Solo después de presentar todas las filas se admite **A Approve** o **N Deny**. **B Edit** prepara otra solicitud: debe revisarse de nuevo. **Esc** sale de la revisión sin decidir.
4. **S Check** relee el engagement y muestra el estado en el instante indicado. **D View details** muestra versiones y huellas completas; **R Review → X Revoke** revoca una aprobación vigente tras presentarla. Salir del proceso elimina solicitudes y decisiones; volver a abrir el mismo registro U4 no las recupera.

| Ejemplo con el engagement de demostración | Resultado |
|---|---|
| `app.example`, `review`, `inspect-card`, una ficha | Scope coincide; la política coincide; falta la decisión humana. |
| La misma solicitud tras la revisión completa | `policy_satisfied` hasta la expiración, salvo revocación o invalidación anterior. Sin ejecución. |
| `192.0.2.8` | `excluded`. No se ofrece aprobación. |
| `outside.example` | `outside_scope`. |
| Tres fichas con política de dos | `limit_denied`, aunque Scope coincida. |

## Por qué

- **Un único caso positivo cerrado.** `core/card_review.go` acepta exclusivamente el rol declarado `fixture-reviewer`, método `review`, acción `inspect-card`, capacidad `inventory-card`, proveedor ficticio `local-fixture` y dos objetivos de documentación. No existe un registro extensible de herramientas. El modelo de IA no forma parte de esta decisión.
- **Primero Scope, después permiso, finalmente revisión humana.** Se llama a `core.Evaluate` en cada decisión. Una aprobación pendiente de U4 es texto libre sin identidad verificable: sigue siendo una denegación. Solo la obligación tipada que introduce la política de fichas es resoluble. No se modifica el engagement para despejar otra condición.
- **Vinculación comprobable, no secreto ni firma.** La solicitud lleva identificadores de solicitud, Task, engagement y Scope (el propietario es el engagement), versión canónica de Scope y política con identidad y versión. La huella SHA-256 se calcula sobre estructuras JSON de campos fijos, con esquema versionado, solicitud y engagement completo. La versión de política vincula edición, regla, objetivos, límites y duración. La huella de una aprobación vincula la del sujeto y sus instantes UTC de aprobación y expiración. Ninguna API acepta una huella como credencial.
- **Una sola revisión en memoria.** El límite temporal es el primero entre cinco minutos desde la solicitud y el fin de las dos ventanas U4; el extremo final es exclusivo. Se releen el registro y las condiciones antes de decidir. Un cambio material observado invalida la revisión aunque después se restaure el contenido anterior; un retroceso de reloj no la reactiva. El estado mostrado es la última comprobación, no un permiso continuamente actualizado. No hay base de datos, consumo, contador de ejecuciones ni recuperación de aprobaciones.
- **Una sola confirmación visual.** U4 y U5 usan el mismo acuse de filas entregadas al TTY, asociado a contenido, tamaño y página. Editar, salir o redimensionar rompe la revisión visual. Esto no demuestra que la persona haya leído o comprendido los datos.

## Verificación y CI

Las pruebas de `core` usan tiempo controlado. Las de la TUI distinguen un cuadro propuesto de uno escrito. `scripts/test-adam-card-pty.py` contrasta el recorrido con las filas visibles de VTE y reabre **el mismo** almacén; `scripts/test-adam-review-pty.py` conserva la regresión U4. Los perfiles U3/U4 no exponen U5.

**Propuesta de CI:** incorporar ambos ensayos gráficos en un trabajo Linux dedicado cuando se compruebe su imagen. Necesita Xvfb, Xauthority, PyGObject, GTK 3 con tipografía monoespaciada y VTE con `Terminal.get_text_format`; no son dependencias del producto. La ruta opcional de capturas de prueba usa `xwd` en el display privado. Se descarta un ensayo que acepte texto crudo del PTY como sustituto: no observa clipping, sobrescrituras ni el viewport real. U5 no cambia la CI alojada ni las versiones de Charm/colorprofile.
