# U9 · Perfil persistente de evaluación en Kali
Entrega privada, fuera del producto; sin ramas, commits ni U10. Un lanzador local de evaluación y una prueba aislada, sin inferencia ni acceso remoto del asistente.

## Specs

- S1. «Quiero conservar un único entorno de evaluación persistente en Kali, de manera que las futuras actualizaciones de Adam-AI no requieran volver a autenticar OpenCode.»
- S2. «Utiliza el perfil de evaluación ya autenticado, si existe un mecanismo soportado para hacerlo.» «Separa la instalación de Adam-AI del estado de autenticación del cliente.»
- S3. «No copies ni extraigas tokens, no utilices mi perfil personal y conserva las verificaciones de integridad de cada candidato.»

## Tasks

- T1 · S1–S3 · inline · lanzador y transporte preparados en Ubuntu; raíz Cedar explícita, cliente fijo y proyecto por digest. Riesgo: ítem 2, separación del perfil.
- T2 · S1–S3 · inline · comprobaciones locales y revisión sin bloqueos; el operador comunicó apertura en Kali y aportó la respuesta de Bruma. No se inspeccionó la cuenta.

## Log

L1 · Solicitud del propietario:

La nueva revisión se abre sin modelos autenticados.

Quiero conservar un único entorno de evaluación
persistente en Kali, de manera que las futuras
actualizaciones de Adam-AI no requieran volver
a autenticar OpenCode.

Utiliza el perfil de evaluación ya autenticado,
si existe un mecanismo soportado para hacerlo.

Separa la instalación de Adam-AI del estado de
autenticación del cliente.

No copies ni extraigas tokens, no utilices mi
perfil personal y conserva las verificaciones
de integridad de cada candidato.

L2 · El lanzador anterior crea un `fixture-home` por transferencia. Se mantendrán las rutas HOME/XDG originales dentro de la raíz de evaluación elegida por el operador. La existencia y vigencia de su sesión solo pueden comprobarse dentro de Kali.

L3 · Fuentes del tag OpenCode v2.4.3: el almacén de cuentas pertenece al perfil del servidor, pero las conexiones visibles dependen de la ubicación. El lanzador usa `auth list --format json --standalone` sin red, en la ubicación original y en la candidata, y solo admite `openai` con `connection.type=credential`. No exporta cuentas ni emite etiquetas, ID o la respuesta cruda. El instalador y las comprobaciones de Adam ocultan los subdirectorios XDG de OpenCode. Se preservan el binario del cliente de Cedar y sus carpetas; el ejecutable y el proyecto nuevos quedan separados por SHA-256.

L4 · Entrega externa en `/home/balthael/adam-eval-persistente.YLCOh0hg/`. Pruebas Ubuntu: selección de perfil y cuenta, mismo HOME/XDG físico para dos proyectos, instalación real Bruma y verificación de ambos comprobantes, cuenta ausente rechazada sin login, marcador sintético invisible para Adam, integridad y receptor zsh sin red. Ejercicio de promoción y reapertura con veredicto de cuenta simulado, sin inferencia. Se conserva el tar verificado, no el perfil de la carpeta entrante. Ninguna conexión a Kali, ningún commit, U9 abierta y sin U10.

L5 · Verificación independiente de S1–S3 sin bloqueos de diseño. Se comprobaron además el rechazo de configuraciones y definiciones ajenas, el fallo cerrado ante JSON inesperado y la reapertura desde el archivo persistente sin la carpeta entrante. Cinco pruebas focalizadas pasaron y un recorrido limpio volvió a verificar ambos proyectos. SHA-256 del lanzador entregado: `e6c8acd2e81f37606cae4aff7ac2b059f869a515297e991c7795db0d7da655ad`. No se ha consultado la cuenta real ni ejecutado Bruma.

L6 · Tras el plan en Kali, el operador informó «si abrio donde era». Se registra la apertura en el destino previsto como evidencia del operador, no como inspección independiente de su cuenta ni como resultado de inferencia. Todavía no se ha recibido respuesta ni traza del caso Bruma.

L7 · El operador aportó a continuación el turno de Bruma y la traza visible de Intake. Es evidencia funcional después de la apertura comunicada, sin acceso del asistente al perfil, a credenciales ni a facturación.
