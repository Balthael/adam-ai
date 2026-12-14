# U8 — Capabilities y lectura HTTP sintética
Objetivo: una lectura fija por `curl`, revisada por el operador y registrada en Evidence. Rama `bootstrap/adam-ai`; solo cambios locales, sin staging, commits ni publicación.
Runner: Go offline y laboratorio Linux en namespace. Entrega única; previsión superior a 400 líneas con pruebas, sin dividir el candidato. Riesgo: ítems 2 y 4 (autorización, ejecución y cancelación).

## Specs

- S1 (§1–2): «Task → Capability Request → Provider Resolution → Scope → Permission Policy → Human Approval → Final Validation → Tool Adapter → Native Tool → Structured Result → Evidence.»
- S2 (§3–4): «Detectar un binario no significa que Adam-AI tenga una integración funcional con él.» «No ejecutes automáticamente binarios desconocidos o no confiables encontrados en PATH.»
- S3 (§5–7): «La aprobación debe vincularse al proveedor concreto y a los límites de la operación.» «Una solicitud cancelada, denegada, expirada o inválida debe producir cero ejecuciones de la herramienta.»
- S4 (§6): «El objetivo de aceptación es un servicio HTTP local creado exclusivamente para las pruebas, dentro de un entorno aislado y sin acceso a redes externas.»
- S5 (§8): «Además de SHA-256, registra:» «Procedencia.» «No copies artefactos originales a Engram.» «Diferencia una ejecución exitosa de una captura incompleta, truncada, fallida o no verificable.»
- S6 (§9–11): «Integra el estado de herramientas dentro de Diagnostics o Manage installation.» «No presentes una prueba manual como ejecución autónoma del agente.»
- S7 (§12–14): «Conserva manifiestos, resultados y evidencias en almacenamiento local no efímero.» «No hagas staging, commits, push, PR, merge ni publicaciones.»

## Tasks

- T1 · S2,S6 · inline, catálogo y diagnóstico pasivo · comprobado con PATH vacío y binarios señuelo; sin commit.
- T2 · S1,S3,S4 · inline, política ligada a solicitud y adaptador fijo · comprobado en namespace con curl real; sin commit.
- T3 · S1,S5,S6 · inline, laboratorio del operador, importación y guía · prueba positiva simulada y PTY de cancelación comprobados; sin commit.
- T4 · S1–S7 · regresión y verificación independiente del candidato completo · resultados externos a esta ficha en el archivo local del candidato para no cambiar sus bytes después de la revisión; sin commit.

## Log

L1 · Solicitud del propietario (primera parte):

# ADAM-AI — U8: CAPABILITIES Y NATIVE TOOL ADAPTERS

U7 queda formalmente cerrada mediante el commit local:

f9da3fbd1bd533d469a4df4382dac00443b4f682

Autorizo la implementación local de U8 dentro del alcance siguiente.

## 1. Contexto obligatorio

Lee adam-ai.md, AGENTS.md y los ADR vigentes.

Comprueba:

- Rama bootstrap/adam-ai.
- HEAD correspondiente al cierre de U7.
- Working tree limpio.
- SHA-256 autorizado del maestro: 52ed19b7de533f11f912d49c1f97d74de50284596f17a611f0aaa8ecb67fff79.

Presta especial atención a Native-first, Tool Installation Policy, Capability-based Design, Capability Resolver, Scope, Approval Gates, Tool Execution y Evidence-first.

No repitas la auditoría general de Gentle-AI.

## 2. Objetivo

Implementar el primer incremento funcional de descubrimiento, resolución y ejecución controlada de herramientas nativas.

Queremos demostrar un ciclo completo:

Task → Capability Request → Provider Resolution → Scope → Permission Policy → Human Approval → Final Validation → Tool Adapter → Native Tool → Structured Result → Evidence.

La resolución preliminar identifica el proveedor que se presentará al operador. La aprobación debe vincularse al proveedor concreto y a los límites de la operación. Revalida ambos antes de ejecutar.

No construyas un Execution Broker, Docker Toolbox, runtime LLM ni cliente agentic propio.

## 3. Capability Catalog

Implementa un catálogo mínimo de capabilities independiente del host y la distribución.

Cada capability debe poder representar:

- Identidad.
- Descripción.
- Operaciones soportadas.
- Proveedores compatibles.
- Requisitos.
- Restricciones.
- Permisos.
- Requisitos de aprobación.
- Estado de implementación.

Distingue claramente:

- Detectada.
- Compatible.
- No compatible.
- No instalada.
- Adapter pending.
- Disponible para ejecución controlada.
- No verificada.

Detectar un binario no significa que Adam-AI tenga una integración funcional con él.

No construyas un catálogo excesivo ni anuncies capabilities futuras como operativas.

## 4. Native Tool Discovery

Implementa detección local de herramientas sin instalaciones automáticas.

Reutiliza los mecanismos genéricos de detección y plataforma existentes.

Evalúa como catálogo inicial reducido:

- curl.
- Nmap.
- WhatWeb.
- Nuclei.
- TestSSL.
- NetExec.

Verifica los nombres reales de los ejecutables, mecanismos de identificación de versiones y compatibilidad mediante documentación oficial y pruebas controladas.

No inventes comandos ni flags.

Diferencia detección pasiva de ejecución de un comando de versión. No ejecutes automáticamente binarios desconocidos o no confiables encontrados en PATH.

No accedas a objetivos durante el descubrimiento.

No instales ni actualices estas herramientas en mi sistema.

## 5. Capability Resolver

Implementa un resolver determinista que considere:

- Capability solicitada.
- Proveedor implementado.
- Disponibilidad.
- Compatibilidad.
- Host.
- Distribución.
- Restricciones.
- Permisos.
- Scope.
- Límites y requisitos de aprobación.

Si no existe un proveedor válido, informa del impedimento.

No hagas fallback silencioso a una herramienta distinta de la aprobada.

La selección del modelo de IA no debe modificar la selección autorizada del proveedor ni sus permisos.

## 6. Primer Native Tool Adapter

Implementa únicamente una primera integración operativa con curl para obtener información de una respuesta HTTP sintética.

El objetivo de aceptación es un servicio HTTP local creado exclusivamente para las pruebas, dentro de un entorno aislado y sin acceso a redes externas.

No habilites consultas contra objetivos reales.

Utiliza solicitudes estructuradas y argumentos construidos por el adaptador.

No aceptes comandos libres, opciones arbitrarias ni fragmentos de shell proporcionados por un agente.

Verifica y limita:

- Identidad del ejecutable.
- Destino autorizado.
- Método permitido.
- Redirecciones.
- Proxies y configuración heredada.
- Tiempo máximo.
- Tamaño máximo de salida.
- Cancelación.
- Código de salida.
- Errores.
- Terminación del proceso.

La primera integración no debe realizar explotación, autenticación, escaneos ni descubrimiento activo de terceros.

Si curl no está disponible o su comportamiento no puede verificarse, informa del impedimento. No lo instales sin autorización.

## 7. Scope, Permissions y Approval Gates

Reutiliza U4 y U5.

Antes de ejecutar, comprueba:

- Engagement autorizado y vigente.
- Target.
- Método.
- Exclusiones.
- Restricciones.
- Task.
- Identidad y rol solicitante.
- Capability.
- Proveedor.
- Parámetros y límites.
- Aprobación humana aplicable.

Una decisión positiva de Scope no basta para ejecutar.

No reutilices las aprobaciones de instalación o entrega de evidencia como permisos de ejecución.

Si cambia algún elemento material, invalida la aprobación.

Vincula cada autorización de ejecución a una solicitud concreta y evita su reutilización.

Una solicitud cancelada, denegada, expirada o inválida debe producir cero ejecuciones de la herramienta.

No repitas automáticamente una operación cuyo resultado sea incierto.

## 8. Evidence-first

Reutiliza el almacén de U6.

Conserva los resultados originales de la herramienta junto con metadatos registrados por el adaptador:

- Engagement.
- Task.
- Capability.
- Proveedor.
- Versión comprobada.
- Target.
- Inicio y finalización.
- Código de salida.
- Estado.
- Límites aplicados.
- SHA-256.
-

L2 · Continuación del propietario:

Efectivamente, el mensaje anterior quedó truncado al copiarlo. SHA-256 no era el último requisito.

Conserva las instrucciones anteriores y complétalas con lo siguiente.

## 8. Evidence-first (continuación)

Además de SHA-256, registra:

- Procedencia.

Diferencia una ejecución exitosa de una captura incompleta, truncada, fallida o no verificable.

Produce un resultado estructurado mínimo.

No interpretes automáticamente la salida como una vulnerabilidad.

No generes Findings validados.

No copies artefactos originales a Engram.

Si necesitas ampliar el modelo de Evidence, conserva compatibilidad con los registros existentes.

## 9. Integración con Adam-Orchestrator

Conserva Adam-Orchestrator como único agente principal propio de Adam-AI.

Los proveedores y adaptadores son componentes internos, no nuevos agentes seleccionables por el usuario.

Investiga el mecanismo nativo mínimo y soportado para solicitar una capability desde OpenCode.

No concedas acceso general a shell.

No introduzcas un servidor MCP propio sin justificar previamente su necesidad.

Si la integración segura desde el agente todavía no es viable, demuestra el ciclo mediante el laboratorio controlado por el operador y declara explícitamente esa limitación.

No presentes una prueba manual como ejecución autónoma del agente.

No invoques modelos reales ni utilices mis credenciales.

## 10. UX

Conserva la experiencia corregida de U7:

- Instalación automática de Core.
- Adam-Orchestrator como perfil principal.
- Modelos configurables por fase.
- Skills y componentes internos transparentes.

Integra el estado de herramientas dentro de Diagnostics o Manage installation.

No añadas un asistente obligatorio de selección individual de herramientas.

Antes de una ejecución, muestra únicamente la información material necesaria para aprobarla.

Mantén los detalles técnicos bajo demanda.

## 11. Política de instalación

Respeta Native-first.

Primero detectar y reutilizar.

No ejecutes sudo.

No instales herramientas automáticamente.

No descargues binarios ni dependencias sin autorización.

Las instalaciones user-local futuras deben ser verificables, previewables, reversibles y aprobadas.

No construyas todavía un gestor de paquetes.

## 12. Pruebas obligatorias

Demuestra como mínimo:

- Descubrimiento de herramientas.
- Herramienta ausente.
- Versión no compatible.
- Capability sin proveedor.
- Resolución determinista.
- Cambio del proveedor después de aprobar.
- Solicitud fuera de Scope.
- Target excluido.
- Permisos insuficientes.
- Aprobación ausente, cancelada, expirada o reutilizada.
- Cero ejecuciones ante rechazo.
- Rechazo de parámetros arbitrarios.
- Ausencia de invocación mediante shell.
- Bloqueo de redirecciones fuera del destino aprobado.
- Límites de tiempo y salida.
- Fallos del proceso.
- Captura y verificación de Evidence.
- Preservación de Engagements y Engram.
- Compatibilidad con U1–U7.

Utiliza exclusivamente datos sintéticos, namespaces y almacenamiento aislado.

La primera integración con curl debe permanecer limitada al servicio HTTP local creado para el laboratorio, sin acceso a redes externas.

No contactes sistemas reales.

## 13. Revisión

Clasifica U8 como riesgo alto por introducir ejecución de procesos nativos.

Realiza las revisiones correspondientes de seguridad, arquitectura, fiabilidad y resiliencia.

Utiliza RDD cuando sea viable.

Ante un bloqueo documentado, no reduzcas el riesgo ni dividas artificialmente el candidato para obtener un recibo.

Conserva manifiestos, resultados y evidencias en almacenamiento local no efímero.

## 14. Entregables

Presenta:

1. Arquitectura implementada.
2. Capability Catalog.
3. Herramientas detectadas y compatibilidad comprobada.
4. Capability Resolver.
5. Primer Native Tool Adapter.
6. Ciclo completo de autorización y ejecución.
7. Evidencia de cero ejecuciones ante rechazo.
8. Resultado original y estructurado.
9. Integración con Evidence.
10. Estado real de integración con OpenCode.
11. Capturas de la interfaz.
12. Resultados de pruebas.
13. Comando único para probar U8.
14. ADR breve.
15. Identidad del candidato, revisión y estado de Git.
16. Riesgos residuales.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

## Restricciones finales

No modifiques adam-ai.md sin autorización independiente.

No actualices Charm ni colorprofile.

No introduzcas dependencias innecesarias.

No implementes un Execution Broker.

No habilites explotación ni operaciones ofensivas autónomas.

No implementes U9.

No hagas staging, commits, push, PR, merge ni publicaciones.

Evita abstracciones prematuras, mega archivos y sobreingeniería.

Prioriza una integración pequeña, funcional y observable sobre un catálogo extenso sin capacidades reales.

Comunícate siempre en español.

Con esta continuación tienes todas las instrucciones de U8. La implementación local está autorizada dentro del alcance establecido.

Comienza U8.

FIN DE LAS INSTRUCCIONES.

L3 · Base limpia, maestro verificado. Sin índice CodeGraph; mapeo de solo lectura. `curl` del paquete del sistema se identificó en un namespace sin interfaces externas. Ninguna de las otras cinco herramientas se ejecutó.

L4 · RED: faltaban Discover, revisión, adaptador y publicación. GREEN: catálogo pasivo, rechazo y flujo real en namespace. La prueba de extremo a extremo detectó un directorio de prueba sin permisos privados; se corrigió el harness, no la guarda. `strace` registró cero execve adicionales en ocho rechazos y un execve directo del descriptor de curl en el positivo. PTY real: presentación, detalles y cancelación; la prueba positiva no equivale a una aprobación humana.

L5 · Archivo persistente: `.git/adam-ai-evidence/u8/candidato.MWxiFqZb/`. Fuente primaria: registros `artifact` de U6. La ficha no contiene sus bytes. No se modificó el maestro.

L6 · Verificación independiente del primer candidato: la presencia por sí sola no mostraba compatibilidad ni disponibilidad, y Ctrl-C dejaba el binario temporal. Se corrigieron ambas observaciones. Antes de iniciar una lectura se registra la decisión y se enlaza con el resultado; si este falta, el estado no es verificable y no se reintenta. Se incorporaron sondas del verificador y se rechazó el token con espacios adicionales. La prueba PTY de Ctrl-C terminó con código 130, sin directorios de compilación nuevos. El archivo de la revisión completa corregida es `.git/adam-ai-evidence/u8/revision2.H0PUM18I/`. La aceptación del propietario y el recibo RDD no se presumen.
