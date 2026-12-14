# U8: una lectura HTTP del operador, no un ejecutor de comandos

**Estado: propuesta implementada localmente, pendiente de aceptación.** Para probarla, desde una terminal ejecute `sh scripts/adam-u8-lab.sh`. No admite argumentos. La pantalla muestra el destino, proveedor, versión, método, límites y persistencia antes de pedir la confirmación de esa solicitud; `DETALLES` muestra la identidad del binario. Cualquier otra respuesta, el cierre de la entrada o la expiración cancelan la lectura. No es necesario disponer de OpenCode ni seleccionar herramientas.

## Decisión

El catálogo es portable y pasivo. **Manage installation → `t`** consulta `system.DetectTools` sin ejecutar programas. «No instalada en PATH» no descarta una instalación en otra ruta. Solo `fixture.http.read` tiene adaptador; identificar las demás herramientas no permite usarlas.

| Proveedor | Ejecutables consultados | Identificación documentada (no se lanza al descubrir) |
|---|---|---|
| [curl](https://curl.se/docs/manpage.html) | `curl` | `--version`; se cualificó en aislamiento la compilación Ubuntu amd64 8.18.0 con HTTP y UnixSockets. |
| [Nmap](https://nmap.org/book/man-misc-options.html) | `nmap` | `--version` |
| [WhatWeb](https://github.com/urbanadventurer/WhatWeb/blob/master/whatweb) | `whatweb` | `--version` |
| [Nuclei](https://github.com/projectdiscovery/nuclei) | `nuclei` | `-version` |
| [testssl.sh](https://github.com/testssl/testssl.sh/blob/3.2/doc/testssl.1.md) | `testssl.sh`, `testssl` (nombre alternativo de distribución) | `--version` muestra el banner y datos del OpenSSL detectado. |
| [NetExec](https://github.com/Pennyw0rth/NetExec/blob/main/pyproject.toml) | `nxc`, `netexec`, `NetExec` | [`--version`](https://github.com/Pennyw0rth/NetExec/blob/main/nxc/cli.py) |

Los cinco últimos están en **Adapter pending**, sin compatibilidad funcional acreditada. En el laboratorio, una plataforma distinta o una compilación desconocida son impedimentos, nunca motivos para usar un sustituto. La versión acreditada de curl se vincula al SHA-256 de sus bytes, no a su nombre. Una actualización bloquea la lectura hasta cualificar de nuevo el binario; no se instala nada.

## Por qué este recorrido

1. El operador inicia un entorno nuevo sin red exterior, configuración de usuario, modelos ni credenciales. El laboratorio crea un engagement, una Task y un servicio HTTP **sintéticos**. `fixture.invalid` es la identidad lógica en Scope y en la cabecera HTTP: su transporte es un socket Unix privado creado por el laboratorio. No hay DNS ni campo de URL.
2. La resolución de la operación fija exige una plataforma y unos bytes cualificados. `core.Evaluate` comprueba el engagement real del laboratorio. La política es una única tupla (identidad y rol del operador local, Task, capability, proveedor, método, destino y límites), no un permiso heredado de U7. La selección de modelo no es una entrada. Se reutiliza la huella de revisión de U5 sobre la solicitud y el engagement completo; no sus aprobaciones.
3. Al confirmar en la terminal se relee el engagement, se comprueba nuevamente la identidad del ejecutable y se consume la revisión antes de `Start`. El proceso ejecuta el descriptor verificado, sin shell y con entorno explícito. [`--disable` primero](https://github.com/curl/curl/blob/master/docs/cmdline-opts/disable.md) evita `.curlrc`; no hay proxy, seguimiento de redirecciones ni reintentos. El adaptador limita ambos canales y espera la terminación del proceso. Un fallo posterior a `Start` no implica «no ejecutado».
4. El adaptador conserva ambos flujos por separado, incluso vacíos; la salida contiene cabeceras y cuerpo. Tres importaciones verificadas en U6 guardan stdout, stderr y el recibo estructurado con sus identificadores y sumas. No se altera `metadata.json` v1 ni se atribuyen observaciones a un operador ficticio: el recibo es un artefacto vinculado con los datos medidos. Una publicación parcial o no verificable detiene el recorrido, conservando los archivos para inspección. No hay Findings ni entrega a Engram. No hay atomicidad entre las tres publicaciones.

## Alternativa descartada y límites

El [plugin de servidor de OpenCode](https://opencode.ai/docs/build/plugins/server) puede presentar operaciones estructuradas; su comprobación de permisos puede resolverse mediante reglas o aprobaciones guardadas. Eso **no acredita** la aprobación específica de U8. No se proporciona plugin ejecutable, acceso a shell, actor nuevo ni servidor MCP. La prueba es del operador; no demuestra invocación por el agente ni autenticación de una persona detrás de una terminal.

Antes de iniciar el proceso, U8 guarda en Evidence la decisión, su hora y la huella de la solicitud. El recibo final enlaza esa decisión. Si una señal o una caída impiden publicar el recibo, la decisión **no acredita que el proceso se inició ni que terminó**: el resultado queda no verificable y no debe reintentarse automáticamente. Los filtros de autorización se aplican de nuevo después de guardar la decisión.

El diagnóstico solo lee y compara bytes cuando la ruta detectada corresponde al `curl` de sistema. Distingue compilación compatible, no compatible y no verificada. Fuera del laboratorio, compatibilidad no significa disponibilidad para ejecutar; solo el laboratorio aislado presenta la solicitud disponible para aprobación. No se ejecutan comandos de versión durante ese diagnóstico.

El directorio `lectura.*` indicado al comenzar queda en el almacenamiento local del repositorio, fuera del índice. Las rutas absolutas de Evidence v1 se verifican dentro de su montaje `/tmp/adam-u8`. Solo se conserva la parte acotada de una salida truncada, identificada como tal. La confianza incluye el kernel, el montaje de `/usr`, sus bibliotecas y el propietario local; no se protege frente a un administrador hostil. No se depende de un servicio externo, ni existe una API general de ejecución.
