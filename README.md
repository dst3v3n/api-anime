# Anime API

API HTTP y librería en Go para consultar animes mediante scraping de TioAnime, con usuarios, autenticación JWT, rate limit y caché opcional sobre Valkey.

> [!NOTE]
> AnimeFlv fue eliminado porque el servicio dejó de estar disponible. La fuente actual es TioAnime.

## Contenido

1. [Requisitos](#requisitos)
2. [API HTTP](#api-http)
3. [Librería](#librería)
4. [Configuración](#configuración)
5. [Caché con Valkey](#caché-con-valkey)
6. [Estructura del proyecto](#estructura-del-proyecto)
7. [Pruebas](#pruebas)
8. [Aviso legal](#aviso-legal)
9. [Licencia y contribuciones](#licencia-y-contribuciones)

## Requisitos

| Componente | Cuándo se necesita |
|---|---|
| Go 1.26.10 o superior | Siempre |
| Valkey con el módulo JSON | Solo si activas el caché |
| MySQL o MariaDB | Solo si usas MySQL en vez de SQLite |
| Chrome o Chromium | Solo para algunos extractores de video |

## API HTTP

### Puesta en marcha

```bash
git clone https://github.com/dst3v3n/Anime-Api.git
cd Anime-Api
cp .env.example .env
```

Define en `.env` al menos `JWTSECRET`, de 32 bytes como mínimo (por ejemplo, con `openssl rand -base64 32`), y ejecuta:

```bash
go run ./cmd/api
```

La API escucha en `http://127.0.0.1:8080`. Comprueba que responde:

```bash
curl http://127.0.0.1:8080/health
```

Los usuarios se guardan en SQLite. Para usar MySQL, cambia en `cmd/api/main.go` el import `userstore/sqlite` por `userstore/mysql` y `sqlite.New()` por `mysql.New()`, y define las variables `DB*`. La base de datos debe existir.

### Primer uso

```bash
# 1. Registrarse
curl -X POST http://127.0.0.1:8080/users \
  -d '{"name":"Ana","last_name":"Prueba","username":"anaprueba","email":"ana@example.com","password":"ClaveDePrueba123"}'

# 2. Iniciar sesión (Basic Auth con correo y contraseña)
curl -X POST -u 'ana@example.com:ClaveDePrueba123' http://127.0.0.1:8080/auth/login

# 3. Consultar con el access_token recibido
curl -H "Authorization: Bearer $ACCESS_TOKEN" \
  'http://127.0.0.1:8080/anime/tioanime/search?q=naruto&page=1'
```

### Endpoints

| Método | Ruta | Acceso | Descripción |
|---|---|---|---|
| `GET` | `/health` | Público | Indica si el servidor responde |
| `POST` | `/users` | Público | Registro |
| `POST` | `/auth/login` | Público | Inicia sesión (Basic Auth) |
| `POST` | `/auth/refresh` | Público | Renueva los tokens. Body: `{"refresh_token":"..."}` |
| `POST` | `/auth/logout` | Token | Cierra la sesión |
| `GET` | `/users/me` | Sesión | Ver mi usuario |
| `PATCH` | `/users/me` | Sesión | Actualizar `name`, `last_name` o `username` |
| `PUT` | `/users/me/password` | Sesión | Body: `old_password` y `new_password` |
| `DELETE` | `/users/me` | Sesión | Eliminar mi cuenta |
| `GET` | `/users?page=1&limit=20` | Admin | Listar usuarios (`limit` de 1 a 100) |
| `DELETE` | `/users/:id` | Admin | Eliminar un usuario |
| `GET` | `/anime/tioanime/search?q=&page=` | Sesión | Buscar animes |
| `GET` | `/anime/tioanime/recent` | Sesión | Animes recientes |
| `GET` | `/anime/tioanime/episodes/recent` | Sesión | Episodios recientes |
| `GET` | `/anime/tioanime/:id_anime` | Sesión | Información de un anime |
| `GET` | `/anime/tioanime/:id_anime/episodes/:episode` | Sesión | Servidores de un episodio |

Las rutas con sesión usan `Authorization: Bearer <access_token>`.

> [!NOTE]
> Todavía no hay una forma de crear el administrador desde fuera del código.

### Sesiones

- El token de acceso dura 15 minutos y el de refresco, 24 horas.
- El token de refresco es de un solo uso; reutilizarlo cierra la sesión.
- Cambiar la contraseña o eliminar la cuenta cierra todas las sesiones. Un inicio de sesión hecho en ese mismo segundo también se rechaza.
- La contraseña debe tener entre 8 y 128 caracteres. El correo no se puede cambiar.

### Respuestas

```json
{ "success": true, "data": {} }
```

```json
{ "success": false, "error": { "code": "bad_request", "message": "..." } }
```

Los listados paginados agregan `"meta": { "page": 1, "total_pages": 1 }`. Las respuestas `204` no tienen contenido.

| HTTP | `code` |
|---|---|
| 400 | `bad_request` |
| 401 | `unauthorized`, `token_expired` |
| 403 | `forbidden` |
| 404 | `not_found` |
| 408 | `request_canceled` |
| 409 | `conflict` |
| 429 | `rate_limited` |
| 500 | `internal_error` |
| 502 | `upstream_error` |
| 504 | `timeout` |

### Límites

| Alcance | Límite |
|---|---|
| Global | 100 peticiones cada 10 segundos |
| Rutas públicas, por IP | 60 por minuto |
| Rutas con sesión, por usuario | 30 por minuto |

`/health` no tiene límite y el cuerpo de una petición no puede superar 1 MB. Al superar un límite se responde `429` con el header `Retry-After`.

## Librería

El paquete permite consultar TioAnime sin levantar la API.

```bash
go get github.com/dst3v3n/api-anime
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	apianime "github.com/dst3v3n/api-anime"
)

func main() {
	svc, err := apianime.NewTioanime()
	if err != nil {
		log.Fatal(err)
	}
	defer svc.Close()

	result, err := svc.Search(context.Background(), "naruto", 1)
	if err != nil {
		log.Fatal(err)
	}

	for _, anime := range result.Animes {
		fmt.Println(anime.ID, anime.Title)
	}
}
```

| Método | Qué devuelve |
|---|---|
| `Search(ctx, anime, page)` | Resultados de búsqueda |
| `AnimeInfo(ctx, idAnime)` | Detalle de un anime |
| `EpisodeStreamingProvider(ctx, idAnime, episode)` | Servidores de un episodio |
| `RecentAnime(ctx)` | Animes agregados recientemente |
| `RecentEpisode(ctx)` | Episodios publicados recientemente |

Los tipos de respuesta están en `github.com/dst3v3n/api-anime/types`.

**Extractores de video.** Obtienen la URL directa a partir del enlace de un servidor (`streamstape`, `streamwish` o `yourupload`):

```go
videos, err := extract.ExtractURL("yourupload", ctx, link)
```

Un servicio no soportado devuelve una lista vacía sin error.

**Errores.** Se comparan con `errors.Is` (por ejemplo, `apianime.ErrEmptyAnimeID`) o se clasifican con `apianime.Classify(err)`.

**Usuarios.** `userstore/sqlite` y `userstore/mysql` implementan la interfaz `apianime.UserStore`, que también puedes implementar para otra base de datos. Los servicios de usuarios y autenticación solo están disponibles a través de la API.

## Configuración

Se lee de variables de entorno y del archivo `.env` de la raíz del proyecto (la carpeta con `go.mod`). Si no hay `go.mod`, se usa el `.env` del directorio actual.

- En el entorno, las variables llevan el prefijo `APIANIME_` (`APIANIME_CACHEHOST`).
- En el `.env` van sin prefijo (`CACHEHOST`), y los comentarios empiezan con `#`.
- Las variables de entorno tienen prioridad.

| Variable | Descripción |
|---|---|
| `APPNAME` | Nombre de la aplicación en los registros |
| `LOGENV` | Entorno de registro; `production` emite JSON |
| `JWTSECRET` | Secreto de firma, obligatorio para la API |
| `CACHEENABLED` | Activa Valkey (`false` por defecto) |
| `CACHEHOST`, `CACHEPORT` | Obligatorias con Valkey |
| `CACHEUSERNAME`, `CACHEPASSWORD`, `CACHEDB` | Opcionales |
| `CACHETTL` | Vida del caché en minutos (`60` por defecto) |
| `DBHOST`, `DBPORT`, `DBDATABASE`, `DBUSER`, `DBPASSWORD` | Solo para MySQL |

`JWTSECRET`, `CACHEPASSWORD` y `DBPASSWORD` admiten la variante `_FILE` para leer el valor desde un archivo, útil con los secretos de Docker o Podman.

## Caché con Valkey

Es opcional. Con `CACHEENABLED=true`, Valkey guarda las respuestas del scraper, las sesiones y los contadores del rate limit. Sin él, las sesiones y los límites viven en memoria: se pierden al reiniciar y no se comparten entre instancias.

Necesita el módulo `valkey-json`, incluido en la imagen `valkey-bundle`:

```bash
docker run -d --name valkey -p 6379:6379 valkey/valkey-bundle
```

```dotenv
CACHEENABLED=true
CACHEHOST=localhost
CACHEPORT=6379
```

Si ves `unknown command 'JSON.SET'`, el servidor no tiene el módulo cargado.

## Estructura del proyecto

Arquitectura hexagonal (puertos y adaptadores):

```
cmd/api/             Punto de entrada de la API
internal/
  domain/            Lógica de negocio, DTO y errores
  ports/             Interfaces
  adapters/
    httpapi/         Router, handlers, middlewares y servidor
    sqlstore/        Usuarios con GORM (SQLite y MySQL)
    cache/           Valkey y memoria
    scrapers/        Cliente de TioAnime
*.go                 API pública de la librería
userstore/, types/, extract/   Paquetes públicos
documents/           Diagramas
test/                Pruebas unitarias y de integración
```

## Pruebas

```bash
go test ./test/unit/...         # unitarias
go test ./test/integration/...  # integración
```

Las de integración consultan el sitio real de TioAnime. Las de caché y tokens necesitan Valkey, y las de extractores, Chrome o Chromium. La API HTTP y los adaptadores de base de datos todavía no tienen pruebas en el repositorio.

## Aviso legal

Proyecto con fines educativos y personales. Respeta los términos de servicio y el `robots.txt` del sitio de origen, no hagas scraping masivo, cita la fuente y no lo uses con fines comerciales sin autorización. Los autores no se hacen responsables del uso que se haga del proyecto.

## Licencia y contribuciones

Distribuido bajo licencia MIT ([LICENSE](LICENSE)). Antes de abrir un pull request, consulta [CONTRIBUTING.md](CONTRIBUTING.md).

Autor: Steven ([@dst3v3n](https://github.com/dst3v3n))
