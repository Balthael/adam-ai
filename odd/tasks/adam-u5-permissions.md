# U5 · Permissions y Approval Gates
Laboratorio local: una revisión humana de una solicitud sintética, nunca una autorización operativa. Base `9038c33a65220d935c9ad62bc025c6651dd408a0`, rama existente `bootstrap/adam-ai`. Sin staging, commits ni publicación.
Estrategia: entrega local única; estimación >400 líneas con pruebas. Go 1.26, reloj controlado y PTY/VTE sin red. Riesgo alto: guardas de permisos (2) y confirmación visual compartida (3).

## Specs
- S1. «Lee adam-ai.md, AGENTS.md y los ADR aceptados.» «Reutiliza el Core de U4.» «El Core debe permanecer independiente de OpenCode, los modelos de IA y la TUI.» Alcance y límites completos: L1 §§1–3.
- S2. «Implementa un evaluador determinista de permisos basado en mínimo privilegio y denegación por defecto.» «Diferencia requisitos de aprobación resolubles de condiciones desconocidas que deben seguir denegándose.» Campos y precedencia: L1 §§3–4.
- S3. «Utiliza una representación canónica y comprobable de los datos aprobados.» «Un cambio material en la solicitud, Scope o política debe invalidar la aprobación anterior.» Vinculaciones, caducidad, reevaluación y revocación: L1 §5.
- S4. «Al cerrar el laboratorio, ninguna aprobación debe permanecer automáticamente utilizable.» «No ejecutará» herramientas: restricciones exactas de L1 §§2,6,9.
- S5. «Una confirmación no podrá realizarse antes de presentar la información material.» «Editar los datos o redimensionar el terminal deberá invalidar la revisión visual cuando corresponda.» Flujo, detalles y estados: L1 §7.
- S6. «Utiliza relojes controlados y datos sintéticos.» «Preserva las regresiones de U1, U2, U3 y U4.» Matriz de casos y evaluación de CI: L1 §8.
- S7. «Clasifica U5 como riesgo alto.» «Conserva la identidad exacta del candidato, las evidencias y el manifiesto de archivos.» Revisión y trece entregables: L1 §10. «Cualquier contingencia requerirá la autorización correspondiente.»

## Tasks
- T1 · S1–S4,S6 · inline: política y estados en memoria · RED (tipos ausentes) → GREEN (`go test -count=1 ./core`, sin red) · sin commit
- T2 · S4–S6 · inline: TUI y laboratorio · RED (flujo y lanzador ausentes) → GREEN (TUI, perfiles, VTE U4/U5, reapertura del mismo almacén y lanzador sin argumentos) · sin commit
- T3 · S1,S6,S7 · inline + verificación independiente: ADR y cuatro capturas disponibles; comprobaciones y revisión de riesgo alto en curso · sin commit

## Log
L1 — Solicitud original:

# ADAM-AI — U5: PERMISSIONS Y APPROVAL GATES

U4 queda formalmente cerrada mediante el commit local:

9038c33a65220d935c9ad62bc025c6651dd408a0

Autorizo la implementación local de U5 dentro del alcance siguiente.

## 1. Contexto obligatorio

Lee adam-ai.md, AGENTS.md y los ADR aceptados.

Presta especial atención a las secciones:

- Core Portable.
- Engagement.
- Scope.
- Approval Gates.
- Agent != Model.
- Task Model.
- Capability Resolver.
- UX del configurador.

Verifica el repositorio y la integridad del documento maestro.

Reutiliza el Core de U4. No repitas la auditoría general de Gentle-AI.

## 2. Objetivo

Implementar una política determinista de permisos y aprobaciones humanas sobre solicitudes estructuradas de acciones.

El Core debe permanecer independiente de OpenCode, los modelos de IA y la TUI.

U5 no ejecutará herramientas, no concederá permisos efectivos sobre un host y no implementará todavía agentes operativos.

## 3. Modelo mínimo de solicitudes

Representa una solicitud mediante:

- Identificador de solicitud y Task.
- Engagement.
- Identidad o rol del agente.
- Target.
- Método.
- Acción.
- Capability.
- Proveedor o herramienta propuesta, cuando corresponda.
- Límites.
- Versión e identidad del Scope.
- Versión e identidad de la política.

No implementes todavía un sistema completo de gestión de Tasks.

Utiliza exclusivamente identidades, capacidades y solicitudes sintéticas para las pruebas.

No confundas la identidad declarada de un agente con una identidad autenticada por un host.

## 4. Permission Policy

Implementa un evaluador determinista de permisos basado en mínimo privilegio y denegación por defecto.

Distingue explícitamente:

- Dentro de Scope.
- Permitido por la política del agente.
- Aprobación humana requerida.
- Aprobación válida.
- Solicitud denegada.

Reutiliza Scope Validator de U4.

Una aprobación humana no puede superar una exclusión, prohibición, falta de autorización, restricción no evaluable ni permiso denegado.

No interpretes in_scope_only como autorización efectiva.

Diferencia requisitos de aprobación resolubles de condiciones desconocidas que deben seguir denegándose.

Cambiar de modelo de IA no debe modificar los permisos de un agente.

No introduzcas todavía una plataforma RBAC completa ni una política permisiva por defecto.

## 5. Approval Gates

Cada aprobación debe quedar vinculada inequívocamente a:

- Solicitud y Task.
- Engagement.
- Agente.
- Target.
- Acción y método.
- Capability y proveedor, cuando corresponda.
- Scope.
- Política de permisos.
- Límites.
- Momento de aprobación.
- Expiración.

Utiliza una representación canónica y comprobable de los datos aprobados.

Implementa los estados mínimos necesarios para solicitar, aprobar, denegar, expirar y revocar una aprobación.

Un cambio material en la solicitud, Scope o política debe invalidar la aprobación anterior.

Comprueba nuevamente las condiciones vigentes cada vez que se evalúe una aprobación.

No permitas aprobaciones genéricas, ilimitadas o transferibles entre solicitudes.

No implementes todavía consumo de autorizaciones de ejecución: no existe un ejecutor en U5.

## 6. Persistencia

Para este incremento, prioriza mantener las solicitudes y aprobaciones de prueba dentro de la sesión del laboratorio.

Al cerrar el laboratorio, ninguna aprobación debe permanecer automáticamente utilizable.

No crees un sistema complejo de almacenamiento de permisos ni introduzcas una base de datos nueva.

Si consideras imprescindible persistir algún dato, presenta la necesidad y su política de recuperación antes de ampliar el alcance.

## 7. Experiencia TUI

Conserva Charm v2, nuestra identidad Cyan y los principios UX establecidos.

Integra una experiencia sencilla vinculada al engagement:

- Crear una solicitud sintética.
- Evaluar Scope y permisos.
- Mostrar los motivos de denegación.
- Revisar una solicitud pendiente.
- Aprobar, denegar o revocar.
- Consultar su estado.

La vista principal debe mostrar información esencial, límites y riesgos materiales.

Utiliza View details para información técnica.

Reutiliza la lógica de aprobación informada de U4 cuando sea razonable. No dupliques innecesariamente mecanismos de confirmación.

Una confirmación no podrá realizarse antes de presentar la información material.

Editar los datos o redimensionar el terminal deberá invalidar la revisión visual cuando corresponda.

No presentes capacidades sintéticas como herramientas instaladas o verificadas.

## 8. Pruebas

Comprueba como mínimo:

- Solicitud válida dentro de Scope.
- Target fuera de Scope.
- Exclusión explícita.
- Método prohibido.
- Permiso inexistente.
- Agente desconocido.
- Capability desconocida.
- Autorización ausente o expirada.
- Solicitud incompleta o ambigua.
- Aprobación pendiente, válida, denegada, expirada y revocada.
- Cambio de target.
- Cambio de agente.
- Cambio de acción, método o capability.
- Cambio de proveedor.
- Cambio de límites.
- Cambio de Scope.
- Cambio de política.
- Intento de reutilizar una aprobación para otra solicitud.
- Intento de ampliar Scope mediante una aprobación.
- Confirmación prematura.
- Edición y redimensionamiento durante la confirmación.
- Cancelación sin efectos.
- Cierre de sesión sin reutilización automática de aprobaciones.

Utiliza relojes controlados y datos sintéticos.

Preserva las regresiones de U1, U2, U3 y U4.

Evalúa incorporar a la CI la prueba PTY/VTE de aprobación informada de U4, que actualmente está fuera de ella. Justifica cualquier requisito adicional del ejecutor.

No actualices Bubble Tea, Lip Gloss, Bubbles ni colorprofile en esta unidad.

## 9. Seguridad

No ejecutes herramientas ofensivas.

No realices resolución DNS, escaneos ni conexiones contra objetivos.

No modifiques permisos reales de OpenCode.

No ejecutes modelos de IA desde el producto.

No modifiques mi instalación real, mis credenciales ni configuraciones personales.

Utiliza únicamente HOME y workspace aislados.

La decisión positiva de U5 deberá describirse como satisfacción de la política, no como enforcement efectivo sobre el host.

## 10. Revisión y entregables

Clasifica U5 como riesgo alto.

Conserva la identidad exacta del candidato, las evidencias y el manifiesto de archivos.

Realiza una revisión independiente de seguridad, arquitectura, fiabilidad y resiliencia.

Prioriza el procedimiento nativo cuando funcione. Si aparece un bloqueo documentado del proveedor, informa sin repetir indefinidamente las solicitudes ni reducir el riesgo. Cualquier contingencia requerirá la autorización correspondiente.

Conserva los informes de revisión en una ubicación local que no dependa exclusivamente de un directorio temporal efímero, sin incorporarlos automáticamente a Git.

Entrega:

1. Arquitectura implementada.
2. Modelo de permisos y aprobaciones.
3. Archivos afectados.
4. Infraestructura reutilizada.
5. Ejemplos reales de decisiones.
6. Capturas de la TUI.
7. Resultados de pruebas.
8. Evidencia de invalidación de aprobaciones.
9. Comando único para probar U5.
10. ADR breve.
11. Estado de revisión.
12. Estado de Git.
13. Riesgos residuales.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

## Restricciones

No modifiques adam-ai.md.

No introduzcas dependencias innecesarias.

No implementes agentes operativos, ejecución de herramientas, routing, Evidence, Engram ni U6.

No hagas staging, commits, push, PR, merge, releases ni publicaciones.

Comunícate siempre en español.

Evita sobreprocesamiento, abstracciones prematuras y refactors masivos.

Comienza U5.

L2 — Base limpia y maestro verificados. El ADR 0004 describe el registro U4, no una aprobación de solicitudes U5. El texto RoE libre de U4 (incluidas aprobaciones pendientes) nunca puede consumirse como un requisito tipado de U5. El único caso positivo de este laboratorio será la lectura simulada de una ficha de inventario; sin función de ejecución ni importación de decisiones.

L3 — RED/GREEN de dominio y TUI observados. VTE 0.84 comprobó el bloqueo tras editar o redimensionar, la decisión válida después de presentar el cuadro, denegación, exclusión, revocación y reapertura del mismo registro sin aprobación. El ensayo de lanzadores bajo un segundo espacio de nombres no pudo abrirlo; los tres perfiles pasaron al invocar directamente sus lanzadores aislados, con HOME y workspace de prueba. El lanzador U5 sin binario precompilado pasó. No se instaló software ni se modificó la CI alojada. Las capturas, el manifiesto y los dictámenes externos se conservan bajo el directorio Git local `adam-ai-evidence/u5/`, no en los archivos del producto. El estado posterior a la congelación se registra allí para no cambiar la identidad revisada.
