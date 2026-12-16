# U9 · Aceptación de Linux por requisitos
Base `bootstrap/adam-ai` en `3e67bf82e8da2692c9b49731f862184ee5a2d678`. Trabajo local sin staging, ramas ni commits; sin cambios al maestro.
Comprobaciones: Go offline, PTY y almacenes de laboratorio en Ubuntu; Kali requiere resultados del propietario. No se prevé una entrega publicada ni se presupone un cambio de código.

## Specs

- S1. «Lee adam-ai.md, AGENTS.md y los ADR vigentes.» Verificar la identidad y el estado de §1 de L1.
- S2. «Mantén un único producto, un único configurador y un único Core portable.» Requisitos y límites completos en §§2–6 de L1; inventario pasivo, no instalar.
- S3. «Comprueba en Ubuntu y Kali reales, utilizando entornos aislados:» Criterios individuales y distinciones de §§7–8 de L1. No atribuir pruebas entre plataformas.
- S4. «Prepara un procedimiento reproducible para trasladar el commit exacto de U8, o el candidato de compatibilidad resultante, a mi máquina Kali sin publicar el repositorio.» Sin conexión al destino.
- S5. «No modifiques todavía el documento maestro. Presenta el diff para mi aprobación.» Secciones indicadas en §9 de L1.
- S6. «Si encuentras incompatibilidades, documenta su reproducción y aplica exclusivamente las correcciones necesarias.» Regresión, evidencia, revisión y entregables según §§10–11 y restricciones de L1.
- S7. Retirada y balance final conforme a la última autorización del propietario, reproducida al final del registro. Solo datos sintéticos y fuera del perfil conservado.

## Tasks

- T1 · S1/S2 · verificado · inline y mapa de las capas: base limpia, identidad, inventario, maestro y ADR contrastados · sin commit.
- T2 · S3/S6 · verificado en Ubuntu dentro del alcance ensayado · build, suite, cancelación, fixtures y PTY con host aislado; la aprobación usada por el PTY fue simulada · sin commit.
- T3 · S4/S5 · verificado localmente · pack con solo un commit validado con fsck, instrucciones y diff del maestro comprobado sin aplicar · sin commit.
- T4 · S2/S3/S6 · Kali con Engram suministrado: Core y roles de laboratorio verificados, copia de evidencia íntegra y referencia recuperada. La retirada del candidato de proyecto se acredita por separado en T5; permanecen los límites de plataforma e integración · sin commit.
- T5 · S7 · inline · verificado: retirada del candidato de proyecto en Kali 2026.3 amd64 desechable. Se preservaron los datos, la configuración y la credencial ficticia; informe final y propuesta de commit, sin cambios de producto ni commit.

## Log

L1 · Solicitud original:

# ADAM-AI — U9: LINUX MULTI-DISTRIBUTION COMPATIBILITY & ACCEPTANCE

U8 queda formalmente cerrada mediante el commit:

3e67bf82e8da2692c9b49731f862184ee5a2d678

Autorizo iniciar U9 dentro del siguiente alcance.

## 1. Contexto obligatorio

Lee adam-ai.md, AGENTS.md y los ADR vigentes.

Verifica:

- Rama bootstrap/adam-ai.
- HEAD correspondiente al cierre de U8.
- Índice y working tree limpios.
- SHA-256 del maestro: 52ed19b7de533f11f912d49c1f97d74de50284596f17a611f0aaa8ecb67fff79.

## 2. Objetivo del producto

Adam-AI debe poder instalarse en cualquier distribución Linux que satisfaga sus requisitos técnicos, independientemente de si está especializada en pentesting o es de propósito general.

Kali Linux es una plataforma de referencia, no una dependencia del producto.

Contempla:

- Ubuntu.
- Kali Linux.
- Debian.
- Parrot OS.
- Arch Linux.
- BlackArch.
- Fedora.
- Otras distribuciones Linux compatibles.

No es necesario certificar todas durante U9.

Ubuntu y Kali serán las plataformas de aceptación de esta unidad. Arch conservará su aceptación posterior.

## 3. Arquitectura multidistribución

Mantén un único producto, un único configurador y un único Core portable.

Separa adecuadamente:

- Linux Common Layer.
- Distribution Detection.
- Distribution Adapters, cuando sean necesarios.
- Host Adapters.
- Native Tool Adapters.

No introduzcas lógica específica de una distribución o gestor de paquetes dentro del Core.

Reutiliza la infraestructura existente de Gentle-AI cuando corresponda.

No construyas adaptadores individuales si los mecanismos comunes de Linux son suficientes.

Una distribución desconocida no debe bloquear automáticamente el producto. Comprueba sus requisitos reales y permite las funcionalidades genéricas compatibles.

Las operaciones no soportadas deben permanecer deshabilitadas y mostrar un diagnóstico comprensible.

## 4. Detección automática

Comprueba:

- Distribución y versión.
- Arquitectura.
- Gestor de paquetes disponible.
- PATH.
- Permisos.
- Dependencias.
- OpenCode.
- Engram.
- Herramientas nativas instaladas.

Distingue detección, compatibilidad, integración mediante adaptadores y aceptación verificada.

Detectar Nmap, NetExec o Nuclei no significa que sus adaptadores estén implementados.

No obligues al usuario a seleccionar manualmente su distribución.

## 5. Experiencia de instalación

Conserva la experiencia aprobada en U7:

- Adam-Orchestrator como único agente principal propio.
- Modelo común y modelos configurables por fase.
- Agentes internos privados.
- Instalación automática de Core.
- Skills y componentes internos transparentes.
- Engram.
- Installation Plan.
- Human Approval.
- Backup, Verify, Remove y Rollback.

El usuario debe tener prácticamente la misma experiencia independientemente de la distribución.

No introduzcas asistentes obligatorios de configuración individual de herramientas, agentes o skills.

## 6. Política de instalación

Respeta Native-first.

Detecta y reutiliza antes de instalar.

No ejecutes sudo.

No instales ni actualices paquetes del sistema automáticamente.

Si falta una dependencia, explica su necesidad y proporciona el método oficial o soportado para que el operador pueda instalarla.

Distingue requisitos de compilación, ejecución y pruebas.

No conviertas Adam-AI en un gestor de paquetes.

No utilices Docker, Toolbox ni Execution Broker.

## 7. Preparación de la aceptación

Primero comprueba el entorno Ubuntu actual.

Prepara un procedimiento reproducible para trasladar el commit exacto de U8, o el candidato de compatibilidad resultante, a mi máquina Kali sin publicar el repositorio.

No asumas acceso a mi máquina Kali.

No inventes direcciones IP, rutas ni credenciales.

Si necesitas que ejecute un comando en Kali, proporciónamelo y espera mi resultado antes de declarar realizada esa comprobación.

No hagas operaciones sobre repositorios remotos.

## 8. Aceptación funcional

Comprueba en Ubuntu y Kali reales, utilizando entornos aislados:

- Compilación y ejecución de Adam-AI.
- TUI y navegación.
- Detección automática de distribución.
- Instalación automática de Core.
- Configuración de modelos por fases.
- Descubrimiento de Adam-Orchestrator.
- Aislamiento de Analyst y Reviewer.
- Engagements.
- Scope y Rules of Engagement.
- Permissions y Approval Gates.
- Evidence.
- Engram.
- Detección y resolución de capabilities.
- Ejecución controlada de curl mediante el laboratorio sintético de U8.
- Aprobación humana y cancelación.
- Verificación de Evidence.
- Retirada de Core preservando recursos ajenos y datos.

Comprueba también el comportamiento seguro ante distribuciones desconocidas.

No declares una distribución oficialmente soportada sin pruebas reales suficientes.

## 9. Documento maestro

Revisa especialmente las secciones 9, 10, 11, 12 y 43 de adam-ai.md.

Presenta el diff mínimo necesario para formalizar:

- Compatibilidad multidistribución Linux.
- Ubuntu y Kali como plataformas iniciales de aceptación.
- Arch como plataforma posterior.
- Compatibilidad genérica condicionada a requisitos técnicos.
- Un único instalador independiente de la distribución.

No modifiques todavía el documento maestro. Presenta el diff para mi aprobación.

## 10. Pruebas y revisión

U9 es una unidad de aceptación y compatibilidad, no una ampliación funcional.

Si encuentras incompatibilidades, documenta su reproducción y aplica exclusivamente las correcciones necesarias.

No generes cambios artificiales para justificar otro commit.

Ejecuta las regresiones relevantes de U1–U8.

Si modificas código, revisa el candidato conforme a su riesgo y conserva las evidencias en almacenamiento local no efímero.

No atribuyas la aprobación de U8 a un árbol diferente.

## 11. Entregables

Presenta:

1. Estado inicial del repositorio.
2. Arquitectura actual de compatibilidad Linux.
3. Requisitos de compilación y ejecución.
4. Inventario real de herramientas.
5. Resultados de aceptación en Ubuntu.
6. Procedimiento de transferencia a Kali.
7. Resultados de aceptación en Kali cuando se hayan comprobado.
8. Matriz de compatibilidad multidistribución.
9. Defectos encontrados y correcciones necesarias.
10. Capturas reales.
11. Resultados de pruebas.
12. Diff propuesto del maestro.
13. Estado de Git y revisión.
14. Riesgos residuales.

Distingue HECHO CONFIRMADO, HIPÓTESIS, PROPUESTA DE DISEÑO y NO VERIFICADO.

## Restricciones

No modifiques mi instalación real de OpenCode, Engram, credenciales, VPN o herramientas.

No invoques modelos reales.

No ejecutes herramientas contra objetivos reales.

No implementes nuevos adaptadores ofensivos.

No habilites ejecución autónoma.

No actualices Charm ni colorprofile.

No introduzcas dependencias innecesarias.

No hagas staging, commits, push, PR, merge ni publicaciones.

No implementes U10.

Evita sobreingeniería y auditorías generales innecesarias.

Comienza U9 verificando el repositorio, el entorno Ubuntu y los requisitos reales de compatibilidad multidistribución.

Comunícate siempre en español.

FIN DE LAS INSTRUCCIONES.

L2 · Archivo local: `.git/adam-ai-evidence/u9/base-ubuntu.bLUoK187/`. Ubuntu 26.04.1 LTS amd64: 11 paquetes, 174 pruebas principales y 520 subpruebas, sin fallos ni omisiones. Cancelación en PTY sin Evidence nueva; positiva humana de U8 vinculada al mismo árbol, no repetida. Dos fixtures desconocidas permitieron preview sin ejecutables en PATH. El paquete de traslado no contiene el historial ni la evidencia privada. §9 y §43 del maestro aún reflejan Kali y Arch; solo se preparó un diff.

L3 · El recorrido gráfico U7 con el ELF de U8 y OpenCode aislado terminó con rc 0 en el primer intento. Se cotejaron el registro y nueve PNG. El modelo común y la excepción por fase se eligieron de un catálogo de prueba; no hubo inferencia. Tras la retirada quedaron intactos los controles ajenos y la referencia Engram. Las capturas 07 y 08 son iguales; la diferenciación de roles procede de las comprobaciones del recorrido. Kali espera el preflight del propietario.

L4 · El propietario aceptó Ubuntu como evidencia parcial y comunicó el preflight real de Kali 2026.3 amd64, con los cinco hashes correctos. La falta de Go y caché bloquea la compilación U8 tal como está, no la ejecución de un ELF compatible. Se reconstruyó el ELF con el mismo hash del PTY de Ubuntu y se preparó una sonda de vista previa en un namespace sin red externa; solo se ha ejecutado en Ubuntu. `curl` de Kali sigue sin cualificar. Resultados y paquete de prueba en `kali-runtime.86lM3wOL/referencia/` dentro del archivo de U9.

L5 · Kali real, salida aportada por el propietario: tres hashes OK, namespace independiente con solo `lo`, Adam dev, Linux/amd64 y distribución `kali`, `rc=0`. El original de esta única ejecución quedó en `/tmp/adam-u9-kali.suPavS72/preview.1JgwFOKa/resultado.txt`. El PATH aislado no incluía el OpenCode del usuario. Siguiente paso: menú interactivo del mismo ELF, sin recompilar ni montar configuraciones del operador.

L6 · El propietario comunicó tres verificaciones OK, la carpeta privada `/home/kali/adam-u9-kali.SpyrP4ty` y `TUI rc=0`. Esta salida acredita la terminación, no la pantalla visitada ni las teclas utilizadas. Falta la evidencia de navegación en Kali.

L7 · El propietario aportó la pantalla de Environment check como texto: `OS: Linux`, `Architecture: amd64`, `Distribution: kali`, `OpenCode: not found in PATH`. Esto acredita el acceso a esa pantalla, no la pulsación concreta para volver, la instalación de Core ni la ausencia de OpenCode en el host. No se solicita repetir la navegación.

L8 · El OpenCode de Kali coincide por SHA-256 con el del recorrido U7 en Ubuntu. Engram no resultó legible y ejecutable en las tres rutas del lanzador. En el control Ubuntu, al montar solo el ejecutable OpenCode en `/host/opencode`, `--version` indicó `opencode v2.4.3` y `adam preview` lo encontró en `PATH`. Pendiente el mismo control en Kali; no requiere Engram.

L9 · Salida aportada desde Kali: ambos hashes OK, `opencode v2.4.3`, `distribución: kali`, `OpenCode: ejecutable encontrado en PATH; no se ha ejecutado.` y `rc=0`. La orden de versión ejecutó OpenCode; la vista previa de Adam lo detectó de forma pasiva. No se probó la carga de Core, la memoria ni una sesión de modelo. El siguiente paso es materializar U8 y abrir el plan agrupado sin aprobarlo.

L10 · En Kali el operador mostró el destino de laboratorio `/tmp/adam-u7/workspace`, `Common model: Host default` y cero excepciones. Al revisar: `Core plan unavailable`, `required lab dependency unavailable: isolated Engram executable`, `No approval is pending.` Corrige la previsión anterior: `coreSetup` comprueba `/engram` antes de `PreviewCore`, no solo antes de aplicar. La ausencia en el PATH de la TUI no diagnostica el verificador privado de OpenCode. No se ha acreditado el plan, la instalación ni la aceptación completa.

L11 · Kali, verificación previa a instalación: el host detectó el control positivo, no Adam-Orchestrator; Analyst y Reviewer estaban ausentes localmente, no se cargaron. Se preparó una prueba independiente con el ELF real de Engram montado desde un directorio privado. Control en Ubuntu: el ELF de Adam sin modificar abrió Installation Plan y salió sin aprobación. No acredita descubrimiento automático de Engram ni instalación en Kali.

L12 · Kali: el operador aportó `Installation Plan` para `/tmp/adam-u7/workspace` con el Engram suministrado al laboratorio. El plan muestra `Host default`, Adam-Orchestrator compartido, Analyst y Reviewer privados, cuatro skills y memoria solo para referencias. Es evidencia de preparación del plan, no de aprobación, escritura, funcionamiento de memoria, descubrimiento posterior ni rollback. La salida `[Enter] Install` pertenece a la pantalla previa a la confirmación.

L13 · El operador aportó la pantalla `Cancelled` / `Nothing changed.` en Kali. La TUI confirmó la cancelación del plan; esa ruta no llama a la aplicación. No se hizo un cotejo independiente del sistema de archivos ni se recibió evidencia de una instalación aprobada.

L14 · Kali, pantallas del operador: `Installation complete` con archivos requeridos verificados; en una comprobación separada el host aislado descubrió a Adam-Orchestrator como principal y denegó los permisos consultados. Analyst y Reviewer pasaron de ausentes a verificados como privados/locales, sin cargarse en esa proyección. `host default (not resolved)` no identifica un modelo concreto; `Inference: not tested.` No acredita todavía lectura de referencias Engram ni retirada preservando datos.

L15 · En el engagement de demostración guardado como borrador, el operador mostró la copia verificada de `sample.txt` (52 bytes), el estado inicial sin referencia y `Reference recovered and matched to the verified local copy.` Queda acreditado el recorrido sintético Evidence/Engram en Kali antes de la retirada. El propietario señaló: «no quiero que el usuario final tenga todas estas opciones sin saber para que». Es un criterio de experiencia, no autorización para rediseñar la TUI.

L16 · Autorización del propietario:

Acepto la corrección de Engagement Intake y los
resultados de Bruma.

Autorizo la última prueba de retirada de Adam-AI
en una copia sintética y desechable de Kali.

Verifica que la desinstalación:

- Retire exclusivamente los componentes gestionados
  por Adam-AI.
- Preserve las configuraciones ajenas de OpenCode.
- Preserve engagements, evidencias, informes y memoria
  existentes.
- No elimine ni modifique la autenticación de OpenCode.
- No requiera sudo.

No utilices ni modifiques el entorno autenticado
persistente que estamos conservando.

No repitas Cedar ni Bruma.

Una vez completada la prueba, presenta el informe
final de U9, incluyendo limitaciones, estado de RDD,
inventario de cambios y propuesta de commit.

Distingue la aceptación del configurador de las
capacidades operativas todavía no verificadas.

No amplíes el alcance de U9, no hagas commits
y no inicies U10 hasta mi autorización.

L17 · T5: usuario 1000 sin capacidades efectivas ni elevación, espacio de usuario oficial Kali 2026.3 amd64 sobre kernel Ubuntu, sin red externa. Una retirada aprobada en PTY del candidato `c223b1e2…`: se retiraron exactamente 10 definiciones, 14 archivos de estado y 6 directorios propios vacíos. Las 42.780 entradas restantes conservaron sus atributos comparados. La conexión sintética de OpenCode y la observación nativa de Engram se reconocieron después. Un fallo de secuenciación del arnés en la primera preparación ocurrió antes de la retirada. Evidencia privada e informe: `/home/balthael/adam-u9-retirada.CDawfwy3/Informe-final-U9.md`. RDD global activado, sin recibo integral del candidato actual. Sin staging, commit, publicación ni U10.
