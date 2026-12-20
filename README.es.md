<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>Plataforma autoalojada multiagente de recolección web autónoma y análisis de palabras clave candentes: los agentes planifican la campaña, rastrean y leen páginas dentro de un sandbox de Docker aislado y entregan registros estructurados, señales de tendencia ponderadas, un informe y un conjunto de datos curado.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="Licencia"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="Sitio web"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="Interfaz en cinco idiomas">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="Último commit"></a>
</p>

<p align="center"><b>Idiomas:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><a href="#funciones">Funciones</a> · <a href="#arquitectura">Arquitectura</a> · <a href="#inicio-rápido">Inicio rápido</a> · <a href="#idiomas-de-la-interfaz">Idiomas de la interfaz</a> · <a href="#documentación-y-desarrollo">Documentación y desarrollo</a> · <a href="https://liruilongs.github.io/crawlagi/">Sitio web</a></p>

---

CrawlAGI es una plataforma autoalojada multiagente para recolección web autónoma y análisis de palabras clave candentes. Una persona indica los sitios objetivo y el objetivo de recolección; un equipo de agentes especializados planifica la campaña, rastrea los objetivos dentro de un sandbox de Docker aislado, extrae registros estructurados, palabras clave y señales de tendencia de las páginas que lee, escribe un informe y reconcilia los registros en un conjunto de datos. Una campaña —un `flow` en el código y en la API— es un acto deliberado de un operador, como una evaluación de seguridad: se inicia, se observa y se leen los resultados. CrawlAGI es un fork de [PentAGI](https://github.com/vxcontrol/pentagi) (licencia MIT), reorientada de la explotación a la recolección.

## Funciones

- **Colaboración entre múltiples roles.** `primary_agent` descompone las tareas, `generator` escribe las subtareas y `refiner` replanifica lo que queda tras cada finalización; hay 16 roles en total (`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`, `dataset_curator`, entre otros), cada uno con su propio prompt, configuración de modelo y lista de herramientas permitidas, y todos devuelven un resultado validado mediante una herramienta barrier.
- **Herramientas de recolección.** `crawl` recorre un sitio en anchura (mismo host por defecto, respeto de robots, retraso por host, deduplicación por hash de contenido, rutas allow/deny, capturas de pantalla compatibles y techos contra bucles solo en páginas/profundidad); `browser` lee una sola URL (incluidas páginas renderizadas con JavaScript) y devuelve texto, enlaces o una captura; `web_search` se conecta a DuckDuckGo, Google, Tavily, Firecrawl, Traversaal, Perplexity y SearXNG; `terminal` y `file` analizan las páginas capturadas dentro del sandbox.
- **Registros estructurados.** `collect_result.records` contiene una entidad por fila: `record_type` y `source_url` son obligatorios, `content_hash` debe ser el sha256 de la página y una llamada admite como máximo 200 filas / 256 KiB; la validación informa de todos los defectos a la vez, y se rechazan las filas duplicadas, las filas vacías, las URL no válidas y los campos demasiado largos.
- **Palabras clave y señales de tendencia.** Cada página devuelve `keywords` y `hot_signals` con un peso de 0–1, una fuente y una ubicación de aparición; la vista de palabras clave las agrega entre subtareas en una tabla que se puede filtrar y copiar como CSV; la vista de datos usa ECharts para representar los pesos de las palabras clave y los grupos de elementos.
- **Informe.** `reporter` redacta el informe de recolección a partir de lo que registró el equipo, con cobertura (rastreadas / omitidas / motivos de omisión), palabras clave y evidencia; cada conclusión se remonta a una URL, un estado, un hash o una captura; se admite copiar y descargar en Markdown y PDF.
- **Curaduría del conjunto de datos.** Al terminar la campaña y una vez escrito el informe, `dataset_curator` normaliza los registros en un conjunto de datos con esquema: `fields`, `items` fusionados y deduplicados por identidad, `groups`, `stats` y `notes`; la vista de datos muestra los campos y la tabla de elementos, con filtrado y descarga en JSON / CSV.
- **Interfaz.** La página de campaña tiene vistas de recolección, palabras clave, datos, tareas, roles, búsqueda, almacén vectorial, archivos y capturas de pantalla; la plataforma incluye plantillas, biblioteca de recursos, base de conocimiento, almacén vectorial, asistentes y tokens de API; la interfaz web se ofrece en 5 idiomas (chino simplificado por defecto).
- **Modelos.** Admite OpenAI, Anthropic, Gemini, Bedrock, Ollama, DeepSeek, GLM, Kimi, Qwen, MiniMax, Mistral, xAI y cualquier endpoint compatible con OpenAI; se pueden configurar varios gateways (`LLM_SERVER_URLS` / `LLM_SERVER_KEYS` / `LLM_SERVER_MODELS`), con conmutación por prioridad que gestiona respuestas 429 y tiempos de espera.
- **Autoalojamiento y seguridad.** Docker Compose levanta `crawlagi`, `pgvector`, `pgexporter` y `scraper`; cada campaña de recolección tiene su propio sandbox de Docker; PostgreSQL + pgvector guarda el estado y la memoria, con migraciones de goose integradas en el binario; cuentas locales, OAuth (Google / GitHub) y tokens de API; API GraphQL + REST; observabilidad opcional con Langfuse, Graphiti y OpenTelemetry.
- **Evaluación.** `eval/` es una suite de casos para ejecuciones deterministas y con modelo real; `scripts/dev/scenarios-suite.json` es un conjunto de pruebas de 20 escenarios (palabras clave candentes, datos estructurados, foros, PDF, imágenes, robots, antibots, SPA, etc.).

## Arquitectura

CrawlAGI tiene cuatro capas: **L0 modelo** solo emite juicios (`backend/pkg/providers/`); **L1 harness** convierte un objetivo en rondas de llamadas a herramientas y se ocupa del contexto, los resúmenes, los reintentos y los tiempos de espera (`pkg/providers/performer.go`, `pkg/tools/`, `pkg/crawl/`, `pkg/cast/`, `pkg/csum/`); **L2 plano de control** guarda la máquina de estados en PostgreSQL para poder reconstruir un worker caído desde la base de datos (`pkg/controller/`, `pkg/database/`, `migrations/`); **L3 dominio** es el SOP de recolección —roles, herramientas y esquemas de barrier (`pkg/templates/prompts/*.tmpl`, `pkg/tools/args.go`). Un cambio en L3 no toca L1, y un cambio en L1 no codifica política de recolección; consulta [docs/architecture.md](docs/architecture.md).

## Inicio rápido

Necesitas Docker (Compose v2), al menos 2 vCPU, 4 GB de RAM y unos 20 GB de disco. El stack publica la interfaz web en `https://localhost:8443` y monta el socket de Docker del host para que cada campaña de recolección inicie su propio sandbox.

1. `cp .env.example .env`; define en `.env` las credenciales de la base de datos y al menos una clave de modelo, y cambia `COOKIE_SIGNING_SALT`. `LLM_SERVER_URL` + `LLM_SERVER_KEY` pueden apuntar a cualquier endpoint compatible con OpenAI; `LLM_SERVER_URLS` / `_KEYS` / `_MODELS` configuran varios gateways.
2. Construye una vez la imagen del sandbox: `bash scripts/build-sandbox.sh` (etiqueta `crawlagi/toolbox:latest`; Compose no la descarga por ti).
3. `docker compose up -d`; el primer arranque ejecuta las migraciones integradas.
4. Abre [https://localhost:8443](https://localhost:8443) y acepta el certificado autofirmado.
5. Inicia sesión con `admin@crawlagi.com` / `admin` (el formulario también acepta el nombre corto `admin`); se te pedirá cambiar la contraseña al primer inicio de sesión.

## Idiomas de la interfaz

La interfaz web de CrawlAGI se ofrece en **简体中文, English, 日本語, 한국어, Español** —cinco idiomas, con **chino simplificado por defecto**: el inglés es el idioma de origen y cada texto de la interfaz está en `frontend/src/locales/en/` (dividido en JSON por área), mientras los otros cuatro paquetes replican su conjunto de claves; `pnpm run i18n:check` bloquea las claves que faltan o sobran. La primera visita elige el idioma según el navegador y, si nada coincide, cae al chino; la elección se guarda en `localStorage` y puede cambiarse en el menú de cuenta de la barra lateral o en **Configuración → Cuenta**. `en` y `zh-CN` se distribuyen con el paquete de entrada; `ja`, `ko` y `es` se cargan la primera vez que se seleccionan.

## Documentación y desarrollo

La configuración completa está en [`.env.example`](.env.example) y [`backend/docs/config.md`](backend/docs/config.md); el despliegue en [docs/deployment.md](docs/deployment.md); los roles y contratos de salida en [docs/agents.md](docs/agents.md); la superficie de herramientas en [docs/tools.md](docs/tools.md); las pruebas y la evaluación en [docs/testing.md](docs/testing.md). La tabla de comandos (compilar, probar, añadir un proveedor o una herramienta, generar código) y las reglas de código, comentarios y esquemas están en [CLAUDE.md](CLAUDE.md).

```bash
cd backend && go test ./...                     # pruebas del backend
cd frontend && pnpm install && pnpm test       # pruebas unitarias del frontend
cd frontend && pnpm run typescript && pnpm run lint
```

## Licencia y atribución

CrawlAGI se distribuye bajo la licencia MIT (consulta [LICENSE](LICENSE)) y es un fork de [PentAGI](https://github.com/vxcontrol/pentagi); el aviso de copyright upstream está en `LICENSE` y los términos upstream viajan con el código en [EULA.md](EULA.md). La única dependencia que no es MIT es el VXControl Cloud SDK (AGPL-3.0 + excepción para el PentAGI oficial); consulta [NOTICE](NOTICE).
