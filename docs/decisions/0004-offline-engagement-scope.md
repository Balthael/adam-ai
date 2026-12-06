# ADR 0004 — Consultar el alcance no autoriza una acción

**Estado: implementado localmente en U4; pendiente de aceptación del propietario.**
Un engagement reúne lo que declara el operador. El Core puede decir «este objetivo y este método coinciden con la declaración vigente». No puede comprobar la autoridad legal, autorizar ejecución ni controlar las herramientas de OpenCode.

## Probar en un laboratorio

Desde la raíz y con terminal interactivo:

```sh
sh scripts/adam-u4-lab.sh
```

El lanzador reutiliza el aislamiento de [U3](0003-reversible-project-skill.md): requiere Linux, `bwrap`, Go 1.26 y los módulos disponibles localmente (o un binario precompilado como argumento). Imprime el directorio privado que conservará. No monta la configuración del operador ni necesita acceso a la red.

1. Entra en **Engagements → C Create**. El formulario parte de datos sintéticos editables; `D` muestra restricciones, límites, aprobaciones y una ventana de trabajo opcional. Introduce solo referencias, nunca secretos.
2. Con `R` revisa **todos** los datos. `Y` guarda un borrador sin declaración; `A` declara la autorización y aprueba el registro. Ambas son decisiones sobre **este registro**, no sobre una acción. `Esc` cancela sin guardar.
3. En **Review engagement**, `D` consulta alcance, RoE y versión; `E` evalúa un objetivo y un método. Para el ejemplo vigente: `app.example` + `review` está dentro del alcance; `192.0.2.8` + `review` se deniega por exclusión, aunque pertenece al CIDR incluido. `sub.app.example` queda fuera. Un borrador nunca da resultado positivo.

Capturas del binario en un terminal VTE de 94 × 33, dentro del laboratorio:
[crear](../screenshots/u4/01-create.png) · [confirmar](../screenshots/u4/02-confirm.png) · [consultar](../screenshots/u4/03-record.png) · [dentro del alcance](../screenshots/u4/04-in-scope.png) · [denegación](../screenshots/u4/05-denied.png) · [lista](../screenshots/u4/06-saved.png).

**Corrección posterior, mismo formulario:** la [confirmación con fracciones](../screenshots/u4/07-fractional-review.png) y la [consulta tras reabrir](../screenshots/u4/08-fractional-readback.png) muestran los mismos instantes en UTC. La presentación conserva los nanosegundos significativos; un instante con precisión superior que no sea representable se rechaza antes de confirmar. El inicio se incluye y la expiración se excluye.

Cada lanzador elige su perfil mediante un argumento fijo del arranque compartido. U3 fija la entrada de engagements en `0` y U4 en `1` **después** de limpiar el entorno del proceso. Es una selección de interfaz en un laboratorio, no autorización de operaciones. `python3 scripts/test-adam-lab-profiles.py /ruta/al/binario` prueba ambos lanzadores en PTY con variables contaminadas y `strace` (sin objetivos de red).

**Fechas admitidas.** Introduce `AAAA-MM-DDThh:mm:ss` y una zona `Z` o `±hh:mm`. Las horas son `00–23` y los minutos y segundos `00–59`; también se comprueba el calendario. Se rechaza `+00:60` antes de convertir a UTC. Para conservar el formato existente del formulario, la fracción admite punto o coma y, después de nueve cifras, solo ceros de relleno. Son extensiones explícitas de entrada, no una afirmación de RFC 3339 estricto. En disco se verifican las seis marcas temporales antes de decodificarlas y se sigue exigiendo el JSON canónico de esquema 1; no se migran registros.

**Lectura y recuperación.** El listado conserva los registros verificados e indica cuántas entradas no pudo verificar, sin abrir enlaces ni modificar recursos ajenos. Si no puede confiar en el directorio o completar su lectura, no ofrece ningún registro. Abrir o evaluar vuelve a comprobar el ID. Tras un fallo de guardado, el título distingue fallo, limpieza pendiente y sincronización no confirmada; usa las flechas para leer la causa y la acción indicada antes de reintentar.

## Límites entre componentes

| Componente | Decisión y alternativa descartada |
|---|---|
| `cmd/adam-ai/core` | Tipos Go y función pura `Evaluate(engagement, request, now)`. El tiempo es un argumento: una prueba no duerme ni depende de la fecha del host. Sin Charm, disco, DNS, modelos ni adaptadores de ejecución. |
| `Engagement` | ID, nombre, cliente, objetivo, referencia, autorización declarada, estado de borrador/aprobado, ventana, Scope, RoE y fechas. No hay campos de credenciales. Una referencia por sí sola no es una declaración ni una prueba legal. |
| `Scope` y `Target` | Inclusiones y exclusiones tipadas (`ip`, `cidr`, `domain`). `net/netip` interpreta direcciones; los dominios ASCII se comparan completos, sin distinguir mayúsculas. No se infieren subdominios ni direcciones resueltas. Se rechazan, entre otros, comodines, URLs, rangos, CIDR con bits de host, IPv6 con zona o mapeada a IPv4. La solicitud admite **un solo host**, no una red completa. |
| Versión | `v1:` + SHA-256 del contenido canónico clasificado por inclusión/exclusión. Cambiar una regla de Scope cambia la versión; cambiar solo el orden al introducir las mismas reglas no. No es una firma ni una versión de las RoE. Una revisión incompatible con su contenido invalida el registro. |
| `Rules` y `Decision` | Métodos como identificadores exactos declarados por el operador; la prohibición gana. Las dos ventanas son intervalos `[inicio, fin)`. El resultado contiene motivo, objetivo, versión, condiciones y aprobaciones pendientes. El texto libre de restricciones y límites **no se interpreta como satisfecho**. No hay acción asociada al resultado `in_scope_only`. |
| `cmd/adam-ai/engagementstore` | Un JSON privado por ID bajo `$XDG_STATE_HOME/adam-ai/engagements` (por defecto `~/.local/state/adam-ai/engagements`). No usa el archivo de propiedad de U3. Directorio privado `0700`, archivo `0600`. Escritura temporal completa y sincronizada; publicación por `RENAME_NOREPLACE`, sin sustituir un destino existente. Recorrido por descriptores sin seguir enlaces; se valida propietario, modo, formato e identidad del registro. No hay base de datos ni servicio. |
| TUI | Solo la entrada explícita del laboratorio U4 conecta el formulario al almacén. Antes de evaluar vuelve a leer el registro por ID: una copia antigua en pantalla no sustituye un registro ausente o inválido. La skill de U3 no interviene. |

## Límites de este incremento

Para el primer guardado, el almacén prepara cada directorio nuevo bajo un nombre privado, establece `0700` sobre su descriptor y lo publica sin reemplazar. El archivo se ajusta a `0600` mediante el descriptor de creación exclusiva. No se cambia la `umask` del proceso ni el modo de un recurso preexistente. Un directorio preexistente sin permisos de escritura no se «repara»: el guardado falla. Una imposibilidad de retirar un temporal se informa como creación parcial.

No existe edición *in situ*, borrado ni promoción automática de un borrador: se guarda otra instantánea si cambian los datos. No hay firma, cifrado en reposo ni protección frente a otro proceso hostil con el mismo usuario. Un cierre abrupto antes de publicar puede dejar un temporal privado que no se lista como engagement; si falla la sincronización del directorio después de publicar, se informa de la incertidumbre. Cada invocación del lanzador crea un laboratorio nuevo: la lectura posterior se conserva en el mismo espacio de estado, no entre laboratorios distintos.
