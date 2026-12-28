# ADR 0010 · Una aprobación por evaluación, comprobada en cada llamada

**Estado: candidato local de v0.1.6-preview.8.** El operador aceptó qué cubre la aprobación y qué sigue preguntando. Falta validarlo en Kali con un modelo real.

## Problema

Hasta la `.7`, OpenCode preguntaba antes de cada llamada. Una prueba web son decenas de llamadas: el operador acaba aprobando sin leer, o activa **Allow always**, que guarda un permiso para esa herramienta sin límite de host ni de tiempo. Ninguna de las dos cosas protege.

## Decisiones

| Decisión | Qué resuelve y qué se descarta |
|---|---|
| Un aviso inicial, `adam_start_assessment` | Muestra hosts exactos, exclusiones, herramientas, duración y máximo de llamadas. Se descarta deducir el alcance del texto de la petición: el operador aprueba lo que lee, no lo que un programa interpreta. |
| El plugin comprueba cada llamada | El modelo no decide si algo está cubierto. Lo desconocido o ilegible pregunta. Se descarta `allow` en la definición del agente: no puede limitar por host ni caducar. |
| Hosts exactos, 4 horas y 500 llamadas; 8 horas como máximo | Una aprobación sin fin equivaldría a autonomía ilimitada, que `adam-ai.md` §18 y §44 descartan. `/adam-revoke` la retira. |
| Una exclusión incluye todo lo que hay debajo | `/admin/*` se lee como `/admin`. Otros comodines, marcadores como `:id` y rutas con `..` se rechazan: parecerían excluidos sin estarlo. |
| **Allow always** no la amplía | Mientras está vigente, lo que no cubre pregunta aunque haya un permiso guardado. El aviso inicial no se puede guardar. |
| Demostrar un impacto sigue aparte | Requiere un sí en la conversación al efecto exacto. El plugin no puede distinguir una prueba inofensiva de una explotación por el contenido de la petición: esa parte depende del contrato del agente. |
| Memoria del proyecto incluida | Permite retomar el trabajo. Es local, privada por carpeta y no autoriza nada. |
| Todo se instala para el usuario | Una carpeta nueva no necesita instalador. El archivo de evidencias (registrar, archivar y recuperar) sigue siendo por carpeta, porque OpenCode carga su diálogo desde ella. |

Supera, para el agente de usuario y durante una evaluación aprobada, la decisión de ADR 0009 de pedir permiso en cada acceso a `adam-work/`. `adam-work/engagement.json` sigue preguntando siempre y las copias de `resume/` no se pueden editar.

## Carpetas creadas con `umask 0002`

Kali crea carpetas `0775`. Los MCP del usuario las aceptan solo si están dentro de HOME, son propias, no tienen ACL y nadie más pertenece al grupo de la cuenta. El archivo de evidencias y HOME conservan la comprobación estricta. Se descarta corregir permisos al arrancar: un servidor no debe cambiar carpetas del operador sin que lo pida.

## Límites

- **No es un filtro de red.** Se compara lo que declara cada llamada. Un enlace, una redirección, o código que construya una dirección al ejecutarse, puede abrir otro host o una ruta excluida; la siguiente acción allí pregunta. Para aislar de verdad, usa una máquina de pruebas con salida limitada.
- **Una petición GET o POST puede cambiar datos.** El plugin pregunta por `DELETE`, `PUT` y `PATCH`; el resto depende del contrato.
- **El historial de Burp se filtra por la expresión que se pide**, no por lo que devuelve. Un cuerpo que mencione el host puede pertenecer a otro sitio.
- Un repositorio hostil puede desactivar el plugin desde su propia configuración, como ya ocurría. Revisa la configuración de OpenCode de un repositorio que no conoces.
