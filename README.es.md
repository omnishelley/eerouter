<h1 align="center">eeRouter</h1>

<p align="center">
  <strong>Enrutador de IA empresarial sencillo</strong><br />
  Pasarela de IA y consola de administración autoalojadas y de código abierto para API compatibles con OpenAI y Anthropic.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-green.svg" alt="MIT License" /></a>
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" alt="Go 1.22+" />
  <img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white" alt="Vue 3" />
  <img src="https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white" alt="MySQL 8" />
  <img src="https://img.shields.io/badge/Redis-4+-DC382D?logo=redis&logoColor=white" alt="Redis 4+" />
</p>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.zh-CN.md">简体中文</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.ru.md">Русский</a> ·
  <strong>Español</strong> ·
  <a href="README.ar.md">العربية</a> ·
  <a href="README.ja.md">日本語</a> ·
  <a href="README.ko.md">한국어</a>
</p>

<p align="center">
  <a href="#qué-es-eerouter">Qué es eeRouter</a> ·
  <a href="#funciones-principales">Funciones</a> ·
  <a href="#casos-de-uso">Casos de uso</a> ·
  <a href="#inicio-rápido">Inicio rápido</a> ·
  <a href="#configuración">Configuración</a> ·
  <a href="#referencia-de-la-api">Referencia de la API</a> ·
  <a href="#contribución">Contribución</a>
</p>

---

## Qué es eeRouter

**eeRouter** es una pasarela de enrutamiento de IA y consola de administración autoalojadas, inspiradas en OpenRouter y LiteLLM pero construidas desde cero con un **backend en Go 1.22** y un **frontend en Vue 3 (TypeScript)**.

Desacopla las **cuentas virtuales + modelos virtuales** de las **cuentas reales + modelos reales**:

- Los clientes solo disponen de una **API key virtual** emitida por eeRouter (`ee-...`), una única **BaseURL** y un **ID de modelo virtual**.
- eeRouter enruta cada solicitud a un modelo real según tu estrategia de enrutamiento o tus reglas personalizadas, conmuta automáticamente por error cuando un upstream falla y registra el uso, el contenido de las solicitudes y las respuestas.
- Las API keys reales del upstream nunca abandonan el servidor y nunca las devuelve la API de administración.

```
Cliente  →  {BaseURL}/v1/chat/completions  |  {BaseURL}/v1/messages
              │
              ▼
        Pasarela de eeRouter
        ├── búsqueda de cuenta virtual / modelo virtual
        ├── motor de reglas + estrategia de enrutamiento (prioridad / ponderada / round robin / menor latencia)
        ├── conmutación por error + enfriamiento
        ├── traducción de cabeceras de protocolo, extracción de uso, transmisión directa de SSE
        └── registros de uso + captura de solicitud/respuesta (estándar: Redis → MySQL; lite: SQLite local, sin registros de caché)
              │
              ▼
        Cuentas reales (BaseURL de OpenAI / BaseURL de Anthropic)
```

**Stack tecnológico**

| Capa | Tecnología |
| --- | --- |
| Backend | Go 1.22, biblioteca estándar `net/http` (sin framework web); admite el modo estándar (MySQL + Redis) y el modo lite (SQLite, sin Redis) |
| Frontend | Vue 3, TypeScript, Vite (sistema de diseño propio, sin biblioteca de UI pesada) |
| Almacenamiento | estándar: MySQL 8 para los datos de negocio, el uso y la caché persistida; Redis 4+ para sesiones, estado en tiempo de ejecución del enrutamiento y la cola de caché pendiente. lite: un archivo SQLite local para datos de negocio y uso (las sesiones y el estado en tiempo de ejecución del enrutamiento residen en la memoria del proceso); sin registros de caché |
| Despliegue | Un único binario que sirve tanto la API como la SPA, o Docker Compose |

---

## Por qué eeRouter

Gestionar llamadas a LLM entre proveedores y equipos se complica rápidamente: formatos de API distintos, API keys dispersas entre servicios, sin conmutación por error y sin visibilidad de lo que se envía o se gasta.

eeRouter lo resuelve en un único servicio ligero y autoalojado:

- **Una pasarela, dos protocolos** — acepta OpenAI Chat Completions y Anthropic Messages de los clientes, y reenvía cada solicitud en su formato nativo al upstream correcto.
- **Virtualiza el acceso** — emite cuentas y API keys virtuales independientes por equipo o aplicación sin compartir las API keys reales del upstream.
- **Enrutamiento inteligente** — enruta por prioridad, peso, round robin, latencia o expresiones seguras de reglas personalizadas.
- **Conmutación por error automática** — cuando un upstream devuelve un error o alcanza el límite de velocidad, pasa al siguiente candidato y enfría la asignación que falló.
- **Observabilidad completa** — registros de uso por solicitud, paneles y estadísticas de uso en cuatro dimensiones; el modo estándar también admite la captura opcional de solicitudes y respuestas para auditoría y depuración.
- **Consola y API multilingües** — Inglés (por defecto), 中文, Français, Русский, Español, العربية, 日本語 y 한국어. El idioma de la interfaz se puede cambiar en la página de inicio de sesión y dentro de la consola; los mensajes de la API del backend siguen la misma preferencia `Accept-Language`, con inglés por defecto y como respaldo.
- **Huella reducida** — backend con la biblioteca estándar de Go, un único binario estático y MySQL + Redis que probablemente ya ejecutas; o elige el modo lite con un solo archivo SQLite local y sin servicios externos.

---

## Funciones principales

### Entidades

| Entidad | Descripción | Campos clave |
| --- | --- | --- |
| Cuenta virtual | Punto de entrada de cara al cliente, propiedad de un equipo o aplicación | Nombre, API key (`ee-` + 32 caracteres alfanuméricos), descripción, habilitada |
| Modelo virtual | Pertenece a una cuenta virtual; es el valor de `model` que envían los clientes | ID de modelo, ventana de contexto (por defecto 1.000.000), tokens máximos de salida (por defecto 128.000), modo/estrategia/reglas de enrutamiento |
| Cuenta real | Credenciales del proveedor upstream | Nombre, API key, BaseURL de OpenAI + interruptor de formato, BaseURL de Anthropic + interruptor de formato |
| Modelo real | Modelo upstream invocable bajo una cuenta real | ID del modelo upstream, ventana de contexto, tokens máximos de salida |
| Asignación | Modelo virtual ↔ modelo real (de muchos a muchos) | Prioridad (los valores menores se prueban primero), peso, habilitada |

**Formatos de interfaz y BaseURLs**

| Protocolo del cliente | BaseURL virtual unificada | Ruta añadida | Campo de la cuenta real usado en el upstream |
| --- | --- | --- | --- |
| OpenAI Chat Completions | `{public_base_url}/v1` | `/chat/completions` | `openai_base_url` + `/chat/completions` |
| Anthropic Messages | `{public_base_url}` | `/v1/messages` | `anthropic_base_url` + `/v1/messages` (o `/messages` cuando la BaseURL ya termina en `/v1`) |

### Pasarela y enrutamiento

- **Compatibilidad de protocolo**
  - `POST /v1/chat/completions` → se reenvía a la BaseURL de OpenAI de la cuenta real + `/chat/completions`
  - `POST /v1/messages` → se reenvía a la BaseURL de Anthropic de la cuenta real + `/v1/messages` (o `/messages` cuando la BaseURL ya termina en `/v1`)
  - `GET /v1/models` → lista los modelos virtuales habilitados para la cuenta virtual que realiza la llamada
  - CORS habilitado para clientes basados en navegador
- **Autenticación**: `Authorization: Bearer ee-xxx` o `x-api-key: ee-xxx`; la API key virtual nunca se envía al upstream.
- **Reescritura de solicitudes**: reemplaza `model` por el ID del modelo real, sustituye la cabecera de autenticación por la API key de la cuenta real y conserva las demás cabeceras (p. ej. `anthropic-beta`) y parámetros.
- **Streaming**: SSE se transmite fragmento a fragmento y se hace flush de inmediato. Para el streaming de OpenAI, `stream_options.include_usage=true` se añade automáticamente para obtener el uso real de tokens.

### Estrategias de enrutamiento y reglas personalizadas

Cada modelo virtual tiene un `routing_mode`:

- `preset` — aplica una estrategia a todas las asignaciones habilitadas que admiten el protocolo de la solicitud.
- `rules` — evalúa las reglas de arriba abajo; gana la **primera regla que coincide**. Los objetivos de la regla se prueban en el orden de selección. Cuando `rule_fallback=true`, las asignaciones disponibles restantes se añaden usando la estrategia predeterminada; cuando es `false`, solo se prueban los objetivos de la regla. Si ninguna regla coincide, se usan todas las asignaciones disponibles con la estrategia predeterminada.

Estrategias integradas:

| Estrategia | Comportamiento |
| --- | --- |
| `priority` | Prueba las asignaciones por prioridad ascendente (desempate por ID de asignación). Predecible y la más utilizada. |
| `weighted` | Ordenación aleatoria sin reemplazo según el peso; un peso mayor implica una mayor probabilidad de probarse primero. |
| `round_robin` | Rota la primera opción por modelo virtual usando un cursor almacenado en Redis. |
| `least_latency` | Prefiere la asignación con la menor latencia media reciente; las asignaciones sin medición se prueban primero. La latencia se registra con una EWMA en Redis (`gateway.latency_ewma_alpha`) con un TTL de 1 hora. |

Expresiones de reglas personalizadas (analizadas de forma segura, sin `eval`):

- Variables: `tokens` (tokens de entrada estimados), `max_output_tokens`, `stream`, `has_tools`, `has_images`, `message_count`, `protocol` (`openai` / `anthropic`), `user`, `model`
- Funciones: `header("x-name")`, `contains(a, b)`, `startsWith(a, b)`, `lower(a)`, `len(a)`
- Operadores: `and` / `or` / `not` (también `&&` / `||` / `!`), `==` `!=` `>` `>=` `<` `<=`, `contains` / `startsWith` como operadores infijos
- Ejemplos: `tokens > 128000`, `tokens > 100000 and has_tools`, `protocol == "anthropic"`, `header("x-route") == "fast"`, `user contains "vip"`

Las reglas se validan en el backend al guardarse (sintaxis, variables/funciones, propiedad de los objetivos). La página del modelo virtual incluye una **vista previa de la ruta** que simula un contexto de solicitud (protocolo, tokens, stream, herramientas, imágenes, cabeceras, etc.) y muestra la regla coincidente y el orden de candidatos sin realizar una llamada real ni avanzar el cursor de round-robin.

### Conmutación por error y enfriamiento

- Los candidatos se prueban en orden. Ante errores de red/conexión, errores al leer la respuesta o respuestas del upstream `401` `403` `404` `408` `409` `425` `429` y `5xx`, eeRouter prueba el siguiente candidato y enfría la asignación que falló (`gateway.cooldown_seconds`, por defecto 30 segundos, almacenado en Redis con un prefijo de clave).
- Las asignaciones en enfriamiento se omiten primero; si todos los candidatos están en enfriamiento, se prueban todos igualmente en orden.
- Los errores de solicitud como `400` `413` `415` `422` se devuelven tal cual desde el upstream y no activan la conmutación por error.
- Las solicitudes sin streaming pueden conmutar por error por completo antes de escribir la respuesta. Las solicitudes en streaming dejan de cambiar una vez que el upstream devuelve 2xx y se escriben las cabeceras de respuesta.
- Si fallan todos los candidatos, se devuelve la última respuesta de error del upstream; si todos fallaron con errores de red, se devuelve un 502 adecuado para el protocolo.

### Captura de solicitudes y respuestas (caché de auditoría — solo modo estándar)

Esta «caché» es un **archivo de los cuerpos de solicitud y respuesta** para auditoría, inspección de reproducciones y resolución de problemas; no se usa para responder a llamadas de modelo.

> El modo lite no proporciona registros de caché: la consola oculta la entrada Registros de caché y `/api/cache/*` devuelve 404.

```
filtros de coincidencia → escritura en la cola de Redis (SET EX + índice ZSET) → volcado por lotes periódico/manual a MySQL → limpieza automática una vez superada la retención
```

- Claves de Redis (con prefijo `redis.key_prefix`): `cache:item:{id}`, `cache:index`.
- Una tarea en segundo plano vuelca la cola a MySQL cada `flush_interval_seconds` (por defecto 30 s) en lotes de `batch_size`. Las escrituras usan `INSERT IGNORE` y se confirman solo después del éxito, de modo que una caída ni pierde ni duplica registros. También se intenta un volcado durante el apagado ordenado.
- La página **Registros de caché** combina los registros pendientes de Redis con los registros persistidos en MySQL (primero los pendientes) y admite «Volcar ahora» de forma manual.
- Configuración de captura (editable en la consola, almacenada en la tabla `settings` de MySQL):
  - interruptor principal, capturar cuerpo de solicitud, capturar cuerpo de respuesta, solo solicitudes correctas
  - filtros: cuentas virtuales, modelos virtuales, palabra clave de contenido (coincidencia de subcadena sin distinguir mayúsculas/minúsculas en solicitud/respuesta), tokens totales mín./máx.
  - `ttl_seconds` (60 s–30 días, por defecto 86400), `retention_days` (0 = para siempre, por defecto 30)
  - `flush_interval_seconds`, `batch_size`, `max_body_bytes` (por defecto 256 KB; los cuerpos más grandes se truncan y se marcan), `queue_max_items`
- Los fallos de captura se registran como advertencias y nunca afectan al proxy ni a la contabilidad de uso.

### Estadísticas de uso

- Cada llamada válida que llega a un modelo virtual (exitosa o con fallo definitivo) escribe una fila en `usage_records`: ID de solicitud, cuenta/modelo virtual, cuenta/modelo real, protocolo, éxito, código de estado, tokens de entrada/salida/totales, latencia, tiempo hasta el primer token, intentos y mensaje de error.
- Contabilidad de tokens:
  - OpenAI sin streaming: `usage.prompt_tokens / completion_tokens`; streaming: el último fragmento que incluye `usage` (con `include_usage` habilitado automáticamente).
  - Anthropic sin streaming: `usage.input_tokens / output_tokens`, incluidos `cache_creation_input_tokens` y `cache_read_input_tokens` en los tokens de entrada; streaming: agregados a partir de `message_start` y `message_delta`.
  - Si el upstream omite el uso, la pasarela lo estima (ASCII ≈ 4 caracteres/token, no ASCII ≈ 1,33 caracteres/token, imágenes ≈ 1000 tokens de entrada).
- Página **Resumen**: KPI con comparación con el periodo anterior, tendencia diaria de tokens (gráfico/tabla con navegación por teclado y tooltips), distribución de protocolos, Top 5 de modelos virtuales / modelos reales / cuentas reales, solicitudes recientes y una guía de incorporación en tres pasos cuando todavía no hay tráfico.
- Página **Estadísticas de uso**: cuatro dimensiones (cuenta virtual, modelo virtual, cuenta real, modelo real), rangos de fechas arbitrarios y búsqueda por palabra clave, fila de totales y barras de participación de tokens. También permite limpiar registros de uso anteriores a una fecha elegida para todos los registros o para una entidad de una dimensión — primero se muestra cuántos registros coinciden y luego se confirma la eliminación permanente; la configuración de cuentas y modelos no se ve afectada.
- La agregación diaria usa `server.stats_utc_offset_hours` (por defecto +8).

### Consola de administración

| Página | Capacidades |
| --- | --- |
| Iniciar sesión | Inicio de sesión de administrador con cookie de sesión HttpOnly (almacenada en Redis en modo estándar y en la memoria del proceso en modo lite); selector de idioma de la interfaz |
| Resumen | KPI, tendencia de tokens, distribución de protocolos, Top 5, solicitudes recientes, pasos de incorporación |
| Cuentas virtuales | Mostrar/copiar la BaseURL compartida, búsqueda, crear/editar, generar/rotar API key, revelar/copiar, habilitar/deshabilitar, eliminar |
| Modelos virtuales | Búsqueda/filtro por cuenta, crear/editar/habilitar/deshabilitar/eliminar, abrir la configuración de enrutamiento |
| Detalle del modelo virtual | Modo de enrutamiento (estrategia fija / reglas personalizadas), cuatro estrategias, editor de reglas con preajustes, selector ordenado de objetivos, interruptor de respaldo, edición en línea de la prioridad/peso/habilitado de la asignación, vista previa de la ruta con motivos de exclusión, protección contra cambios sin guardar |
| Cuentas reales | Crear/editar/habilitar/deshabilitar/eliminar; configurar formatos de OpenAI y Anthropic, BaseURLs y vista previa de la URL final |
| Modelos reales | Búsqueda/filtro por cuenta, crear/editar/habilitar/deshabilitar/eliminar; preajustes de contexto y de salida máxima |
| Registros de caché | Estado de captura y resumen de la cola, filtros (búsqueda, protocolo, resultado, origen, fecha), lista paginada, panel de detalle con JSON formateado / SSE sin procesar, volcado manual, panel de configuración de captura (solo modo estándar) |
| Estadísticas de uso | Cuatro dimensiones, rangos de fechas rápidos/personalizados, búsqueda por palabra clave, fila de resumen y participación de tokens |
| Información del sistema | BaseURLs unificadas, estado en tiempo de ejecución (MySQL/Redis en modo estándar, SQLite en modo lite), ubicación de la configuración, reglas de reenvío, ejemplos de curl de OpenAI/Anthropic |

La interfaz es adaptable (la barra lateral se convierte en un panel deslizante en pantallas estrechas, desplazamiento horizontal de las tablas), admite estilos de foco con teclado y `prefers-reduced-motion`, y mantiene el diseño de la consola de izquierda a derecha en todos los idiomas mientras representa el texto árabe con el orden bidireccional correcto de derecha a izquierda.

**Idiomas de interfaz admitidos**: Inglés (por defecto), 简体中文, Français, Русский, Español, العربية, 日本語, 한국어. Cambia el idioma desde el selector de la página de inicio de sesión o en la barra lateral/encabezado móvil de la consola. La elección se guarda en el navegador. La consola también envía el idioma seleccionado como `Accept-Language`, por lo que la validación del backend y los mensajes de error de la API también se localizan (los mensajes sin traducir recurren al inglés).

### Postura de seguridad

- Las API keys de las cuentas reales se almacenan en el servidor y nunca las devuelve la API de administración ni se muestran en la consola.
- Las cookies de sesión de administrador son `HttpOnly`, `SameSite=Lax` y `Secure` cuando se sirven a través de HTTPS / cabeceras de proxy confiables.
- Las expresiones de reglas personalizadas se analizan con un analizador diseñado específicamente; no hay evaluación dinámica de código.
- Las API keys virtuales se generan con aleatoriedad criptográfica (`ee-` + 32 caracteres alfanuméricos) y pueden rotarse en cualquier momento (las claves anteriores dejan de ser válidas de inmediato).

---

## Casos de uso

- **Enrutamiento multiproveedor** — expone un único endpoint compatible con OpenAI y/o compatible con Anthropic a las aplicaciones mientras enruta a distintos upstreams según el modelo o la regla de solicitud.
- **Aislamiento de equipos / inquilinos** — asigna a cada equipo o aplicación su propia cuenta virtual y API key; revoca o rota claves sin tocar las credenciales reales del proveedor.
- **Control de costes y fiabilidad** — prefiere modelos más económicos o más rápidos por defecto, recurre a modelos premium en caso de fallo y enruta solicitudes de contexto largo o de llamadas a herramientas a modelos especializados.
- **Alta disponibilidad con conmutación por error** — configura varias cuentas reales/asignaciones con estrategias de prioridad o ponderadas para superar límites de velocidad e interrupciones del upstream.
- **Auditoría y depuración** — captura los cuerpos de solicitud/respuesta de forma selectiva (por ejemplo, solo solicitudes fallidas, cuentas concretas o coincidencias de palabras clave) e inspecciónalos en la consola.
- **Visibilidad del uso** — realiza un seguimiento de solicitudes, tokens, tasa de éxito y latencia por equipo, modelo o upstream sin crear tu propia canalización de facturación/registros.
- **Migración gradual** — pasa de un proveedor o modelo a otro por regla o prioridad, manteniendo sin cambios el código de tus clientes.

---

## Inicio rápido

### Opción 0 — Descargar y ejecutar (recomendado para una prueba rápida)

No requiere Go, Node.js, MySQL ni Redis: descarga el paquete de tu plataforma, extráelo y ejecuta el script de inicio. En el primer arranque se abre el asistente de configuración (modo lite con archivo SQLite local por defecto) y después el navegador se abre automáticamente.

**Instalación con un solo comando (Linux / macOS):**

```bash
curl -fsSL https://raw.githubusercontent.com/omnishelley/eerouter/main/scripts/install.sh | sh
cd ~/.local/share/eerouter && ./start.sh
```

**Descarga manual**: obtén `eerouter-<versión>-<so>-<arquitectura>.tar.gz` (Linux/macOS) o `.zip` (Windows) desde [GitHub Releases](https://github.com/omnishelley/eerouter/releases/latest):

- **Linux / macOS**: extrae y ejecuta `./start.sh` (si no tiene permisos de ejecución, ejecuta antes `chmod +x start.sh eerouter`).
- **Windows**: extrae y haz doble clic en `start.bat`.
- **macOS muestra «no se puede verificar al desarrollador»**: ejecuta `xattr -d com.apple.quarantine ./eerouter` y vuelve a intentarlo (la instalación con el script anterior no se ve afectada).

> El modo lite no ofrece registro de caché de peticiones/respuestas y solo admite una instancia; para producción usa Docker Compose (modo standard) o la imagen precompilada `ghcr.io/omnishelley/eerouter:latest`. Las sumas de verificación se publican en `checksums.txt` de cada Release.

### Opción A — Docker Compose (recomendado)

Requisitos: Docker y Docker Compose v2.

```bash
git clone https://github.com/omnishelley/eerouter.git
cd eerouter
docker compose up -d --build
```

Esto inicia MySQL 8, Redis 7 y eeRouter en <http://localhost:8011>.

Credenciales de administrador por defecto: `admin` / `eerouter123` (cambia `EEROUTER_ADMIN_PASSWORD` en `docker-compose.yml` para cualquier despliegue que no sea local).

### Opción B — Ejecutar desde el código fuente

Requisitos:

- Go 1.22+
- Node.js 20+ (con npm)
- MySQL 8 y Redis 4+ (solo modo estándar; el modo lite solo necesita un archivo SQLite local y ningún servicio externo)

1. Prepara el archivo de configuración. Puedes iniciar el servidor directamente: si falta `config.yaml`, se ejecuta en la terminal un **asistente de configuración interactivo por línea de comandos** que solicita el modo de ejecución (estándar/lite, por defecto estándar), la dirección de escucha, las credenciales de administrador y la configuración de almacenamiento correspondiente (MySQL + Redis con comprobaciones de conectividad, o una ruta de archivo SQLite), escribe `config.yaml` y, a continuación, continúa con el inicio. Como alternativa, copia `config.example.yaml` como `config.yaml` y edítalo, o sobrescríbelo con variables de entorno `EEROUTER_*` (`config.yaml` contiene credenciales y está en `.gitignore`). Ejemplo manual:

```yaml
server:
  listen: ":8011"
  public_base_url: "auto"     # establece una URL fija en producción, p. ej. https://router.example.com
  dist_dir: "./web/dist"
admin:
  username: "admin"
  password: "eerouter123"     # cámbiala
mysql:
  host: "127.0.0.1"
  port: 3306
  user: "root"
  password: "123456"
  database: "eerouter"
redis:
  host: "127.0.0.1"
  port: 6379
  password: ""
  key_prefix: "eerouter:"
```

La base de datos `eerouter` y todas las tablas se crean automáticamente en el primer inicio.

2. Instala las dependencias, compila y ejecuta:

```bash
make deps      # go mod download + npm install
make build     # compila web/dist y backend/bin/eerouter
make run       # inicia el servidor en :8011
```

O paso a paso:

```bash
cd web && npm install && npm run build && cd ..
cd backend && go build -o bin/eerouter ./cmd/eerouter && cd ..
./backend/bin/eerouter -config config.yaml
# O ejecutar en segundo plano con nohup: nohup ./backend/bin/eerouter -config config.yaml > eerouter.log 2>&1 & echo $! > eerouter.pid
```

Abre <http://localhost:8011> e inicia sesión con la cuenta de administrador de `config.yaml`.

Modo de desarrollo con recarga en caliente del frontend:

```bash
# Terminal 1 — backend en :8011
make dev-backend
# Terminal 2 — Vite en :5173 (redirige /api y /v1 a 127.0.0.1:8011)
make dev-web
```

---

### Opción C — Modo lite simplificado (SQLite, sin Redis)

Para despliegues ligeros de instancia única sin MySQL ni Redis:

- Usa un archivo SQLite local (modo WAL) creado automáticamente en el primer inicio;
- La captura de caché de solicitudes/respuestas no está disponible (la consola la oculta y `/api/cache/*` devuelve 404);
- Las sesiones de administrador y el estado en tiempo de ejecución del enrutamiento (cursores de round-robin, EWMA de latencia, enfriamientos) residen en la memoria del proceso y se restablecen al reiniciar; no se comparten entre instancias;
- Por lo demás, el enrutamiento, la conmutación por error, las estadísticas de uso y las funciones de administración son idénticos al modo estándar.

Configura en `config.yaml` (o `EEROUTER_MODE=lite`, `EEROUTER_SQLITE_PATH=./eerouter.db`):

```yaml
mode: "lite"
sqlite:
  path: "./eerouter.db"
admin:
  username: "admin"
  password: "eerouter123"     # cámbiala
```

El asistente de configuración interactivo también pregunta por el modo y omite las preguntas de MySQL/Redis cuando se elige `lite`.

## Primera ruta en 3 minutos

Después de iniciar sesión:

1. **Cuentas reales → Nueva** — introduce la API key del upstream, la BaseURL de OpenAI (normalmente termina en `/v1`) y/o la BaseURL de Anthropic (URL raíz del servicio), y habilita el formato o formatos de protocolo correspondientes.
2. **Modelos reales → Nuevo** — elige la cuenta real e introduce un ID de modelo upstream (p. ej. `gpt-4.1`, `claude-sonnet-4-5`), con la ventana de contexto y los tokens máximos de salida (por defecto 1.000.000 / 128.000).
3. **Cuentas virtuales → Nueva** — eeRouter genera automáticamente una API key `ee-`.
4. **Modelos virtuales → Nuevo** — elige la cuenta virtual e introduce el ID de modelo que usarán los clientes (p. ej. `smart-chat`). Se te lleva automáticamente a la página de configuración de enrutamiento.
5. En la página de enrutamiento, **Añadir asignación** (selecciona uno o más modelos reales), ajusta la prioridad/peso, elige una estrategia o escribe reglas personalizadas y valida el orden de los candidatos con **Vista previa de la ruta**.
6. Realiza una llamada desde un cliente:

```bash
# Formato OpenAI — BaseURL = http://localhost:8011/v1
curl http://localhost:8011/v1/chat/completions \
  -H "Authorization: Bearer ee-your-virtual-key" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","messages":[{"role":"user","content":"Hello!"}]}'

# Formato Anthropic — BaseURL = http://localhost:8011
curl http://localhost:8011/v1/messages \
  -H "x-api-key: ee-your-virtual-key" \
  -H "anthropic-version: 2023-06-01" \
  -H "Content-Type: application/json" \
  -d '{"model":"smart-chat","max_tokens":1024,"messages":[{"role":"user","content":"Hello!"}]}'
```

Con SDK:

```python
# SDK de OpenAI
from openai import OpenAI

client = OpenAI(base_url="http://localhost:8011/v1", api_key="ee-your-virtual-key")
resp = client.chat.completions.create(
    model="smart-chat",
    messages=[{"role": "user", "content": "Hello!"}],
)
print(resp.choices[0].message.content)
```

```python
# SDK de Anthropic
import anthropic

client = anthropic.Anthropic(base_url="http://localhost:8011", api_key="ee-your-virtual-key")
msg = client.messages.create(
    model="smart-chat",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Hello!"}],
)
print(msg.content[0].text)
```

---

## Configuración

Toda la configuración reside en `config.yaml`; las variables de entorno (`EEROUTER_*`) sobrescriben el archivo. Reinicia el backend después de cambiar la configuración.

| Clave | Por defecto | Descripción |
| --- | --- | --- |
| `mode` | `standard` | Modo de ejecución: `standard` usa MySQL + Redis y admite registros de caché; `lite` usa un archivo SQLite local sin Redis y sin registros de caché |
| `sqlite.path` | `./eerouter.db` | Ruta del archivo SQLite para el modo lite (el directorio superior se crea automáticamente) |
| `server.listen` | `:8011` | Dirección de escucha de la consola de administración y de la pasarela |
| `server.public_base_url` | `auto` | BaseURL pública mostrada/usada para las cuentas virtuales; `auto` la deriva del host de la solicitud; establece una URL fija en producción |
| `server.dist_dir` | `./web/dist` | Directorio de salida de la compilación del frontend (relativo al directorio de trabajo) |
| `server.stats_utc_offset_hours` | `8` | Desplazamiento de zona horaria usado para la agregación diaria de estadísticas |
| `server.trust_proxy_headers` | `false` | Confiar en `X-Forwarded-Proto` / `X-Forwarded-Host` de un proxy inverso |
| `admin.username` / `admin.password` | `admin` (contraseña desde la configuración; Docker Compose establece `eerouter123`) | Único inicio de sesión de administrador (cámbialo en producción) |
| `admin.session_ttl_hours` | `24` | Duración de la sesión de administrador |
| `mysql.host/port/user/password/database` | puerto `3306`, base de datos `eerouter` (host/usuario/contraseña desde la configuración) | Conexión MySQL; la base de datos se crea automáticamente (solo modo estándar) |
| `mysql.max_open_conns/max_idle_conns/conn_max_lifetime_minutes` | `50` / `10` / `30` | Ajustes del pool de conexiones (solo modo estándar) |
| `redis.host/port/password/db` | puerto `6379`, BD `0` (host/contraseña desde la configuración) | Conexión Redis (solo modo estándar) |
| `redis.key_prefix` | `eerouter:` | Prefijo para todas las claves de Redis (solo modo estándar) |
| `gateway.response_header_timeout_seconds` | `120` | Tiempo de espera para las cabeceras de respuesta del upstream (incluido el primer byte del streaming) |
| `gateway.upstream_timeout_seconds` | `600` | Tiempo de espera total para solicitudes sin streaming |
| `gateway.cooldown_seconds` | `30` | Enfriamiento de una asignación tras un error susceptible de conmutación por error |
| `gateway.max_request_body_bytes` | `20971520` | Cuerpo máximo de solicitud del cliente (20 MB) |
| `gateway.max_upstream_error_bytes` | `1048576` | Bytes máximos leídos del cuerpo de error de un upstream |
| `gateway.latency_ewma_alpha` | `0.3` | Factor de suavizado EWMA para `least_latency` |
| `gateway.default_anthropic_version` | `2023-06-01` | `anthropic-version` por defecto que se envía al upstream si el cliente lo omite |

Sobrescrituras de entorno: `EEROUTER_MODE`, `EEROUTER_SQLITE_PATH`, `EEROUTER_LISTEN`, `EEROUTER_PUBLIC_BASE_URL`, `EEROUTER_ADMIN_USERNAME`, `EEROUTER_ADMIN_PASSWORD`, `EEROUTER_MYSQL_HOST/PORT/USER/PASSWORD/DATABASE`, `EEROUTER_REDIS_HOST/PORT/PASSWORD/DB/KEY_PREFIX`. La ruta del archivo de configuración en sí puede establecerse con `EEROUTER_CONFIG` (o `-config`).

**Tablas de MySQL (modo estándar)**: `virtual_accounts`, `virtual_models`, `virtual_model_targets`, `real_accounts`, `real_models`, `usage_records`, `cache_records`, `settings`.

**Tablas de SQLite (modo lite)**: el mismo conjunto menos `cache_records`; se crean automáticamente en el primer inicio.

**Claves de Redis (modo estándar, todas con prefijo)**: `session:{token}`, `rr:{virtual_model_id}`, `latency:{target_id}`, `cooldown:{target_id}`, `cache:item:{record_id}`, `cache:index`. En modo lite, las sesiones y el estado en tiempo de ejecución del enrutamiento (cursores de round-robin, EWMA de latencia, enfriamientos) residen en la memoria del proceso.

**Notas para producción**: cambia la contraseña predeterminada del administrador, ejecuta detrás de HTTPS (proxy inverso), configura un `server.public_base_url` fijo (o habilita `trust_proxy_headers`), y usa un usuario de MySQL dedicado y una instancia de Redis protegida con contraseña en modo estándar; en modo lite, coloca el archivo SQLite en almacenamiento persistente, haz copias de seguridad y ejecuta una sola instancia.

---

## Referencia de la API

### Endpoints de la pasarela

| Método | Ruta | Notas |
| --- | --- | --- |
| `POST` | `/v1/chat/completions` | OpenAI Chat Completions; autenticación mediante `Authorization: Bearer ee-...` (también `x-api-key`) |
| `POST` | `/v1/messages` | Anthropic Messages; autenticación mediante `x-api-key: ee-...` (también `Authorization: Bearer`) |
| `GET` | `/v1/models` | Lista los modelos virtuales habilitados para la cuenta virtual que realiza la llamada |

BaseURLs mostradas a los clientes: OpenAI `{public_base_url}/v1`, Anthropic `{public_base_url}`.

### API de administración

Todos los endpoints excepto `/api/auth/login` y `/api/health` requieren la cookie de sesión de administrador. Los errores usan `{"error":{"code":"...","message":"..."}}`.

| Método y ruta | Descripción |
| --- | --- |
| `POST /api/auth/login` / `POST /api/auth/logout` / `GET /api/auth/me` | Iniciar sesión, cerrar sesión, usuario actual |
| `GET /api/health` / `GET /api/system/info` | Comprobación pública de estado / información del sistema y de los endpoints; incluyen `mode` (`standard`/`lite`) y el estado de las dependencias correspondientes |
| `GET /api/virtual-accounts/generate-key` | Genera una API key `ee-` única |
| `GET/POST /api/virtual-accounts`, `GET/PUT/DELETE /api/virtual-accounts/{id}`, `POST .../rotate-key` | Cuentas virtuales |
| `GET/POST /api/real-accounts`, `GET/PUT/DELETE /api/real-accounts/{id}` | Cuentas reales |
| `GET/POST /api/real-models`, `GET/PUT/DELETE /api/real-models/{id}` | Modelos reales |
| `GET/POST /api/virtual-models`, `GET/PUT/DELETE /api/virtual-models/{id}` | Modelos virtuales y configuración de enrutamiento (el `GET` de detalle devuelve `{model, targets}`) |
| `POST /api/virtual-models/{id}/targets` | Añadir asignaciones por lotes |
| `PUT/DELETE /api/targets/{id}` | Actualizar prioridad/peso/habilitado o eliminar una asignación |
| `POST /api/virtual-models/{id}/route-preview` | Vista previa del orden de candidatos, la regla coincidente y las asignaciones omitidas |
| `GET/PUT /api/cache/settings` | Leer/guardar la configuración de captura (solo modo estándar; 404 en modo lite) |
| `GET /api/cache/records`, `GET /api/cache/records/{id}`, `POST /api/cache/flush` | Listar (Redis + MySQL combinados), detalle, volcado manual (solo modo estándar; 404 en modo lite) |
| `GET /api/stats/overview?days=7` | Métricas del resumen, tendencia, distribución de protocolos, Top 5, solicitudes recientes |
| `GET /api/stats/usage?dimension=...&from=YYYY-MM-DD&to=YYYY-MM-DD&q=` | Estadísticas de uso en cuatro dimensiones y totales |
| `GET /api/stats/usage/entities?dimension=...` | Lista las entidades que tienen registros de uso para esta dimensión (selector de objetivo de limpieza) |
| `POST /api/stats/cleanup` | Elimina los registros de uso anteriores a una fecha: `{before, dimension?, entity_id?, dry_run?}`; `dry_run=true` solo cuenta las coincidencias; una `dimension` vacía significa todos los registros |

---

## Estructura del proyecto

```
.
├── config.yaml                  # Configuración en tiempo de ejecución
├── Dockerfile / docker-compose.yml
├── Makefile
├── backend/
│   ├── cmd/eerouter/main.go     # Entrada: inicialización de dependencias, rutas, apagado ordenado, alojamiento de la SPA
│   ├── internal/
│   │   ├── config/              # Configuración YAML + sobrescrituras de entorno + validación
│   │   ├── database/            # Conexiones MySQL / SQLite, creación automática de la base de datos, esquemas integrados
│   │   ├── domain/              # Entidades y validación compartida
│   │   ├── store/               # Todo el acceso a datos (diferencias de dialecto MySQL / SQLite aisladas)
│   │   ├── routing/             # Analizador de expresiones, motor de enrutamiento y estrategias
│   │   ├── gateway/             # Proxy /v1: extracción de contexto, conmutación por error, transmisión directa de SSE, análisis de uso, tiempo de ejecución del enrutamiento en Redis/memoria
│   │   ├── capture/             # Configuración de captura, filtros, cola de Redis, volcado periódico (solo modo estándar)
│   │   ├── api/                 # API REST de administración y autenticación de sesiones (almacenes de sesión en Redis/memoria)
│   │   ├── i18n/                # Mensajes localizados de la API (en/zh/fr/ru/es/ar/ja/ko)
│   │   ├── idgen/               # Generación de API key / ID de solicitud / UUID
│   │   └── integration/         # Pruebas de extremo a extremo con MySQL/Redis reales y upstreams simulados
│   └── go.mod
└── web/
    └── src/
        ├── api/                 # Definiciones de tipos y funciones auxiliares de solicitud
        ├── components/          # Modal, interruptor, copia, paginación, gráfico de tendencia, vista previa de la ruta, selector de idioma
        ├── composables/         # Estado de autenticación, toast, diálogo de confirmación
        ├── data/                # Preajustes de API de proveedores
        ├── i18n/                # Núcleo de locales y diccionarios en/zh/fr/ru/es/ar/ja/ko
        ├── layouts/             # Estructura de la aplicación con barra lateral adaptable
        ├── pages/               # Inicio de sesión, resumen, cuentas/modelos, enrutamiento, caché, uso, información del sistema
        ├── router/  styles/  utils/
        └── vite.config.ts
```

---

## Internacionalización (i18n)

La consola web y la API del backend incluyen ocho idiomas:

| Idioma | Código de idioma |
| --- | --- |
| Inglés (por defecto) | `en` |
| 简体中文 | `zh` |
| Français | `fr` |
| Русский | `ru` |
| Español | `es` |
| العربية | `ar` |
| 日本語 | `ja` |
| 한국어 | `ko` |

- Cambia de idioma desde el selector de globo de la **página de inicio de sesión** o en la **barra lateral / encabezado móvil** de la consola.
- El idioma seleccionado se guarda en `localStorage` (`eerouter.locale`); si no hay ninguna preferencia guardada, la interfaz usa inglés por defecto.
- El árabe mantiene el mismo diseño de izquierda a derecha que el inglés (barra lateral a la izquierda, contenido alineado a la izquierda, icono antes de la etiqueta); el propio texto árabe se representa con el orden bidireccional correcto de derecha a izquierda.
- **Mensajes del backend**: las respuestas de la API se localizan a partir de la cabecera `Accept-Language` (o de un parámetro de consulta `?lang=`); los valores admitidos son `en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`. El inglés es el idioma por defecto y de reserva para idiomas no admitidos.
- Para añadir un idioma de interfaz: crea `web/src/i18n/locales/<code>.ts` con las mismas claves que `en.ts`, regístralo en `web/src/i18n/index.ts` y añádelo a `localeOptions`. Para los mensajes del backend, añade `internal/i18n/messages_<code>.go` y regístralo en `internal/i18n/i18n.go`.

---

## Pruebas

```bash
# Pruebas del backend (las pruebas de integración de extremo a extremo necesitan MySQL/Redis de config.yaml; el modo lite no necesita servicios externos)
cd backend && go test ./...

# Pruebas sin servicios externos (incluyen las pruebas del almacén lite de SQLite)
cd backend && go test ./internal/config/ ./internal/routing/ ./internal/gateway/ ./internal/store/

# Comprobación de tipos y compilación de producción del frontend
cd web && npm run typecheck && npm run build
```

Las pruebas de integración en `internal/integration` usan una base de datos separada (`eerouter_it`) y prefijos efímeros de claves de Redis, por lo que nunca tocan los datos de `eerouter`. Cubren inicio de sesión/autenticación, CRUD y validación, comprobaciones de fuga de asignaciones/claves, vista previa de la ruta y reglas personalizadas, conmutación por error y omisión por enfriamiento en OpenAI, transmisión directa de SSE y análisis de uso, Anthropic sin streaming/streaming, reenvío directo de 400 y estadísticas de fallos, configuración de filtros de caché/lista combinada/detalle/volcado, estadísticas de uso en cuatro dimensiones, rotación de API keys, borrados en cascada y limpieza de reglas, y cierre de sesión.

---

## Limitaciones y notas conocidas

- Implementa **OpenAI Chat Completions** y **Anthropic Messages** únicamente; Embeddings, Responses, Images, Files y otros endpoints aún no están incluidos.
- `tokens` en las reglas de enrutamiento es un recuento **estimado** de tokens de entrada basado en caracteres, no una tokenización exacta; los tokens de facturación/estadísticas prefieren el `usage` del upstream.
- La «caché» es un archivo de solicitudes/respuestas, no una caché de respuestas semántica/de prompt.
- Una única cuenta de administrador desde la configuración; todavía no hay RBAC multiusuario. Usa HTTPS en producción.
- En modo estándar, los cursores de enrutamiento, la EWMA de latencia y el estado de enfriamiento residen en Redis y asumen una única instancia de Redis; `least_latency` sondea primero las asignaciones sin medición. En modo lite residen en la memoria del proceso, se restablecen al reiniciar y no se comparten entre instancias.
- La captura de registros de caché solo está disponible en modo estándar; no está disponible en modo lite. El filtrado por palabra clave de la caché se aplica al contenido capturado; el contenido que supera `max_body_bytes` se trunca antes del almacenamiento y de la coincidencia.
- El volcado de caché en segundo plano es una tarea en serie por instancia coordinada mediante la cola de Redis; el apagado ordenado solo vuelca los elementos pendientes de la instancia actual.
- El modo lite usa SQLite (WAL, un único escritor) y es adecuado para despliegues ligeros de instancia única; las sesiones de administrador se mantienen en memoria y requieren iniciar sesión de nuevo tras un reinicio.
- El frontend es servido por el servidor Go desde `server.dist_dir`; cuando está detrás de un proxy inverso, configura `server.public_base_url` (o `trust_proxy_headers`) para que las BaseURLs mostradas sean accesibles para los clientes.
- Los mensajes de la API del backend cubren los ocho idiomas admitidos; los mensajes sin traducción recurren al inglés.

---

## Contribución

¡Gracias por considerar contribuir al programa eeRouter!

Por favor:

1. Haz un fork del repositorio y crea una rama de funcionalidad.
2. Mantén los cambios enfocados y sigue el estilo existente de Go / Vue (sin nuevos frameworks de frontend, biblioteca estándar `net/http` en el backend).
3. El sistema admite ocho idiomas (`en`, `zh`, `fr`, `ru`, `es`, `ar`, `ja`, `ko`); para el texto de la interfaz, añade claves a **todos** los archivos de idioma — el inglés es la fuente de verdad.
4. Ejecuta `go test ./...`, `npm run typecheck` y `npm run build` antes de abrir un PR.
5. Abre primero un issue para las funcionalidades grandes, de modo que podamos alinearnos en el diseño.

---

## Licencia

El programa eeRouter es un software de código abierto con [licencia MIT](LICENSE).
