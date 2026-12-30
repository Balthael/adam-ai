# ADR 0012 · Los escáneres se ejecutan en la terminal de OpenCode, y el plugin revisa cada comando

**Estado: candidato local de v0.1.6-preview.11.** El operador eligió este diseño. Falta probarlo en Kali con herramientas y un modelo reales.

## Problema

Sin escáneres, Adam no podía buscar directorios, subdominios, puertos ni fallos de TLS. La guía decía «Adam has no scanner or shell» y el ADR 0008 descartó dar acceso a un shell. Pero OpenCode ya tiene una terminal: Adam no la usaba solo porque su definición se la negaba.

## Decisiones

| Decisión | Qué resuelve y qué se descarta |
|---|---|
| Usar la herramienta `shell` de OpenCode | `adam-ai.md` §11 y §13 aceptan herramientas nativas de Linux y capacidades del Host. Se descarta un servidor de herramientas propio: más código para menos alcance. |
| La definición pide permiso para todo comando y prohíbe `sudo` | Sin el plugin o sin una evaluación aprobada, cada comando pregunta, también tras **Allow always**: OpenCode guardaría `timeout *` y abriría la terminal entera. `sudo` se prohíbe solo al principio del comando; en otra posición pregunta. |
| El plugin aprueba solo formas conocidas | Un único comando sencillo, una de ocho herramientas, opciones de una lista, host aprobado, tiempo y velocidad. Lo que no se entiende, pregunta. Se descarta una lista de opciones prohibidas: olvidaría alguna. |
| Un límite que falta vuelve a Adam, no al operador | Reduce avisos inútiles. Un host, una herramienta o una opción desconocidos sí preguntan. |
| 50 peticiones por segundo y 100 000 en total | Permiten una búsqueda de directorios normal y se ven en el aviso inicial. Se reserva el máximo de cada escaneo y se devuelve lo que no pudo enviar si termina antes, salvo en segundo plano. nmap tiene su propio límite de 300 paquetes por segundo. |
| Solo listas de descubrimiento de contenido | Una lista de contraseñas, usuarios o hecha por Adam pregunta: adivinar credenciales o identificadores ajenos no es descubrir contenido. Por eso también pregunta una lista para el valor de un parámetro, se llame como se llame. |
| nuclei sin `dos`, `intrusive`, `default-login`, `bruteforce` ni `fuzz`, y sin servidor externo | Son las plantillas que dañan, adivinan contraseñas o usan Interactsh, que pregunta aparte. |
| Una skill, `adam-scan-tools`, con las formas exactas | Una prueba comprueba que cada forma que enseña es una de las que se aprueban solas. |

Supera, para el agente de producto, el descarte de acceso a shell del ADR 0008. El laboratorio U8 no cambia.

## Límites

- **La terminal usa la cuenta del operador.** Un comando que el operador aprueba puede leer o cambiar sus archivos.
- **Se revisa lo que se escribe, no lo que hace la herramienta.** Una configuración propia de `ffuf`, `nuclei` o `nmap` en el equipo puede añadir opciones. feroxbuster no se aprueba solo si la carpeta trae su `ferox-config.toml`, ni nuclei, httpx o subfinder si un valor coincide con el nombre de un archivo de la carpeta, ni whatweb si trae archivos Ruby, porque los cargaría.
- **Una plantilla de nuclei puede leer un archivo del sistema o ejecutar un comando inofensivo** para demostrar un fallo. Si el encargo no lo permite, rechaza ese comando o excluye nuclei.
- **La velocidad es por comando.** Dos escáneres a la vez suman la suya; el aviso lo dice y la skill pide usar uno. whatweb y testssl no tienen opción de velocidad y no cuentan para el total; subfinder consulta fuentes públicas.
- **Las rutas excluidas** impiden que nuclei, feroxbuster, `whatweb -a 3` y los scripts de nmap se aprueben solos, porque eligen sus propias rutas. ffuf se aprueba solo si la lista no las contiene.
- **`/adam-revoke` no detiene un escáner que ya corre**: termina en su límite de tiempo o cuando el operador lo para en OpenCode.
- **Otro plugin de OpenCode** podría cambiar un comando después de la revisión. Si el permiso trae otro texto, pregunta; si lo cambia más tarde, Adam no lo ve.
- Las comprobaciones se hicieron con programas falsos que no envían tráfico.
