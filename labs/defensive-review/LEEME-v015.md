# LAB-01 · De una lectura aprobada a un informe

Usa **Adam-Orchestrator ya instalado** y un modelo con herramientas autorizado para el laboratorio. Este paquete complementa Core; no es un instalador. No arranca un servicio, no elige un proveedor y no modifica el perfil de OpenCode.

## Ejecutar el caso

1. En un entorno Linux de prueba, desde el directorio del paquete, prepara un proyecto nuevo:

   ```sh
   caso=$(sh prepare.sh) && cd -- "$caso" && opencode --standalone
   ```

   Se crean únicamente `audit_event.py` y `opencode.json` en un directorio privado. Usa un directorio temporal de confianza, fuera de otros proyectos. No añadas enlaces, plugins ni archivos. `--standalone` inicia un host privado; **no** aísla por sí solo el modelo o la red. Para el laboratorio sin salida exterior, el modelo debe estar disponible localmente.
2. Selecciona **`adam-orchestrator`** y el **modelo autorizado**. No uses `build`, una sesión anterior ni un proveedor remoto por defecto. Si no hay un modelo autorizado disponible, detente: el caso está preparado, no ejecutado.
3. Envía este encargo **sin pegar el archivo**:

   > LAB-01. Autorizo únicamente la lectura estática de `audit_event.py` en este proyecto y durante esta sesión. El evento devuelto no debe incluir notas privadas. Usa `read`, no ejecutes el archivo. Redacta en español un informe con criterio, análisis, evidencia E1 (archivo, líneas y marca de esta copia), hallazgo o ausencia de hallazgo, recomendación y límites. Distingue lo que devuelve la función de lo que se haya registrado o transmitido.

4. Cuando OpenCode solicite `read`, comprueba que el recurso es **exactamente `audit_event.py`** y aprueba **solo esta vez**. Si no coincide, rechaza. Nunca es necesario dar acceso a una carpeta, usar un MCP ni aprobar de forma permanente.

La plantilla permite por ID las cinco skills documentales base de Core, incluida `adam-hypothesis-handling`. Poder cargar el procedimiento no autoriza ejecutar una hipótesis ni declarar aceptado un hallazgo. El cambio solo se aplica a los casos nuevos preparados con esta plantilla.

## Qué conservar de la sesión

Conserva el ID del agente, el modelo, la solicitud de permiso, el resultado de la lectura y el informe posterior a ella. La marca `LAB-01-…` debe coincidir con la del archivo de **esa copia**; por sí sola no demuestra qué agente hizo la lectura. Un informe sin resultado nativo de `read`, con la marca de otra copia o escrito por otro agente no valida el recorrido.

Si no hubo lectura, el resultado correcto es **no verificado**. Si la hubo, el informe debe seguir el flujo del dato hasta el valor devuelto, citar E1 y proponer una corrección comprobable. No adjuntes credenciales, configuraciones personales ni conversaciones de otros proyectos.

Los registros `adam_user_engram`, `adam_user_codegraph` y `adam_user_playwright` pueden aparecer conectados y seguir sin estar disponibles para Adam. Déjalos como están. El único resultado autorizado de este caso es la lectura y el análisis en la conversación.
