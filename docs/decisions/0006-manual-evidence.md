# ADR 0006 · La evidencia es una copia local; la memoria solo guarda su referencia

**Estado: candidato local, pendiente de aceptación.** Un operador incorpora un archivo a un engagement existente. Adam-AI no ejecutó el archivo ni la herramienta declarada. El registro no autoriza acciones, no modifica U5 y no genera hallazgos.

## Probar en el laboratorio Linux

```sh
sh scripts/adam-u6-lab.sh
```

El lanzador requiere un terminal, bubblewrap y la caché local de módulos usada por U4/U5. También admite la ruta de un binario compilado. Crea un laboratorio privado nuevo y muestra dónde queda en disco. Solo su workspace contiene el archivo de demostración `sample.txt`; nunca se monta un directorio de artefactos del operador.

1. En **Engagements**, abre un registro o crea el ejemplo sintético. En el registro, pulsa **V Evidence → I Import artifact**. Puedes editar la ruta relativa y los campos declarados; no introduzcas secretos.
2. Pulsa **R Review**. La pantalla identifica el archivo, el engagement y los datos que se registrarán. Lee las filas y confirma con **Y** o cancela con **Esc**. No se registra nada en Engram al importar.
3. Abre una evidencia de la lista. **V Verify integrity** relee la copia; **D View details** muestra la ruta gestionada, los identificadores y la huella. Un hash coincidente no valida la procedencia.
4. **M Memory status** comprueba si Engram puede recuperar una referencia coincidente. **S Register reference** es otra decisión explícita. Si la memoria no está disponible o la copia no está íntegra, no se anuncia sincronización. Listar, consultar y verificar evidencias no requieren Engram.

## Decisiones y límites

| Decisión | Qué resuelve y qué se descarta |
|---|---|
| Modelo portable, almacén Linux y TUI separados | El Core describe identidad, vínculo, datos declarados y datos medidos sin importar Charm, OpenCode ni Engram. Las operaciones de archivos quedan en el adaptador. |
| Copia privada de bytes opacos, hasta 4 MiB | Conserva el original sin interpretar ni descomprimirlo. No se usa un enlace al archivo de origen. El almacén no incluye una operación de borrado. |
| Confirmación de U4/U5 | Solo las filas entregadas al TTY cuentan para confirmar. Editar o redimensionar invalida la presentación anterior. No demuestra que la persona haya comprendido el texto. |
| Referencia, no copia en memoria | La referencia contiene un contexto sintético fijo, los identificadores y el digest. No incluye la ruta del artefacto, su contenido, los campos declarados ni aprobaciones. Engram registra por su cuenta su directorio de trabajo privado del laboratorio. La lectura de memoria no se usa para abrir un archivo. |
| CLI nativo, no MCP compartido | El laboratorio monta únicamente el ejecutable de Engram si está instalado en una ruta de distribución reconocida. No usa la sesión de OpenCode, su configuración, su base personal, sync remoto ni otro motor de memoria. |

La [documentación oficial de Engram 3.7.2](https://github.com/Gentleman-Programming/engram/blob/v3.7.2/DOCS.md) especifica un directorio de datos absoluto y `ENGRAM_NO_UPDATE_CHECK=1`. Se conserva el aislamiento de HOME/XDG y de red del lanzador incluso con esa opción. La integración genérica de Gentle-AI sirve de referencia, no de permiso para usar su almacén compartido.

El propietario del laboratorio puede editar tanto los bytes como sus metadatos. La comprobación de integridad no es una firma, una garantía de inmutabilidad ni una cadena de custodia forense. Los datos del laboratorio quedan bajo control del operador; retirar la skill U3 no es una operación de retención de evidencias.
