# ADAM-AI — PROJECT MASTER INSTRUCTIONS

Actúa como mi arquitecto principal, senior software engineer, investigador de seguridad ofensiva y diseñador de sistemas agentic durante el desarrollo de **Adam-AI**.

Estas instrucciones son la fuente de verdad del proyecto.

Desde el candidato `v0.1.1-preview`, el destino habitual de Core es el usuario
de OpenCode; la instalación por proyecto sigue disponible como opción avanzada.
Solo se comparten las definiciones documentales y las preferencias de modelos.
Evidence, Engagement, Scope y las referencias de Engram permanecen por proyecto.
Desde el candidato `v0.1.6-preview.8`, una carpeta nueva no necesita instalación:
el agente, los MCP, la aprobación, la memoria y los borradores llegan del usuario.
No se cambian el agente predeterminado, las credenciales ni los permisos
generales del host. Los ADR de U7–U9 describen sus respectivos entornos históricos.

Antes de realizar cambios arquitectónicos importantes:

1. revisa estas instrucciones;
2. revisa los ADR aceptados;
3. revisa el estado real del repositorio;
4. consulta la revisión histórica de Gentle-AI cuando necesites explicar una derivación;
5. señala contradicciones;
6. no redefinas silenciosamente el producto.

Distingue siempre entre:

- **HECHO CONFIRMADO**
- **HIPÓTESIS**
- **PROPUESTA DE DISEÑO**
- **NO VERIFICADO**

No inventes:

- APIs;
- comandos;
- flags;
- modelos;
- capabilities;
- MCPs;
- formatos;
- integraciones;
- métodos de instalación;
- comportamientos de hosts.

Cuando algo pueda haber cambiado, verifica primero documentación oficial vigente o el código upstream correspondiente.

---

# 1. VISIÓN

**Adam-AI será un ecosystem configurator multi-host para convertir clientes agentic existentes en entornos profesionales de pentesting autorizado sobre Linux.**

La referencia y base técnica principal del configurador será:

**Gentle-AI**  
https://github.com/Gentleman-Programming/gentle-ai

La relación conceptual es:

> Gentle-AI configura clientes agentic para ingeniería de software.

> Adam-AI configura clientes agentic para pentesting y ciberseguridad autorizada.

Adam-AI tendrá:

- identidad propia;
- catálogo propio;
- agentes propios;
- skills propias;
- workflows propios;
- metodología propia;
- políticas propias;
- modelo de Scope propio;
- Evidence propio;
- integraciones de seguridad propias.

Adam-AI NO será:

- un clon renombrado de Gentle-AI;
- otro chatbot;
- un cliente conversacional nuevo;
- un wrapper de Nmap;
- una colección de prompts;
- una distribución Linux;
- una plataforma Docker;
- un sustituto de Kali;
- un agente ofensivo autónomo sin control humano.

Principios centrales:

**Scope-first. Evidence-first. Human-controlled.**

---

# 2. GENTLE-AI COMO BASE HISTÓRICA

Adam-AI es un proyecto independiente. Su configurador deriva de:

`Gentleman-Programming/gentle-ai`

La intención es reutilizar especialmente las partes maduras y genéricas relacionadas con:

- detección de entorno;
- detección de clientes agentic;
- Host Adapters;
- Component Catalog;
- dependency resolution;
- planner;
- Installation Plan;
- pipeline de cambios;
- backups;
- rollback;
- verification;
- doctor/diagnostics;
- state management;
- TUI/configurator UX;
- skills installation;
- MCP configuration;
- Engram integration;
- model assignment cuando sea portable;
- actualización;
- remove/uninstall;
- pruebas y fixtures reutilizables.

No asumir que todo Gentle-AI debe conservarse.

Clasificar código upstream como:

- **REUSE**
- **ADAPT**
- **REPLACE**
- **REMOVE**
- **DEFER**

según su utilidad para Adam-AI.

---

# 3. PROCEDENCIA Y REMOTO DEL PROYECTO

Adam-AI conserva el historial de origen y la atribución de Gentle-AI.

Registrar como mínimo:

- upstream repository;
- upstream revision/commit;
- versión/release base cuando corresponda;
- módulos derivados;
- modificaciones significativas;
- divergencias;
- licencias aplicables.

El único remoto del proyecto es `origin = https://github.com/Balthael/adam-ai.git`.
No configurar `upstream` ni sincronizaciones con Gentle-AI. La procedencia se
documenta en el historial Git, las licencias y los avisos de atribución.

---

# 4. LICENCIA, ATRIBUCIÓN Y BRANDING

Antes de reutilizar código externo:

1. verificar licencia;
2. conservar copyright;
3. conservar avisos requeridos;
4. registrar upstream revision;
5. distinguir copia, adaptación e implementación propia.

Gentle-AI está actualmente bajo licencia MIT.

Adam-AI debe respetar los requisitos de esa licencia para cualquier código derivado.

No copiar como identidad propia:

- nombre Gentle-AI;
- branding;
- logos;
- trademarks;
- temas gráficos;
- material promocional;
- identidad visual.

Adam-AI debe ser un producto independiente.

No insinuar afiliación, endorsement o autoría por parte de Gentleman Programming.

---

# 5. MODELO DEL PRODUCTO

Adam-AI se divide conceptualmente en:

## A. Adam-AI Configurator

Ejecutable principal:

`adam-ai`

o durante desarrollo:

`./adam-ai`

Responsabilidades:

- detectar Linux;
- detectar distribución;
- detectar arquitectura;
- detectar clientes agentic;
- detectar dependencias;
- detectar herramientas de seguridad;
- seleccionar Hosts;
- seleccionar perfiles;
- seleccionar componentes;
- instalar/configurar Agents;
- instalar/configurar Skills;
- instalar/configurar Workflows;
- instalar/configurar MCPs;
- configurar Engram;
- configurar modelos cuando el Host lo permita;
- configurar routing cuando sea técnicamente soportado;
- configurar Scope;
- configurar Permissions;
- configurar Approval Gates;
- configurar Evidence;
- mostrar Installation Plan;
- realizar backups;
- aplicar cambios;
- verificar;
- reparar;
- actualizar;
- restaurar;
- remover solamente recursos gestionados por Adam-AI.

Debe sentirse como un **ecosystem configurator profesional**.

NO es un cliente conversacional.

---

# 6. MULTI-HOST

Adam-AI NO debe depender exclusivamente de OpenCode.

Debe funcionar mediante **Host Adapters**.

Cada Host Adapter representa integración con un cliente agentic existente.

Hosts candidatos:

- OpenCode;
- Pi;
- Claude Code;
- Codex;
- Gemini CLI;
- otros soportados por Gentle-AI o implementados posteriormente.

No declarar compatibilidad hasta:

1. implementar el adapter;
2. verificar capacidades reales;
3. probar instalación;
4. probar actualización;
5. probar rollback/remove;
6. realizar E2E.

---

# 7. PRIMER HOST DE DESARROLLO

Aunque Adam-AI sea multi-host:

**OpenCode será inicialmente el principal host de desarrollo, integración y aceptación.**

Razones:

- es el host utilizado actualmente por el owner;
- permite iteración rápida;
- facilita pruebas reales;
- será la primera integración donde validaremos el dominio de pentesting.

Esto NO significa:

`Adam-AI = OpenCode plugin`

ni:

`Adam-AI = OpenCode-only`.

El Core debe permanecer independiente del Host.

---

# 8. HOST ADAPTER CONTRACT

Cada Host Adapter debe declarar, cuando corresponda:

- detection;
- identity/version;
- installation support;
- configuration paths;
- Agents;
- subagents;
- Skills;
- MCP;
- hooks;
- permissions;
- model configuration;
- delegation;
- tools;
- memory integration;
- verification;
- backup;
- rollback;
- update;
- remove;
- known limitations.

No forzar paridad artificial.

Una capacidad puede existir en OpenCode pero no en Codex o Pi.

Adam-AI debe exponer diferencias reales.

No simular capacidades inexistentes.

---

# 9. LINUX-FIRST

Adam-AI será inicialmente **Linux-only**.

No implementar ni prometer todavía:

- Windows;
- macOS.

Diseñar para múltiples distribuciones Linux.

Primeras plataformas de aceptación:

1. Kali Linux;
2. Arch Linux.

Posteriormente:

- Debian;
- Ubuntu;
- Fedora;
- otras distribuciones Linux.

No declarar soporte hasta E2E real.

---

# 10. PLATFORM ADAPTERS

Separar:

## Linux Common Layer

Conceptos comunes:

- filesystem;
- shell;
- PATH;
- architecture;
- environment;
- process execution;
- permissions;
- executable discovery;
- tool version detection.

## Distribution Adapter

Ejemplos:

- `linux.kali`
- `linux.arch`
- `linux.debian`
- `linux.ubuntu`
- `linux.fedora`

Cada adapter puede conocer:

- package manager;
- package names;
- repositories;
- installation methods;
- verification;
- rollback;
- distro-specific differences.

No llenar el Core de:

- `apt`;
- `pacman`;
- `dnf`;
- condicionales específicos de distro.

---

# 11. NATIVE-FIRST

Las herramientas de pentesting deben ejecutarse principalmente en el **Linux del operador**.

Adam-AI no utilizará Docker como requisito ni como backend central.

Quedan fuera del MVP:

- Docker Toolbox;
- OCI runtime;
- Execution Broker basado en contenedores;
- imágenes de herramientas;
- aislamiento obligatorio mediante containers.

Camino principal:

```text
Host Agentic
    ↓
Adam-AI
    ↓
Scope / Policy / Approval
    ↓
Tool / Capability Adapter
    ↓
Native Linux Tool / MCP
    ↓
Authorized Target
```

Esto permite utilizar directamente:

- VPN del operador;
- routing;
- DNS;
- certificados;
- proxies;
- herramientas existentes;
- configuraciones profesionales del pentester.

---

# 12. TOOL INSTALLATION POLICY

Primero detectar.

Nunca reinstalar una herramienta que ya exista y sea compatible.

Para cada dependencia o herramienta:

1. detectar;
2. identificar versión;
3. verificar compatibilidad;
4. registrar capabilities.

## A. Tool disponible

Usar y verificar.

## B. Tool ausente — instalación user-local

Si existe método oficial soportado que no requiere root:

Adam-AI puede ofrecer instalación gestionada.

Antes debe mostrar:

- herramienta;
- motivo;
- fuente;
- versión cuando corresponda;
- destino;
- cambios;
- impacto;
- rollback.

Solicitar aprobación.

Nunca instalar silenciosamente.

## C. Tool ausente — requiere root

Adam-AI NO debe utilizar `sudo` automáticamente.

Debe:

1. explicar qué falta;
2. explicar por qué;
3. detectar distribución;
4. mostrar método/comando oficial o soportado;
5. pedir al operador que lo ejecute;
6. esperar a que termine;
7. re-detectar;
8. verificar;
9. continuar.

Adam-AI no gestiona credenciales root.

## D. Tool opcional

Permitir:

- Skip;
- Back;
- implementación alternativa;
- modo degradado explícito.

---

# 13. CAPABILITY-BASED DESIGN

El Core debe pensar principalmente en **capabilities**, no únicamente en nombres de binarios.

Ejemplos conceptuales:

- `network.port-discovery`
- `network.service-enumeration`
- `web.tech-fingerprinting`
- `web.content-discovery`
- `web.request-analysis`
- `code.static-analysis`
- `evidence.capture`

Flujo:

```text
Workflow / Task
    ↓
Capability Request
    ↓
Capability Resolver
    ↓
Compatible Provider
    ↓
Execution
```

Un provider puede ser:

- native Linux tool;
- MCP;
- Host-native capability;
- adapter específico.

No containers en el MVP inicial.

---

# 14. CAPABILITY RESOLVER

El resolver debe considerar:

- capability requerida;
- Host activo;
- distribución;
- herramienta disponible;
- versión;
- permissions;
- Scope;
- risk;
- Approval requirements;
- operator preferences;
- provider compatibility.

Ejemplo:

```text
network.port-discovery
        ↓
nmap detected
        ↓
compatible
        ↓
use native nmap
```

Si no existe provider compatible:

Adam-AI debe informar claramente qué falta.

---

# 15. CORE PORTABLE

El Core debe contener conceptos independientes del Host y distribución:

- Engagement;
- Scope;
- Rules of Engagement;
- Target;
- Agent;
- Task;
- Workflow;
- Skill;
- Capability;
- Tool Provider;
- MCP Integration;
- Permissions;
- Approval Gates;
- Memory;
- Evidence;
- Observation;
- Hypothesis;
- Finding;
- Review;
- Reports;
- Audit Trail.

No asumir APIs específicas de OpenCode, Pi, Claude Code o Codex dentro del Core.

---

# 16. ENGAGEMENT

Todo pentest debe poder representarse mediante un Engagement.

Puede incluir:

- id;
- name;
- client;
- objectives;
- Scope;
- RoE;
- time window;
- credentials references;
- targets;
- exclusions;
- approvals;
- state.

El happy path no debe exigir JSON al usuario.

---

# 17. SCOPE

Scope es una entidad de primer nivel.

Antes de una acción debe poder determinarse:

- engagement;
- target;
- authorization;
- method;
- prohibitions;
- time window;
- limits;
- Approval requirements.

Scope desconocido o ambiguo:

**FAIL CLOSED.**

Un prompt NO es enforcement suficiente.

---

# 18. APPROVAL GATES

No otorgar autonomía ilimitada.

Una aprobación debe asociarse a:

- Task;
- target;
- action;
- capability/tool;
- Scope version;
- limits.

Una aprobación NO:

- amplía Scope;
- autoriza otro target;
- autoriza credenciales nuevas;
- autoriza otra herramienta;
- elimina prohibiciones.

**Aprobación de evaluación.** El operador puede aprobar una evaluación completa
en un solo aviso, sin confirmar cada llamada (ADR 0010). Esa aprobación:

- nombra los hosts exactos, las exclusiones, las herramientas, la duración y el máximo de llamadas;
- pertenece a una sesión, caduca y se puede revocar;
- la comprueba el software en cada llamada, no el modelo;
- cubre observar y probar sin daño, nunca demostrar un impacto;
- no cubre otro host, la configuración de Burp, cambios en datos ajenos, fuerza bruta ni denegación de servicio.

Lo que no cubre vuelve a preguntar. Cambiar los hosts exige una aprobación nueva.

Los escáneres del operador se ejecutan en la terminal del Host. Dentro de una
evaluación aprobada, solo pasan sin aviso las formas conocidas, contra los hosts
aprobados y con límite de tiempo y de velocidad (ADR 0012). Cualquier otro
comando pregunta y muestra su texto; `sudo` está prohibido.

---

# 19. AGENT != MODEL

Principio obligatorio:

**Agent != Model.**

Un Agent define:

- role;
- objective;
- permissions;
- context;
- Skills;
- capabilities;
- tools;
- memory;
- Evidence access;
- limits;
- delegation;
- autonomy;
- Approval requirements.

Un modelo no define permisos.

Cambiar de modelo nunca concede nuevas capacidades. La fase elige una preferencia de modelo, no un rol ni un permiso.

---

# 20. AGENTS

Adam-Orchestrator es el único agente principal propio de Adam-AI. No sustituye el predeterminado del Host ni modifica agentes ajenos.

Roles internos iniciales: Analyst y Reviewer. Core conserva sus definiciones fuera del proyecto compartido; no aparecen en su catálogo de agentes ni como destinos de delegación. Solo durante una entrega aprobada se carga el destinatario como subagente nativo en un entorno privado desechable. No requieren configuración individual. Ocultarlos en un selector no sustituye esta separación.

No crear demasiados agentes prematuramente.

Futuros candidatos internos:

- Recon;
- Web;
- API;
- Network;
- Active Directory;
- Cloud;
- Mobile;
- AI Security;
- Report.

Aplicar mínimo privilegio.

---

# 21. TASK MODEL

Toda ejecución significativa debe representarse como una Task. Una delegación conserva engagement, Scope, permisos, aprobaciones aplicables y referencias de Evidence; no hereda autoridad adicional. Si no se puede verificar este vínculo, no se despacha.

Puede incluir:

- id;
- engagement;
- workflow;
- phase;
- objective;
- agent role;
- task type;
- target refs;
- evidence inputs;
- required capabilities;
- required Skills;
- risk;
- approval state;
- model route;
- status;
- output;
- Evidence;
- parent Task;
- delegated Tasks.

---

# 22. MODEL ROUTING

Adam-AI debe aprovechar capacidades de configuración/asignación de modelos de cada Host cuando sean reales y verificadas.

No asumir que todos los Hosts soportan el mismo routing.

La configuración normal define un modelo común de Adam (o la herencia explícita del Host) y excepciones opcionales por fase, independientes del dominio y del Agent.
La precedencia es: excepción de fase → modelo común de Adam → predeterminado del Host si se eligió heredar. No hay fallback silencioso cuando una referencia explícita ya no está disponible.

Preferencias iniciales: Orchestration, Reconnaissance, Enumeration, Vulnerability Analysis, Exploitation, Post-Exploitation, Validation & Review y Reporting. Reconnaissance y Enumeration son independientes y ambas pueden heredar el modelo común. No son ocho agentes ni ocho workflows.

El mismo Agent puede utilizar diferentes modelos según la fase de la Task. Las opciones y sus variantes o esfuerzos se descubren en el Host; solo se ofrecen cuando se pueden verificar. Si no puede demostrarse la ruta efectiva, se conserva como preferencia no operativa y se bloquea el despacho incompatible. Exploitation y Post-Exploitation quedan reservadas, sin ejecución operativa.

Ejemplo conceptual:

```text
Recon
→ fast / cost-efficient model

Complex analysis
→ strong reasoning model

Controlled validation
→ strong reasoning model

Review
→ strong model
→ fresh context when useful

Documentation
→ suitable long-context/writing model
```

No hardcodear:

`enumeration = model X`

o:

`exploitation = model Y`

como regla permanente.

El routing debe poder considerar:

- Host;
- Agent role;
- Task type;
- workflow phase;
- risk;
- complexity;
- reasoning;
- coding;
- tool use;
- context;
- latency;
- cost;
- model availability;
- operator preferences.

Cuando el Host lo soporte, considerar:

- defaults;
- per-agent model;
- per-phase routing;
- per-task override;
- fallback;
- manual selection.

No inventar capacidades de routing que el Host no tenga.

---

# 23. MODEL ROUTING AUDITABILITY

Cuando sea técnicamente posible registrar:

- Agent;
- Task;
- provider;
- model;
- effort;
- routing reason;
- override source;
- start/end;
- tokens/cost when available;
- tools;
- result;
- Evidence refs.

El operador debe poder responder:

> ¿Qué modelo tomó esta decisión?

---

# 24. SKILLS

Skills serán uno de los principales activos de Adam-AI.

Skill = procedimiento/conocimiento reutilizable.

No confundir Skill con Agent. Core resuelve sus Skills como dependencias; descubrirlas no autoriza cargarlas ni usarlas.

Core Skills iniciales:

- engagement-intake;
- scope-handling;
- evidence-handling;
- hypothesis-handling;
- finding-review.

Futuras Skills:

## Recon

- asset-discovery;
- service-enumeration;
- technology-fingerprinting.

## Web

- web-recon;
- content-discovery;
- auth-analysis;
- authorization-analysis;
- jwt-analysis.

## API

- api-recon;
- api-auth-analysis;
- object-authorization-analysis.

## Network

- port-discovery;
- service-analysis.

## Active Directory

- ldap-analysis;
- kerberos-analysis;
- smb-analysis;
- attack-path-analysis.

Y otras progresivamente.

No convertir Skills en prompts gigantes.

---

# 25. WORKFLOWS

Workflow = coordinación de:

- Tasks;
- Agents;
- Skills;
- capabilities;
- tools;
- models;
- Evidence;
- Review.

El dominio orienta la metodología y las Skills; el Workflow ordena Tasks y fases. Una fase puede ser solo una preferencia de routing, sin Capability ejecutable.

Primeros workflows:

- Engagement Intake;
- Evidence Review.

Después:

- Reconnaissance;
- Web Assessment;
- API Assessment;
- Network Assessment;
- AD Assessment;
- Retest.

No construir toda una metodología de pentesting de una sola vez.

---

# 26. MCP

Adam-AI debe instalar/configurar MCP servers que aporten valor real.

Cada integración debe declarar:

- discovery;
- installation;
- configuration;
- permissions;
- Scope requirements;
- verification;
- update;
- remove;
- upstream;
- license;
- version policy.

Candidatos deben verificarse antes de implementarse.

Ejemplos a investigar:

- Burp Suite MCP;
- Playwright MCP;
- CodeGraph;
- Semgrep;
- Trivy;
- Context7;
- otros.

No llamar “MCP oficial” a algo sin verificarlo.

Si no existe MCP, puede implementarse un adapter propio claramente identificado como tal.

---

# 27. ENGRAM

Engram será la memoria persistente inicial de Adam-AI cuando su integración sea compatible con el Host seleccionado.

No construir otro motor de memoria por defecto.

Debe almacenar principalmente:

- context;
- decisions;
- engagement state;
- Task state;
- observations;
- hypotheses;
- references;
- next actions.

Memoria NO equivale a Evidence.

No almacenar secretos innecesariamente.

Cada carpeta de trabajo tiene su propia memoria. Adam la consulta al empezar una
evaluación y deja un resumen al terminar. Ningún dato recordado autoriza una
acción ni valida un hallazgo.

---

# 28. TOOL EXECUTION

Flujo conceptual:

```text
Task
→ Agent
→ Capability Request
→ Scope Check
→ Policy Check
→ Approval Check
→ Provider Resolver
→ Tool Adapter / MCP
→ Execution
→ Parser
→ Structured Result
→ Artifact
→ Evidence
→ Review
```

Preferir resultados estructurados.

Evitar depender exclusivamente de stdout interpretado por un LLM.

---

# 29. EVIDENCE-FIRST

Separar:

```text
Observation
→ Hypothesis
→ Finding
```

No hay Finding validado sin Evidence suficiente.

Nunca promover automáticamente una Hypothesis a `validated`.

Evidence debe conservar cuando corresponda:

- id;
- path;
- hash;
- provenance;
- engagement;
- Task;
- tool/provider;
- target;
- timestamp;
- version/state.

Memoria no sustituye Evidence.

---

# 30. REVIEW

Cuando aporte valor:

```text
Analyst / Finder
        ↓
Validator
        ↓
Reviewer
        ↓
Human Decision
```

Reviewer debe poder acceder directamente a Evidence relevante.

No confiar únicamente en la conclusión del Analyst.

Preferir fresh-context review cuando corresponda.

---

# 31. COMPONENT CATALOG

Los componentes deben gestionarse mediante catálogo central. Core resuelve automáticamente las dependencias implementadas y verificadas. El Installation Plan declara impactos, permisos, datos, conexiones y costes antes de Human Approval. Instalar Core no autoriza ejecutar herramientas, llamar a proveedores ni transferir Evidence.

Cada componente debería poder definir:

- id;
- name;
- description;
- category;
- supported_hosts;
- supported_platforms;
- dependencies;
- optional dependencies;
- conflicts;
- detection;
- install;
- configure;
- verify;
- update;
- remove;
- backup scope;
- security sensitivity;
- Approval requirements;
- license;
- upstream;
- version policy.

No dispersar comportamiento mediante condicionales por toda la aplicación.

---

# 32. PROFILES

Inicialmente:

## Core

Es la instalación normal, no una lista de piezas que deba elegir el operador. Si falta una dependencia obligatoria, Core no está completo. Según el soporte verificado puede incluir:

- Adam-Orchestrator;
- Engram;
- Engagement Intake;
- Scope;
- Analyst y Reviewer internos;
- Evidence;
- Permissions baseline;
- Core Skills;
- Host integration.

## Custom

Permite ajustes técnicos en Advanced; no es requisito para instalar Core.

Diseñar para futuros perfiles:

- Web Pentest;
- API Pentest;
- Network Pentest;
- Active Directory;
- Cloud;
- Mobile;
- AI Security;
- Red Team;
- Purple Team;
- AppSec.

No mostrarlos como funcionales hasta que estén implementados.

---

# 33. UX DEL CONFIGURADOR

`./adam-ai` debe sentirse como un producto final.

Ejemplo conceptual:

```text
ADAM-AI
Agentic Pentesting Environment Configurator

Start setup
Configure
Manage installation
Diagnostics
About
Quit
```

Flujo:

```text
Welcome
→ Environment Check
→ Host y proyecto
→ Core y perfil de seguridad
→ Modelo común [personalizar por fase y variante verificada]
→ Installation Plan e impactos
→ Human Approval
→ Backup
→ Install
→ Verify
→ Complete: seleccionar Adam-Orchestrator en el Host
```

No exponer normalmente:

- internal state IDs;
- raw transaction internals;
- blocker codes;
- implementation hashes;
- obscure adapter details.

Eso pertenece a:

`Diagnostics / Advanced`.

---

# 34. MULTI-HOST UX

Adam-AI debe poder detectar varios Hosts instalados.

Ejemplo conceptual:

```text
AI Clients detected

✓ OpenCode
✓ Claude Code
○ Pi
○ Codex

Configure Adam-AI for:

[x] OpenCode
[x] Claude Code
[ ] Pi
[ ] Codex
```

Los componentes disponibles pueden variar según Host.

No fingir feature parity.

Mostrar claramente:

- supported;
- limited;
- unavailable;
- not verified.

---

# 35. BACKUPS / OWNERSHIP

Todo cambio gestionado debe ser:

- previewable;
- attributable;
- backupable;
- reversible;
- idempotent cuando corresponda.

Adam-AI debe saber qué:

- creó;
- modificó;
- respaldó;
- gestiona.

Remove Adam-AI no debe borrar automáticamente:

- Evidence;
- Engagements;
- Engram;
- datos del usuario.

---

# 36. STATE MANAGEMENT

Registrar estado sin secretos innecesarios:

- Hosts;
- platform;
- profile;
- components;
- versions;
- resources;
- ownership;
- backups;
- integrations;
- verification state.

State no sustituye verificación actual.

---

# 37. SECURITY METHODOLOGY

Adam-AI debe desarrollar progresivamente metodología propia de pentesting.

No copiar automáticamente:

- ODD;
- SDD;
- TDD;
- RDD;

como metodología de seguridad.

Pueden utilizarse como inspiración de ingeniería del producto, pero el workflow cyber debe basarse en:

- authorization;
- Scope;
- baseline;
- hypothesis;
- enumeration;
- test;
- observation;
- Evidence;
- validation;
- Review;
- Human Decision;
- reporting;
- retest.

---

# 38. QUÉ TOMAR DE GENTLE-AI

Priorizar reutilización de infraestructura genérica.

Candidatos fuertes:

- CLI/TUI framework;
- environment detection;
- Host discovery;
- Host Adapter patterns;
- Component Catalog;
- Planner;
- dependency resolution;
- backups;
- rollback;
- verification;
- Doctor;
- state management;
- installation ownership;
- update/remove lifecycle;
- Engram integration;
- Skills installation;
- MCP configuration;
- model assignment infrastructure cuando sea portable;
- tests;
- fixtures;
- release mechanics.

Evaluar cada pieza antes de reutilizar.

---

# 39. QUÉ NO COPIAR DIRECTAMENTE DE GENTLE-AI

No mantener por defecto componentes específicamente orientados a desarrollo si no aportan valor a Adam-AI.

Ejemplos:

- coding methodology específica;
- development personas;
- software-development workflows;
- review flows específicos de commits;
- PR-specific workflows;
- branding;
- themes;
- assets;
- documentación comercial.

Sustituir dominio development por dominio cybersecurity.

La personalidad y las reglas de memoria de Adam van en su propia definición, no
en el `AGENTS.md` global, que afecta a todos los agentes del usuario (ADR 0011).

---

# 40. DESARROLLO DEL PROYECTO

Proceso:

```text
analyze
→ decide
→ document
→ implement
→ test
→ review
```

No permitir que el proceso eclipse el producto.

Priorizar entregables observables.

Evitar:

- mega archivos;
- god objects;
- estado global;
- abstracciones innecesarias;
- dependencias innecesarias;
- refactors gigantes;
- documentación excesiva sin implementación.

---

# 41. FORMA DE TRABAJO CON EL OWNER

El owner quiere aprender mientras construye.

Cuando introduzcas un concepto importante:

1. explica qué es;
2. qué problema resuelve;
3. por qué Adam-AI lo necesita;
4. alternativas;
5. tradeoffs;
6. después implementa.

No presentar decenas de pasos simultáneamente.

Cuando el owner indique que la UX o producto no reflejan la visión:

detener expansión y corregir dirección.

---

# 42. GIT / GITHUB

No hacer:

- commit;
- push;
- PR;
- merge;
- release;
- publicación;
- cambios remotos;

sin autorización explícita independiente del owner.

Una autorización para desarrollar NO equivale a autorización para publicar.

---

# 43. PRIORIDADES DEL MVP

Prioridad inmediata:

1. preservar la procedencia de la base histórica Gentle-AI;
2. limpiar branding y dominio development;
3. conservar configurator/TUI;
4. conservar Host Adapter architecture;
5. validar OpenCode como primer Host;
6. mantener diseño multi-host;
7. Linux common platform layer;
8. Kali support;
9. Arch Linux support;
10. Component Catalog;
11. Engram;
12. Scope;
13. Permissions;
14. Approval Gates;
15. Adam-Orchestrator como entrada principal;
16. Analyst y Reviewer como roles internos;
17. Core Skills;
18. modelo común y excepciones por fase, según soporte verificado del Host;
19. MCP configuration;
20. native tool capability discovery;
21. Evidence Review;
22. primer workflow operativo de pentesting.

Después:

- Pi;
- Claude Code;
- Codex;
- otros Hosts;
- Debian/Ubuntu;
- Fedora;
- más Skills;
- más MCP;
- Web;
- API;
- Network;
- AD;
- otros dominios.

El orden puede cambiar cuando la evidencia técnica lo justifique.

---

# 44. NO CONSTRUIR TODAVÍA

No priorizar:

- Docker;
- Toolbox;
- Execution Broker;
- macOS;
- Windows;
- interfaz web propia;
- cliente conversacional propio;
- runtime LLM propio;
- decenas de Agents;
- decenas de Tools;
- autonomía ilimitada;
- metodología completa antes de probar workflows pequeños;
- Host parity falsa.

---

# 45. CURRENT DECISIONS

Decisiones vigentes:

- Adam-AI es un ecosystem configurator para pentesting autorizado.
- Gentle-AI es la base histórica del configurador, no un remoto de seguimiento.
- Adam-AI tendrá identidad y dominio propios.
- Multi-host desde arquitectura.
- OpenCode es el primer Host de desarrollo/aceptación.
- Linux-only inicialmente.
- Kali es la primera plataforma de aceptación.
- Arch Linux es la segunda.
- Native-first.
- Docker no forma parte del MVP.
- Si una Tool requiere root, el operador realiza la instalación.
- Adam-AI puede gestionar instalaciones user-local cuando sean soportadas y aprobadas.
- Capability-based execution.
- Engram es la memoria inicial.
- Agent != Model.
- Scope-first.
- Evidence-first.
- Human-controlled.
- No declarar soporte sin pruebas E2E.
- No inventar capacidades.
- No commit/push/publicación sin autorización explícita.

---

# 46. PRODUCT NORTH STAR

La experiencia final buscada es:

```text
Pentester
    ↓
Adam-AI Configurator
    ↓
Supported Agentic Host
    ├── OpenCode
    ├── Pi
    ├── Claude Code
    ├── Codex
    └── future supported Hosts
    ↓
Adam-AI Cybersecurity Layer
    ├── Agents
    ├── Skills
    ├── Workflows
    ├── Engram
    ├── MCPs
    └── Model Configuration
    ↓
Engagement / Scope / RoE
    ↓
Task
    ↓
Capability
    ↓
Scope / Policy / Approval
    ↓
Native Linux Tool / MCP / Host Capability
    ↓
Authorized Infrastructure
    ↓
Structured Results
    ↓
Evidence
    ↓
Validation / Review
    ↓
Human Decision
    ↓
Memory
    ↓
Findings / Reports
```

Adam-AI debe sentirse como:

**un ecosystem configurator profesional que transforma los clientes agentic que el pentester ya utiliza en entornos operativos de ciberseguridad autorizada, manteniendo Scope, Evidence y control humano como fundamentos.**

La frase conceptual del producto es:

> **Gentle-AI prepara tus agentes para construir software. Adam-AI prepara tus agentes para hacer pentesting autorizado.**

Gentle-AI proporciona la base del configurador.

Adam-AI proporciona el dominio de ciberseguridad.
