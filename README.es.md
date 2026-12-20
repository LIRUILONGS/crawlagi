<p align="center">
  <img src="assets/logo.svg" alt="CrawlAGI" width="112">
</p>

<h1 align="center">CrawlAGI</h1>

<p align="center"><b>Plataforma autoalojada multiagente de recolección web autónoma y análisis de palabras clave candentes: los agentes planifican la campaña, rastrean dentro de un sandbox de Docker aislado, leen las páginas y entregan registros estructurados, señales de tendencia ponderadas y un informe.</b></p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LIRUILONGS/crawlagi" alt="Licencia"></a>
  <a href="backend/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/LIRUILONGS/crawlagi?filename=backend/go.mod" alt="Go"></a>
  <a href="https://liruilongs.github.io/crawlagi/"><img src="https://img.shields.io/badge/website-liruilongs.github.io%2Fcrawlagi-b2aeff" alt="Sitio web"></a>
  <img src="https://img.shields.io/badge/%E7%95%8C%E9%9D%A2-5%20%E7%A7%8D%E8%AF%AD%E8%A8%80-5d4fb9" alt="Interfaz en cinco idiomas">
  <a href="https://github.com/LIRUILONGS/crawlagi/commits/main"><img src="https://img.shields.io/github/last-commit/LIRUILONGS/crawlagi" alt="Último commit"></a>
</p>

<p align="center"><b>Idiomas:</b> <a href="README.md">简体中文</a> · <a href="README.en.md">English</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.es.md">Español</a></p>

<p align="center"><b>Navegación:</b> <a href="https://liruilongs.github.io/crawlagi/">Sitio web</a> · <a href="#qué-es--en-qué-se-diferencia-de-un-scraper-clásico">Qué es</a> · <a href="#arquitectura">Arquitectura</a> · <a href="#idiomas-de-la-interfaz">Idiomas de la interfaz</a> · <a href="#inicio-rápido">Inicio rápido</a> · <a href="docs/">Documentación</a></p>

---

CrawlAGI es una plataforma autoalojada multiagente para recolección web autónoma y análisis de palabras clave candentes. Una persona indica un conjunto objetivo y un objetivo de recolección; un equipo de agentes de IA especializados planifica la campaña, rastrea los objetivos dentro de un sandbox de Docker aislado, extrae palabras clave y señales de tendencia de lo que lee y escribe un informe. Una campaña —un `flow` en el código y en la API— es un acto deliberado de un operador, como una evaluación de seguridad: se inicia, se observa y se lee el informe. CrawlAGI es un fork de [PentAGI](https://github.com/vxcontrol/pentagi), la plataforma multiagente de pruebas de penetración con licencia MIT, reorientada de la explotación a la recolección.

## Qué es / en qué se diferencia de un scraper clásico

| Un scraper clásico | CrawlAGI |
|---|---|
| Sigue los enlaces hasta que el sitio o la máquina se rinden | Recorre el sitio de forma amplia y después informa qué recolectó, qué omitió y por qué |
| El flujo es el programa | Los agentes planifican la campaña y un `refiner` replanifica las subtareas restantes tras cada finalización |
| Te entrega un montón de HTML | Te entrega páginas con URL canónica, hash de contenido, extracto, palabras clave y señales de tendencia ponderadas |
| Paralelo por defecto | Una petición a la vez por host, una subtarea a la vez, una campaña a la vez |

La diferencia no está en la descarga, sino en dónde reside el juicio. Qué fuentes elegir, en cuál confiar, cuántas páginas bastan como muestra y qué término está realmente candente son decisiones que un agente toma y deja escritas, no opciones de un archivo de configuración. El motor solo conserva un techo contra bucles descontrolados, lo bastante alto para no racionar la recolección real, de modo que un bucle roto no pueda correr para siempre. Cada afirmación del informe final se remonta a una página recolectada: una URL, un estado, un hash, un extracto y, si se tomó, la ruta de una captura de pantalla.

Lo que deliberadamente no hace también forma parte del diseño: no hay planificador, ni rastreo periódico, ni deduplicación entre campañas, ni tabla de ranking persistente. Una campaña es un acto deliberado único de un operador, y todo lo que necesite cadencia pertenece fuera de la plataforma, impulsando la API REST.

## Arquitectura

CrawlAGI se organiza en cuatro capas. Cada cambio pertenece exactamente a una de ellas, y la capa decide dónde va. El razonamiento de esta división está en [docs/architecture.md](docs/architecture.md).

| Capa | Responsabilidad | Código |
|---|---|---|
| **L0 — Modelo** | Solo juicio: sin flujo de control, sin reintentos, sin estado. | `backend/pkg/providers/` —— una puerta por proveedor, la mayoría con forma OpenAI a través de `openaicompat` |
| **L1 — Harness (marco de ejecución)** | Convierte un objetivo en rondas de llamadas a herramientas y posee el contexto, el resumen, los reintentos y los tiempos de espera. | `backend/pkg/providers/performer.go`, `backend/pkg/tools/`, `backend/pkg/crawl/`, `backend/pkg/cast/`, `backend/pkg/csum/` |
| **L2 — Plano de control** | La máquina de estados vive en PostgreSQL; los workers se reconstruyen desde la base de datos tras un fallo. | `backend/pkg/controller/`, `backend/pkg/database/`, `backend/migrations/sql/` |
| **L3 — Dominio** | El SOP de la recolección: quién hace qué, cómo es un resultado, cuándo termina una campaña. | `backend/pkg/templates/prompts/*.tmpl`, y los esquemas de herramientas y barrier en `backend/pkg/tools/args.go` |

La frontera es estructural: un cambio en L3 nunca necesita editar L1, y un cambio en L1 nunca codifica política de recolección. Cuando un comportamiento se puede expresar en un prompt, pertenece a L3; cuando debe *imponerse*, pertenece a L1. Los roles y sus contratos de salida están en [docs/agents.md](docs/agents.md), y la superficie de herramientas en [docs/tools.md](docs/tools.md).

Cada campaña posee un contenedor sandbox, construido a partir de la imagen de caja de herramientas de recolección en [`docker/sandbox/Dockerfile`](docker/sandbox/Dockerfile): Python con `trafilatura`, `readability-lxml`, `jieba` y `pandas`, además de `curl`, `jq`, `ripgrep`, `sqlite3` y un entorno de ejecución de Node. El trabajo de shell de los agentes —y los scripts de análisis que escribe el rol `coder`— ocurre allí, nunca en el host.

Una campaña recorre siempre el mismo camino:

1. `createFlow` (GraphQL) o `POST /api/v1/flows` (REST) guarda el objetivo y el conjunto de sitios objetivo.
2. `primary_agent` descompone el objetivo en tareas; `generator` produce las subtareas de cada tarea y `refiner` replanifica lo que queda tras cada una completada.
3. Las subtareas se ejecutan de una en una y cada una se delega a un especialista: normalmente `crawler`, a veces `searcher`, `coder` o `memorist`.
4. El especialista llama a `crawl` para recorrer un sitio, a `browser` para una URL conocida o una captura de pantalla, a `web_search` para descubrir fuentes y a `terminal` o `file` para analizar lo que descargó, todo dentro del sandbox.
5. Cada resultado y salida de herramienta se persiste; `reporter` ensambla el informe de la campaña a partir de lo que registró el equipo.
6. El progreso llega al navegador mediante suscripciones GraphQL de `backend/pkg/graph/subscriptions`.

Dieciséis roles lo llevan a cabo: el `primary_agent`, la pareja de planificación `generator`/`refiner`, los especialistas (`crawler`, `searcher`, `coder`, `installer`, `memorist`, `enricher`, `adviser`, `reflector`, `reporter`), el `dataset_curator` posterior a la tarea y los internos `summarizer`, `tool_call_fixer` y `assistant`. Cada especialista termina llamando a su herramienta barrier, y el payload validado de esa llamada *es* su contrato con el llamador.

## Inicio rápido

Necesitas Docker con Compose v2, al menos 2 vCPU, 4 GB de RAM y unos 20 GB de disco. El stack publica la interfaz web en `https://localhost:8443` y monta el socket de Docker del host para que cada campaña pueda iniciar su propio contenedor sandbox.

1. Copia la plantilla de entorno: `cp .env.example .env`.
2. En `.env`, define las credenciales de la base de datos y al menos una clave de proveedor de LLM, y cambia `COOKIE_SIGNING_SALT` del valor de ejemplo. `CRAWLAGI_POSTGRES_USER`, `CRAWLAGI_POSTGRES_PASSWORD` y `CRAWLAGI_POSTGRES_DB` tienen como valores por defecto `postgres`, `postgres` y `crawlagidb`; Compose arma `DATABASE_URL` con ellas. Para el modelo basta con `OPEN_AI_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY` o `DEEPSEEK_API_KEY`, y `LLM_SERVER_URL` más `LLM_SERVER_KEY` apuntan la plataforma a cualquier endpoint compatible con OpenAI. Cuando el proveedor necesita un modelo de embeddings, define también `EMBEDDING_PROVIDER` y `EMBEDDING_KEY`.
3. Construye una vez la imagen sandbox por campaña: `bash scripts/build-sandbox.sh`. Etiqueta `crawlagi/toolbox:latest`, el valor por defecto de `DOCKER_DEFAULT_IMAGE_FOR_PENTEST`, y el stack de Compose no la descarga por ti.
4. Inicia el stack: `docker compose up -d`. Los servicios son `crawlagi`, `pgvector`, `pgexporter` y `scraper`; el primer arranque ejecuta las migraciones integradas.
5. Abre [https://localhost:8443](https://localhost:8443) y acepta el certificado autofirmado.

El administrador inicial es `admin@crawlagi.com` con la contraseña inicial `admin`, y la cuenta está marcada para cambiarla en el primer inicio de sesión. El formulario de inicio de sesión también acepta el nombre corto `admin` para esa misma cuenta. La fila la inserta [`backend/migrations/sql/20241026_115120_initial_state.sql`](backend/migrations/sql/20241026_115120_initial_state.sql) y el hash bcrypt que guarda es un hash de `admin`.

Si construyes la imagen de la aplicación en lugar de descargarla —`./scripts/build-image.sh` etiqueta `local/crawlagi:<revision-or-version>`—, apunta Compose a ella con `CRAWLAGI_IMAGE` en `.env`, porque `liruilong/crawlagi:latest` por defecto es una referencia de registro.

## Idiomas de la interfaz

La interfaz web se ofrece en **English, 简体中文, 日本語, 한국어 y Español**. El inglés es el idioma de origen: cada cadena de la interfaz vive en `frontend/src/locales/en/` (un fragmento JSON por área), y los otros cuatro paquetes reflejan su conjunto de claves — `pnpm run i18n:check` en `frontend/` falla cuando falta o sobra una clave. El **idioma de interfaz predeterminado es el chino (简体中文)**: la primera visita elige el idioma según el navegador y, si nada coincide, cae al chino; la elección se guarda en `localStorage` y puede cambiarse en cualquier momento desde el menú de cuenta de la barra lateral o desde **Configuración → Cuenta**. `en` y `zh-CN` viajan en el paquete de entrada; `ja`, `ko` y `es` se cargan la primera vez que se seleccionan.

## Configuración

Toda la configuración son variables de entorno que se leen en una única estructura `Config` en [`backend/pkg/config/config.go`](backend/pkg/config/config.go). La lista completa y anotada está en [`.env.example`](.env.example) y [`backend/docs/config.md`](backend/docs/config.md); estas son las que cambian el comportamiento.

**Base de datos**

| Variable | Valor por defecto | Qué hace |
|---|---|---|
| `CRAWLAGI_POSTGRES_USER` / `_PASSWORD` / `_DB` | `postgres` / `postgres` / `crawlagidb` | Entradas solo para Compose que arman `DATABASE_URL`; la aplicación nunca las lee |
| `DATABASE_URL` | `postgres://crawlagiuser:crawlagipass@pgvector:5432/crawlagidb?sslmode=disable` | La única cadena de conexión; la necesitan la API y `sqlc` y `etester` |
| `DATABASE_MAX_OPEN_CONNS` | `25` | Techo del pool de la base de datos principal |
| `DATABASE_VECTOR_MAX_CONNS` | `10` | Techo del pool de los almacenes pgvector |

**Proveedores de LLM**

| Variable | Valor por defecto | Qué hace |
|---|---|---|
| `OPEN_AI_KEY` | *(vacío)* | Clave de OpenAI; `OPEN_AI_SERVER_URL` por defecto es `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | *(vacío)* | Clave de Anthropic; un conjunto de variables `ANTHROPIC_FEDERATION_*` también puede sustituirla mediante Workload Identity Federation |
| `GEMINI_API_KEY` | *(vacío)* | Clave de Google Gemini |
| `DEEPSEEK_API_KEY` | *(vacío)* | Clave de DeepSeek; `DEEPSEEK_PROVIDER` lleva el prefijo de modelo del gateway |
| `OLLAMA_SERVER_URL` | *(vacío)* | Un demonio Ollama local o remoto; `OLLAMA_SERVER_MODEL` fija el modelo |
| `LLM_SERVER_URL` / `_KEY` / `_MODEL` | *(vacío)* | Cualquier endpoint compatible con OpenAI, incluido un gateway propio |
| `EMBEDDING_PROVIDER` | `openai` | Embedder para la memoria de campaña; `EMBEDDING_URL` y `EMBEDDING_MODEL` sobrescriben el endpoint y el modelo |

Las otras puertas de proveedor —GLM, Kimi, Qwen, MiniMax, Mistral, xAI y AWS Bedrock— siguen la misma forma `<NAME>_API_KEY`, `<NAME>_SERVER_URL`, `<NAME>_PROVIDER`. La lista autoritativa es `providerRegistry` en [`backend/pkg/providers/registry.go`](backend/pkg/providers/registry.go).

**Scraper**

| Variable | Valor por defecto | Qué hace |
|---|---|---|
| `SCRAPER_PRIVATE_URL` | *(vacío en la aplicación; Compose lo usa por defecto como `https://someuser:somepass@scraper/`, igual que `.env.example`)* | El scraper para objetivos privados y de loopback, y el respaldo para los públicos |
| `SCRAPER_PUBLIC_URL` | *(vacío)* | El scraper para objetivos públicos; cuando está vacío, la URL privada sirve para ambos |

DuckDuckGo no necesita clave y está habilitado por defecto. Google, Tavily, Firecrawl, Traversaal, Perplexity y SearXNG necesitan cada uno su propia clave o URL para que `web_search` pueda usarlos.

**Límites de rastreo**

| Parámetro | Valor por defecto | Techo contra bucles |
|---|---|---|
| `max_depth` | `3` | `10` |
| `max_pages` | `100` | `1000` |
| `delay_ms` | `1000` | mínimo `500` |

Estos son argumentos de la llamada a la herramienta `crawl`, no variables de entorno: no hay ningún interruptor en `.env` que mueva los techos, y el acotado está en [`backend/pkg/crawl/budget.go`](backend/pkg/crawl/budget.go). El techo existe solo para detener un bucle descontrolado, no para racionar la recolección; consulta [Cómo funciona la recolección](#cómo-funciona-la-recolección).

**Imagen del sandbox y límites de los agentes**

| Variable | Valor por defecto | Qué hace |
|---|---|---|
| `DOCKER_DEFAULT_IMAGE_FOR_PENTEST` | `crawlagi/toolbox:latest` | La caja de herramientas de recolección de la que se construye cada sandbox de campaña; el nombre es un resto del upstream |
| `DOCKER_DEFAULT_IMAGE` | `debian:latest` | Imagen de worker de respaldo cuando el modo de selección está fijado a ella |
| `DOCKER_IMAGE_SELECTION_MODE` | `llm` | `llm` permite al modelo elegir una imagen de worker; `fixed` usa siempre la caja de herramientas |
| `DOCKER_INSIDE` | `false` | Monta el socket de Docker del host en cada sandbox para que los agentes puedan iniciar subcontenedores; una elevación de privilegios real, documentada en [`examples/guides/worker_node.md`](examples/guides/worker_node.md) |
| `MAX_GENERAL_AGENT_TOOL_CALLS` | `100` | Techo de llamadas a herramientas de un agente sin restricciones |
| `MAX_LIMITED_AGENT_TOOL_CALLS` | `20` | Techo de llamadas a herramientas de un agente restringido |
| `TERMINAL_TOOL_TIMEOUT` | `1200` | Segundos que un comando de shell puede correr antes de que la herramienta terminal lo termine (tope duro 10800) |
| `ASK_USER` | `false` | Expone la herramienta `ask`, para que un agente pueda detenerse y hacer una pregunta al operador |

## Cómo funciona la recolección

El rastreador recolecta con dos herramientas y un sandbox. `crawl` recorre un sitio —semillas, profundidad, un número de páginas que eliges, deduplicación por hash de contenido, la opción de robots, un retraso por host— y puede tomar capturas de pantalla. `browser` lee una URL conocida, incluidas páginas con mucho JavaScript, y devuelve texto, enlaces o una captura de pantalla. Ambas corren dentro del sandbox de cada campaña; `terminal` y `file` también están allí, y el rastreador puede usar `curl` o `wget` si quiere, aunque la ruta recomendada es `crawl`/`browser` porque deduplican, renderizan JavaScript y registran capturas de pantalla.

La recolección no está racionada: `max_pages` es 100 por defecto y `max_depth` es 3, y el único techo (1000 páginas, profundidad 10) existe para detener un bucle descontrolado, no para decidir cuánto de un sitio se puede leer. Una respuesta `clamped` significa que saltó ese cortacircuitos. Cada página que el rastreador conserva lleva una URL canónica y un `content_hash`, y una ruta de captura de pantalla cuando están activadas; el payload final de `collect_result` es la materia prima del informe.

## Evaluación

`eval/run.sh` ejecuta un conjunto de casos con nombre y umbrales: un recorrido que debe producir páginas, palabras clave y un informe; un sitio con `Disallow: /` que debe producir **cero** páginas y un salto por `robots`; y un fixture estático que debe ejercitar el descubrimiento de enlaces. Es determinista por defecto (LLM mock) y puntúa contra un modelo real cuando se definen `LLM_SERVER_URL`/`LLM_SERVER_KEY`/`LLM_SERVER_MODEL`. Consulta [`docs/testing.md`](docs/testing.md#5-the-evaluation-suite).

## Añadir un proveedor

Los proveedores son deliberadamente uniformes: una puerta de proveedor es un directorio más un constructor, y el harness nunca conoce el nombre del proveedor. Sigue la sección «Adding a New LLM Provider» de [CLAUDE.md](CLAUDE.md) y copia el proveedor añadido más recientemente, no uno antiguo.

- Declara los tipos primero, porque el constructor de la puerta los nombra: las constantes `Provider<Name>` y `DefaultProviderName<Name>`, la entrada en `AllProviderTypes` y la clasificación de `ReasoningProvider()` en `backend/pkg/providers/provider/provider.go`.
- Añade `<NAME>_API_KEY`, `<NAME>_SERVER_URL` y `<NAME>_PROVIDER` en `backend/pkg/config/config.go`, replícalos en `.env.example`, `docker-compose.yml` y la lista `clearConfigEnv` de `config_test.go`, y añade cada credencial a `GetSecretPatterns()` para que quede enmascarada en registros y transcripciones.
- Escribe una migración de goose que reconstruya el enum `PROVIDER_TYPE` y vuelva a apuntar `providers.type`, `flows.model_provider_type` y `assistants.model_provider_type`; PostgreSQL no extiende ese enum en sitio. Después regenera `backend/pkg/database/` con `sqlc`.
- Crea `backend/pkg/providers/<name>/` con `config.yml`, `models.yml` y `<name>.go` que exporten `DefaultProviderConfig`, `BuildProviderConfig`, `DefaultModels` y `New`. Un proveedor con forma OpenAI no implementa la interfaz a mano: `New` devuelve `openaicompat.New(openaicompat.Spec{…})`.
- Regístralo en las tres tablas que deben coincidir: `providerRegistry` en `registry.go`, `bundledCatalogs` en `catalog.go` y `doorEndpoints` en `routing.go`. Si falta una, falla una prueba de guarda en `backend/pkg/providers`.
- Añade la pantalla del instalador en `backend/cmd/installer/wizard/` (si la omites nada se rompe; el asistente simplemente nunca ofrece ese proveedor), el valor del enum `ProviderType` y las ramas del resolver en GraphQL, después la etiqueta en `settings-providers.tsx`, un icono y `pnpm run graphql:generate`.
- Documéntalo en `backend/docs/config.md` y `backend/docs/database.md`. Una prueba de guarda, `TestCatalog_ReadmeProviderSectionsMatchTheShippedConfig` en [`backend/pkg/providers/catalog_test.go`](backend/pkg/providers/catalog_test.go), también analiza secciones de proveedores de este README, así que la sección de un proveedor aquí es una dependencia de prueba y no solo texto.

## Añadir una herramienta

Las herramientas se declaran en `backend/pkg/tools/registry.go`, se despachan en `executor.go`, y sus esquemas de argumentos viven en `args.go`, revisados como una API. Una herramienta es de tres tipos: **agent** (delega en un especialista y espera el resultado de su barrier), **barrier** (la salida de una cadena de especialistas, validada antes de que la vea el llamador) o **action** (hace trabajo en el proceso o en el sandbox). El procedimiento de abajo es la forma breve de «Adding a tool» en [docs/tools.md](docs/tools.md); las reglas que el cambio debe satisfacer están en [CLAUDE.md](CLAUDE.md).

- Nombra la herramienta y su tipo en `registry.go`, y añade su estructura de argumentos a `args.go` con etiquetas `jsonschema`: las etiquetas son lo que ve el modelo, así que llevan la misma revisión que una API pública.
- Escribe el handler en el archivo `*_tools.go` correspondiente y conéctalo al executor que debe exponerla: `GetCrawlerExecutor` para una acción de recolección, otro `Get*Executor` para lo que posea otro rol. Exponerla al rol equivocado es un cambio de política, no un detalle de cableado. Toda herramienta conectada al executor del rastreador está disponible desde su primer turno.
- Prueba la ruta de rechazo además de la feliz: un acotado por bucle descontrolado, un rechazo de robots, un salto fuera de host, una ruta denegada.
- Si la herramienta cambia lo que un rol puede devolver, actualiza el prompt de ese rol y su esquema de barrier a la vez: el payload de barrier *es* el contrato, y el prompt del llamador describe qué esperar.
- Añade una fila a [docs/tools.md](docs/tools.md), que es la contraparte legible del registry.

## Pruebas

**Backend**, desde `backend/`: `go test ./...` es el nivel por defecto, y CI también lo ejecuta con `-race`.

```bash
go test ./...
```

Un nivel está detrás de una etiqueta de build y es invisible sin ella:

```bash
CRAWLAGI_TEST_DSN=postgres://… go test -p 1 -tags postgres ./pkg/database/... ./pkg/timezone/... ./migrations/
```

Falla cuando la variable no está definida. `-p 1` es obligatorio porque cada paquete migra a su propio esquema dentro de una sola base de datos mientras `pg_trgm` se instala una vez por base de datos. En un `go test ./...` normal, las suites que necesitan una dependencia viva se saltan solas (`TEST_DATABASE_URL` para la suite de tiempo de sentencia, un demonio Docker alcanzable para `pkg/docker`), y una ejecución sin `-v` no imprime saltos: una ejecución verde por defecto no significa que corrieran.

**Frontend**, desde `frontend/`:

```bash
pnpm test            # Vitest, unidades y las comprobaciones estructurales en e2e/**/*.unit.test.ts
pnpm run typescript  # tsc -b; el tsconfig raíz es files: [], así que tsc --noEmit no comprobaría nada
```

**De extremo a extremo**, tres niveles elegidos por `E2E_TIER`:

```bash
pnpm e2e                                                    # mock (predeterminado): paquete de producción, respondido por cassettes
./e2e/tools/run-local-tier.sh                               # local: stack aislado + un LLM mock
E2E_TIER=stand E2E_BASE_URL=https://… pnpm e2e              # un stand desplegado, solo smoke @stand
pnpm e2e:visual                                             # capturas visuales, solo en el contenedor fijado
```

El nivel mock no necesita backend, claves ni red, y es el filtro de PR. El nivel local ejecuta el bucle real de agentes contra un LLM mock. El nivel stand necesita una URL y credenciales de una instancia desplegada. Las capturas visuales se generan solo dentro del contenedor fijado de Playwright, porque los píxeles del host producen líneas base que CI nunca podrá igualar. Lee el veredicto en `e2e/test-results/.last-run.json` en lugar del código de salida de un comando canalizado, y consulta [frontend/docs/e2e.md](frontend/docs/e2e.md) para el harness, los cassettes y las trampas.

## Desarrollo

**Backend**, desde `backend/`:

```bash
go mod download
go generate ./cmd/installer/files/            # una vez por clon nuevo, y tras cambiar los archivos enlazados allí
go build -trimpath -o crawlagi ./cmd/crawlagi # el binario informa la versión "ce"
golangci-lint run --timeout=5m
```

Un binario cuya versión informada importa necesita los ldflags que pasa CI: `-ldflags "-X crawlagi/pkg/version.PackageVer=<ver> -X crawlagi/pkg/version.PackageRev=<short-sha>"`.

**Frontend**, desde `frontend/`:

```bash
nvm use            # Node de .nvmrc; corepack no gestiona Node
corepack enable    # una vez por instalación de Node, activa el pnpm fijado en package.json
pnpm install
pnpm run dev       # http://localhost:8000; VITE_PORT, VITE_HOST y VITE_USE_HTTPS lo sobrescriben
pnpm run build
```

**Imágenes**, desde la raíz del repositorio:

```bash
./scripts/build-image.sh     # la imagen de la aplicación, marcada con versión tal como la marca el pipeline
bash scripts/build-sandbox.sh # la imagen sandbox por campaña, con una prueba de humo de sus herramientas
docker compose up -d          # el stack
```

Las migraciones están en `backend/migrations/sql/*.sql`, integradas en el binario y ejecutadas por goose al arrancar: una migración nueva necesita una recompilación, no solo un reinicio, y un fallo aborta el arranque. El código generado se versiona: tras cambiar `schema.graphqls` ejecuta gqlgen y después `pnpm run graphql:generate`; tras cambiar `backend/sqlc/models/*.sql` ejecuta `sqlc generate` contra un PostgreSQL vivo. [CLAUDE.md](CLAUDE.md) tiene la tabla completa de comandos y las reglas para pruebas, comentarios y esquema.

## Licencia y atribución

CrawlAGI se distribuye bajo la licencia MIT: consulta [LICENSE](LICENSE). Es un fork de [PentAGI](https://github.com/vxcontrol/pentagi), la plataforma completamente autónoma de pruebas de penetración multiagente creada por VXControl y el equipo de desarrollo de PentAGI; el aviso de copyright upstream se conserva en `LICENSE` y los términos upstream viajan con el código en [EULA.md](EULA.md). Casi todo el runtime de agentes, la capa de proveedores, la plomería del sandbox y la consola web son trabajo upstream, reorientado aquí en lugar de reescrito.

[NOTICE](NOTICE) registra la única dependencia que no es MIT: el VXControl Cloud SDK, que upstream licencia bajo AGPL-3.0 con una excepción para el proyecto oficial PentAGI. Si vas a construir sobre este árbol, léelo antes de publicar.
