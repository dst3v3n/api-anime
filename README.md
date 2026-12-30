# Anime API

Librería Go para obtener información de animes mediante scraping de TioAnime, con caché distribuido opcional sobre Valkey (tipo JSON nativo). El proyecto incorpora además las bases de una API propia: tokens JWT y persistencia de usuarios en SQLite o MySQL.

> [!NOTE]
> AnimeFlv fue eliminado. Las versiones anteriores de esta librería usaban AnimeFlv como fuente, pero ese servicio dejó de estar disponible, por lo que su soporte se retiró por completo. La fuente actual es TioAnime. La arquitectura permite añadir otras fuentes sin cambiar la API pública.

---

## Contenido

1. [Descripción](#descripción)
2. [Instalación](#instalación)
3. [Puesta en marcha](#puesta-en-marcha)
4. [Uso](#uso)
5. [Extractores de video](#extractores-de-video)
6. [Manejo de errores](#manejo-de-errores)
7. [Configuración](#configuración)
8. [Autenticación con JWT](#autenticación-con-jwt)
9. [Usuarios y base de datos](#usuarios-y-base-de-datos)
10. [Caché con Valkey y JSON](#caché-con-valkey-y-json)
11. [Cómo funciona](#cómo-funciona)
12. [Pruebas](#pruebas)
13. [Preguntas frecuentes](#preguntas-frecuentes)
14. [Aviso legal](#aviso-legal)
15. [Licencia y contribuciones](#licencia-y-contribuciones)

---

## Descripción

La librería se inicializa con `apianime.NewTioanime()` y ofrece:

- Búsqueda de animes con paginación.
- Información detallada de cada anime.
- Servidores de reproducción disponibles por episodio.
- Listados de animes y episodios recientes.
- Caché opcional en Valkey que reduce una consulta de cientos de milisegundos a aproximadamente un milisegundo.
- Extracción de enlaces de video de StreamTape, StreamWish y YourUpload.
- Errores públicos comparables con `errors.Is`.

En desarrollo, para la futura API:

- Inicio de sesión, refresco y cierre de sesión con tokens JWT.
- Usuarios con roles en SQLite, MySQL o una implementación propia.

> [!NOTE]
> La persistencia de usuarios ya se puede usar desde otros módulos. Los servicios de usuarios y de autenticación siguen en `internal/` y todavía no hay API HTTP ni CLI.

Si el caché está deshabilitado o falla, la librería sigue funcionando consultando directamente la fuente.

---

## Instalación

### Requisitos

| Componente | Versión | Obligatorio |
|---|---|---|
| Go | 1.26.10 o superior | Sí |
| Valkey con el módulo JSON | 8.x o superior | Solo si activas el caché |
| Chrome o Chromium | Reciente | Solo para los extractores de video que automatizan el navegador |
| MySQL o MariaDB | Con columnas generadas | Solo si usas MySQL para los usuarios |

### Instalar la librería

```bash
go get github.com/dst3v3n/api-anime
```

### Instalar Valkey con soporte JSON (solo si usas caché)

El caché guarda las respuestas con el tipo JSON nativo de Valkey, por lo que el servidor necesita el módulo `valkey-json`. Consulta la sección [Caché con Valkey y JSON](#caché-con-valkey-y-json) para las opciones de instalación.

---

## Puesta en marcha

1. Instale la librería (ver [Instalación](#instalación)).
2. Si va a usar caché, inicie un Valkey con el módulo JSON:

```bash
docker run -d --name valkey -p 6379:6379 valkey/valkey-bundle
```

3. Active el caché en el archivo `.env` del directorio desde el que se ejecuta la aplicación:

```dotenv
CACHEENABLED=true
CACHEHOST=localhost
CACHEPORT=6379
```

4. Cree el servicio y realice consultas como se describe en [Uso](#uso).
5. Verifique que las entradas se guardan con los comandos de la sección [Verificación](#verificación).

---

## Uso

### Inicialización

El punto de entrada es `apianime.NewTioanime()`, que devuelve un `*Tioanime` listo para consultar.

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

 ctx := context.Background()

 resultado, err := svc.Search(ctx, "naruto", 1)
 if err != nil {
  log.Fatal(err)
 }

 for _, a := range resultado.Animes {
  fmt.Printf("%s (%s)\n", a.Title, a.ID)
 }
}
```

`NewTioanime()` realiza tres tareas:

1. Lee la configuración de las variables de entorno y del archivo `.env` (ver [Configuración](#configuración)).
2. Construye el almacenamiento: Valkey si `CACHEENABLED` es `true`, o un caché que no guarda nada si es `false`.
3. Crea el cliente de TioAnime con su límite de peticiones por segundo.

Devuelve un error si la configuración no puede cargarse o si el caché está habilitado y no es posible conectar con Valkey. La inicialización debe hacerse una sola vez; el mismo `*Tioanime` se reutiliza en toda la aplicación.

Todos los métodos reciben un `context.Context` como primer argumento, que permite cancelar la consulta o aplicar un tiempo máximo.

### Métodos

| Método | Descripción | Retorno |
|---|---|---|
| `Search(ctx, anime, page)` | Busca animes por nombre, con paginación | `types.Anime` |
| `AnimeInfo(ctx, idAnime)` | Información detallada de un anime | `types.AnimeInfo` |
| `EpisodeStreamingProvider(ctx, idAnime, episode)` | Servidores de reproducción de un episodio | `types.EpisodeStreamingProvider` |
| `RecentAnime(ctx)` | Animes agregados recientemente | `types.Anime` |
| `RecentEpisode(ctx)` | Episodios publicados recientemente | `[]types.RecentEpisode` |

Todos devuelven además un `error`. Los tipos de respuesta se importan desde `github.com/dst3v3n/api-anime/types`.

#### Search

```go
Search(ctx context.Context, anime string, page uint) (types.Anime, error)
```

Busca por nombre. `page` comienza en 1.

```go
resultado, err := svc.Search(ctx, "one piece", 1)
if err != nil {
 return err
}

fmt.Printf("Resultados en la página: %d\n", len(resultado.Animes))
for _, a := range resultado.Animes {
 fmt.Println(a.ID, a.Title)
}
```

El campo `ID` de cada resultado es el identificador que se usa en `AnimeInfo` y `EpisodeStreamingProvider`.

#### AnimeInfo

```go
AnimeInfo(ctx context.Context, idAnime string) (types.AnimeInfo, error)
```

El identificador se normaliza (minúsculas y sin espacios laterales) antes de consultar. Un identificador vacío devuelve un error de entrada inválida sin llegar a consultar la fuente.

```go
info, err := svc.AnimeInfo(ctx, "one-piece-tv")
if err != nil {
 return err
}

fmt.Println(info.Title, info.Status)
fmt.Println(info.Genres)
fmt.Printf("Episodios: del %d al %d\n", info.FirstEpisode, info.LastEpisode)

if info.NextEpisode != nil {
 fmt.Println("Próximo episodio:", *info.NextEpisode)
}
if info.AnimeRelated != nil {
 for _, r := range *info.AnimeRelated {
  fmt.Printf("%s (%s)\n", r.Title, r.Category)
 }
}
```

#### EpisodeStreamingProvider

```go
EpisodeStreamingProvider(ctx context.Context, idAnime string, episode uint) (types.EpisodeStreamingProvider, error)
```

El identificador no puede estar vacío y `episode` debe ser mayor que cero; de lo contrario se devuelve un error de entrada inválida sin consultar la fuente.

```go
ep, err := svc.EpisodeStreamingProvider(ctx, "one-piece-tv", 1)
if err != nil {
 return err
}

fmt.Printf("%s, episodio %d\n", ep.Title, ep.Episode)
for _, p := range ep.Provider {
 fmt.Printf("%s: %s\n", p.Server, p.URL)
}
```

Cada elemento de `Provider` indica el nombre del servidor de video y su URL de reproducción.

#### RecentAnime y RecentEpisode

```go
RecentAnime(ctx context.Context) (types.Anime, error)
RecentEpisode(ctx context.Context) ([]types.RecentEpisode, error)
```

```go
animes, err := svc.RecentAnime(ctx)
episodios, err := svc.RecentEpisode(ctx)

for _, e := range episodios {
 fmt.Printf("%s, episodio %d\n", e.Title, e.Episode)
}
```

### Tipos de respuesta

```go
type Anime struct {
 Animes     []AnimeStruct
 TotalPages uint
 Source     string
}

type AnimeStruct struct {
 ID          string
 Title       string
 Image       string
 Synopsis    *string
 Type        *string
 Punctuation *float64
}

type AnimeInfo struct {
 AnimeStruct
 Genres       []string
 Status       string
 FirstEpisode int
 LastEpisode  int
 AnimeRelated *[]AnimeRelated
 NextEpisode  *string
 Source       string
}

type AnimeRelated struct {
 ID       string
 Title    string
 Category string
}

type EpisodeStreamingProvider struct {
 ID       string
 Title    string
 Episode  uint
 Provider []Provider
 Source   string
}

type Provider struct {
 Server string
 URL    string
}

type RecentEpisode struct {
 ID      string
 Title   string
 Episode uint
 Image   string
 Source  string
}
```

Notas sobre los tipos:

- Los campos con puntero (`Synopsis`, `Type`, `Punctuation`, `NextEpisode`, `AnimeRelated`) son opcionales. Compruebe que no sean `nil` antes de usarlos.
- `Image` contiene la ruta de la portada tal como la publica el sitio de origen. Si es una ruta relativa, debe anteponerse el dominio de la fuente.
- `Source` identifica el origen de los datos (por ejemplo, `tioanime`).
- `TotalPages` es `0` en los listados que no paginan, como `RecentAnime`.
- Los tipos se serializan a JSON con nombres en minúscula y guion bajo (`id`, `title`, `total_pages`, `first_episode`), por lo que pueden usarse directamente en respuestas HTTP.

---

## Extractores de video

El paquete `extract` obtiene la URL directa de un video a partir del enlace de un servidor de reproducción.

```go
import "github.com/dst3v3n/api-anime/extract"

urls, err := extract.ExtractURL("yourupload", ctx, enlace)
```

| Servicio | Valor de `service` |
|---|---|
| StreamTape | `streamstape` |
| StreamWish | `streamwish` |
| YourUpload | `yourupload` |

> [!NOTE]
> Un servicio no soportado devuelve una lista vacía y `nil` como error. Compruebe la longitud del resultado.

---

## Manejo de errores

Los errores indican el servicio, la operación y una categoría (`Kind`), y conservan el error original para inspeccionarlo con `errors.Is` y `errors.As`. El mensaje tiene el formato `operación: categoría: causa`:

```
detailService.animeInfo: invalid_input: anime id is empty
```

Las categorías y los errores centinela se importan desde el paquete raíz:

```go
resultado, err := svc.AnimeInfo(ctx, id)
switch {
case errors.Is(err, apianime.ErrEmptyAnimeID):
 // identificador vacío
case errors.Is(err, context.DeadlineExceeded):
 // la consulta tardó más que el tiempo máximo del contexto
case apianime.Classify(err) == apianime.KindNotFound:
 // el recurso no existe
case err != nil:
 // cualquier otro error
}
```

| Categoría | Cuándo ocurre |
|---|---|
| `not_found` | El recurso no existe |
| `invalid_input` | Parámetros inválidos |
| `timeout` | El contexto superó su tiempo máximo |
| `cancel` | El contexto fue cancelado |
| `rate_limited` | La fuente rechazó la petición por exceso de solicitudes |
| `config` | La configuración no pudo cargarse o es inválida |
| `external` | Fallo de red, de la fuente o de la base de datos |
| `JWT` | Token ausente, inválido, expirado o ya utilizado |
| `conflict` | El registro ya existe |
| `unauthorized` | Credenciales inválidas o sesión cerrada |
| `forbidden` | La operación no está permitida |

| Error | Significado |
|---|---|
| `ErrEmptyAnimeID`, `ErrInvalidEpisode` | Entrada inválida en el scraper |
| `ErrCacheMiss`, `ErrInvalidCacheValue` | Caché |
| `ErrTokenNotFound`, `ErrTokenReused` | Tokens |
| `ErrSessionRevoked` | La sesión se cerró |
| `ErrUserNotFound`, `ErrUserExists` | Usuarios |
| `ErrAdminExists`, `ErrAdminProtected` | Administrador único |
| `ErrInvalidPagination`, `ErrPageNotFound` | Paginación de usuarios |
| `ErrInvalidCredentials` | Correo o contraseña incorrectos, contraseña actual equivocada, o el usuario del token ya no existe |
| `ErrInvalidHash` | El hash de contraseña guardado está dañado |
| `ErrPasswordTooShort`, `ErrPasswordTooLong`, `ErrInvalidEmail`, `ErrInvalidRole`, `ErrRequiredField`, `ErrFieldTooLong` | Creación, actualización y cambio de contraseña de usuarios |

Un fallo del caché nunca llega al llamador: se registra una advertencia y la consulta continúa contra la fuente.

> [!NOTE]
> Los errores se envuelven una sola vez: si un error ya está normalizado, las capas superiores lo devuelven sin modificar su categoría.

---

## Configuración

La configuración se lee de variables de entorno y de un archivo `.env` en el directorio de ejecución. El archivo [.env.example](.env.example) sirve de plantilla.

- En el entorno, las variables llevan el prefijo `APIANIME_` (por ejemplo, `APIANIME_CACHEHOST`).
- En el archivo `.env`, van sin prefijo (`CACHEHOST`).
- Las variables de entorno tienen prioridad sobre el archivo.

> [!NOTE]
> El archivo `.env` está en `.gitignore`. No lo suba al repositorio.

### Variables

| Variable | Descripción | Si no se define |
|---|---|---|
| `APPNAME` | Nombre de la aplicación en los registros | vacío |
| `LOGENV` | Entorno de registro; `production` emite JSON | vacío |
| `CACHEENABLED` | Activa el caché en Valkey | `false` |
| `CACHEHOST` | Host de Valkey | obligatorio con caché |
| `CACHEPORT` | Puerto de Valkey | obligatorio con caché |
| `CACHEUSERNAME` | Usuario, si el servidor usa ACL | vacío |
| `CACHEPASSWORD` | Contraseña de Valkey | vacío |
| `CACHEDB` | Base de datos lógica | `0` |
| `CACHETTL` | Vida de cada entrada, en minutos | `60` |
| `JWTSECRET` | Secreto de firma, de 32 bytes como mínimo | obligatorio para los tokens |
| `DBHOST` | Host de MySQL | obligatorio con MySQL |
| `DBPORT` | Puerto de MySQL | obligatorio con MySQL |
| `DBDATABASE` | Nombre de la base de datos | obligatorio con MySQL |
| `DBUSER` | Usuario de MySQL | obligatorio con MySQL |
| `DBPASSWORD` | Contraseña de MySQL | vacío |

> [!NOTE]
> `CACHEPASSWORD`, `DBPASSWORD` y `JWTSECRET` admiten la variante `_FILE` (por ejemplo, `DBPASSWORD_FILE`), que lee el valor desde un archivo. Es útil con los secretos de Docker o Podman y tiene prioridad sobre la variable directa.

---

## Autenticación con JWT

El servicio de tokens (`internal/adapters/auth`) firma con HS256. El servicio de autenticación (`internal/domain/services/auth`) ofrece:

| Operación | Recibe | Resultado |
|---|---|---|
| `Login` | Correo y contraseña | Token de acceso y de refresco |
| `Refresh` | Token de refresco | Un par nuevo de la misma sesión, con el rol actual del usuario |
| `Logout` | Token de acceso | Cierra la sesión |

| Token | Duración | Uso |
|---|---|---|
| Acceso | 15 minutos | Autorizar peticiones |
| Refresco | 24 horas | Obtener un par nuevo |

- Cada refresco entrega un par nuevo y marca el anterior como usado.
- Cada inicio de sesión tiene un identificador (`sid`) que comparten sus dos tokens y que se conserva al refrescar.
- `Logout` revoca el `sid`, así que los tokens de acceso y de refresco de esa sesión dejan de servir de inmediato. Las demás sesiones del usuario siguen activas.
- Cambiar la contraseña o eliminar el usuario cierra todas sus sesiones: se guarda la hora del cambio y se rechazan los tokens emitidos hasta ese momento. Un inicio de sesión hecho en ese mismo segundo también se rechaza.
- Reutilizar un token de refresco devuelve `ErrTokenReused` y cierra la sesión completa. Un cliente que envíe dos veces el mismo refresco, por un reintento o por peticiones simultáneas, también la pierde.
- Verificar un token consulta si su sesión está cerrada y si es anterior al último cierre de todas las sesiones del usuario. Si el almacén falla, el token se rechaza.
- El estado de los tokens y las sesiones cerradas se guardan en Valkey si el caché está activo, y en memoria si no.

> [!NOTE]
> Con el almacenamiento en memoria, los tokens de refresco dejan de ser válidos al reiniciar el proceso y las sesiones cerradas se olvidan, de modo que un token de acceso revocado vuelve a servir hasta que expire (15 minutos como máximo). Tampoco se comparten entre varias instancias.

---

## Usuarios y base de datos

La persistencia de usuarios se define con la interfaz `apianime.UserStore`. Los adaptadores incluidos usan GORM. La interfaz permite crear, buscar por ID, nombre de usuario o correo, saber si existe un administrador, listar con paginación, actualizar los datos y la contraseña, borrar, comprobar la conexión y cerrar.

- Roles: `admin` y `standard`.
- `username` y `email` son únicos.
- Solo puede existir un administrador, y no se puede borrar.
- El puerto guarda el hash de la contraseña que recibe; no cifra.

| Adaptador | Constructor | Dónde guarda | Administrador único |
|---|---|---|---|
| SQLite | `sqlite.New()` | `database.db` en el directorio de configuración del usuario | Índice único parcial |
| MySQL | `mysql.New()` | El servidor indicado por las variables `DB*` | Columna generada `admin_flag` con índice único |

Los dos se importan por separado, así que solo se compila el driver que use:

```go
import "github.com/dst3v3n/api-anime/userstore/sqlite" // o .../userstore/mysql

store, err := sqlite.New()
if err != nil {
 log.Fatal(err)
}
defer store.Close()
```

### Servicio de usuarios

El servicio (`internal/domain/services/users`) crea usuarios y administradores, los lista y los borra. Recibe el mismo servicio de tokens que la autenticación, para poder cerrar sesiones. Además:

- **Actualizar datos:** nombre, apellido y nombre de usuario, por separado o juntos. Los campos vacíos no cambian; el correo y el rol no se pueden modificar.
- **Cambiar contraseña:** exige la contraseña actual; la nueva debe tener entre 8 y 128 caracteres. Cierra todas las sesiones del usuario, incluida la actual.
- **Eliminar usuario:** también cierra todas sus sesiones.

Si el cierre de sesiones falla, la operación devuelve el error, pero la contraseña ya quedó cambiada o el usuario eliminado.

### Usar otra base de datos

Implemente la interfaz `apianime.UserStore` con los tipos `apianime.User`, `apianime.NewUser` y `apianime.UserRecord`. Además de la unicidad y del administrador único, la implementación debe cumplir estas reglas. Los errores se crean con `apianime.E`.

| Método | Regla |
|---|---|
| `CreateUser` | Guarda el `ID` y el `PasswordHash` recibidos y asigna `CreatedAt` y `UpdatedAt`. Un duplicado devuelve `ErrUserExists`, o `ErrAdminExists` si es un segundo administrador (`KindConflict`) |
| `FindByID`, `FindRecordByID`, `FindByUsername`, `FindByEmail` | Si no existe, `ErrUserNotFound` (`KindNotFound`). El inicio de sesión y el refresco dependen de este error. `FindByID` no devuelve el hash; `FindRecordByID` y `FindByEmail` sí |
| `UpdateUser` | Cambia solo `Name`, `LastName` y `Username`; un campo vacío se deja como está. Devuelve el usuario actualizado. Si no existe, `ErrUserNotFound`; si el `Username` ya está en uso, `ErrUserExists` (`KindConflict`) |
| `UpdatePassword` | Recibe el hash, nunca la contraseña, y cambia solo el del usuario indicado. Si no existe, `ErrUserNotFound` |
| `ListUsers` | `limit` entre 1 y 100 y `offset` de 0 o más; si no, `ErrInvalidPagination` (`KindInvalidInput`). Un `offset` mayor que 0 que no tenga registros devuelve `ErrPageNotFound` (`KindNotFound`). Ordena por fecha de creación y devuelve el total de páginas |
| `DeleteUser` | `ErrUserNotFound` si no existe; `ErrAdminProtected` (`KindForbidden`) si es el administrador |

Ambos adaptadores incluidos crean la tabla al arrancar. SQLite usa un driver en Go puro, por lo que no requiere CGO.

La carpeta de SQLite es `.apianime`, o `.animecli` si ya existe.

> [!NOTE]
> El adaptador de MySQL se ha probado con MariaDB, no con MySQL.

> [!NOTE]
> Las contraseñas se guardan como hash argon2id, generado por el servicio de usuarios. Todavía no hay forma de crear el administrador desde fuera del código.

---

## Caché con Valkey y JSON

El caché guarda cada respuesta como un documento JSON nativo de Valkey, usando los comandos `JSON.SET` y `JSON.GET`.

> [!IMPORTANT]
> Estos comandos no forman parte del Valkey estándar: los aporta el módulo `valkey-json`. Si el servidor no lo tiene cargado, el caché no funciona. Instale el módulo antes de activar `CACHEENABLED`.

Si el caché está habilitado y el servidor no tiene el módulo, cada operación de caché falla con errores como:

```
unknown command 'JSON.SET'
unknown command 'JSON.GET'
```

La librería sigue respondiendo (consulta la fuente en cada llamada), pero el caché no tiene ningún efecto y se registra una advertencia por cada operación fallida.

### Cómo se almacena cada entrada

1. La respuesta se serializa y se guarda con `JSON.SET <clave> $ <documento>`.
2. El tiempo de vida se aplica con `EXPIRE <clave> <segundos>`, calculado a partir de `CACHETTL`.
3. Ambos comandos se envían dentro de una transacción `MULTI`/`EXEC`, de modo que la clave nunca queda guardada sin expiración.
4. La lectura usa `JSON.GET <clave>` y deserializa el documento directamente sobre el tipo de respuesta.

### Claves utilizadas

| Consulta | Clave |
|---|---|
| Búsqueda | `search-{consulta}-{página}` |
| Información de anime | `anime-info-{id}` |
| Servidores de un episodio | `episode-streaming-{id}-{episodio}` |
| Animes recientes | `recent-anime` |
| Episodios recientes | `recent-episode` |

### Opción A: Docker con la imagen bundle (recomendada)

La imagen `valkey-bundle` incluye el módulo JSON ya cargado.

```bash
docker run -d --name valkey \
  -p 6379:6379 \
  -v valkey-data:/data \
  valkey/valkey-bundle

docker exec -it valkey valkey-cli MODULE LIST
```

La salida de `MODULE LIST` debe incluir un módulo llamado `json`.

### Opción B: Compilar el módulo para una instalación existente

Si ya tiene Valkey instalado desde el gestor de paquetes de su sistema, puede compilar el módulo y cargarlo.

1. Instale las herramientas de compilación (por ejemplo, en Arch Linux):

```bash
sudo pacman -S --needed base-devel cmake git
```

2. Clone y compile:

```bash
git clone https://github.com/valkey-io/valkey-json.git
cd valkey-json
./build.sh
```

El resultado queda en `build/src/libjson.so`.

3. Copie la biblioteca a una ruta estable:

```bash
sudo mkdir -p /usr/local/lib/valkey
sudo cp build/src/libjson.so /usr/local/lib/valkey/
```

4. Añada la carga del módulo en `/etc/valkey/valkey.conf`:

```
loadmodule /usr/local/lib/valkey/libjson.so
```

5. Reinicie el servicio y verifique:

```bash
sudo systemctl restart valkey
valkey-cli MODULE LIST
```

Consideraciones:

- Compile el módulo contra una versión de Valkey compatible con la que ejecuta su servidor. Si el módulo se rechaza al cargar, el registro del servicio (`journalctl -u valkey`) indicará el motivo.
- Una actualización del paquete de Valkey puede dejar el módulo incompatible. Si el servicio no arranca tras actualizar, comente la línea `loadmodule` para recuperarlo y recompile el módulo.
- No use `MODULE LOAD` desde `valkey-cli` para una carga permanente. Valkey lo bloquea por defecto (`enable-module-command no`) y la carga no persistiría tras un reinicio.

### Verificación

Con la caché habilitada, ejecute dos veces cualquier consulta y revise:

```bash
valkey-cli KEYS '*'
valkey-cli TTL recent-anime
valkey-cli JSON.GET recent-anime
```

- `KEYS` debe listar las claves creadas.
- `TTL` debe devolver un valor positivo cercano a `CACHETTL * 60`. Un `-1` indica una clave sin expiración.
- `JSON.GET` debe devolver el documento almacenado.

### Rendimiento orientativo

| Situación | Tiempo típico |
|---|---|
| Consulta al sitio (sin caché o primera vez) | Cientos de milisegundos |
| Lectura desde Valkey | Alrededor de 1 ms |

Las cifras dependen de la red, del sitio de origen y del rate limiting. Los valores anteriores provienen de mediciones en un entorno local.

### Comportamiento ante fallos

El caché es una optimización y no una dependencia:

- Una clave inexistente se reporta internamente como un fallo de caché (`ErrCacheMiss`), distinto de un error real de Valkey, y la consulta continúa contra la fuente sin registrar advertencias.
- Si la lectura falla (servidor caído, documento corrupto), se registra una advertencia y la consulta continúa contra la fuente.
- Si la escritura falla (incluido un valor que no puede serializarse a JSON), se registra una advertencia y el resultado se devuelve igualmente al llamador.
- Solo un error de la fuente de datos llega al usuario.
- Un fallo al conectar con Valkey durante la creación del servicio sí se devuelve como error, porque indica un problema de configuración.

### Alternativa sin módulo JSON

Si no desea instalar `valkey-json`, deje `CACHEENABLED` en `false`. La librería funciona igual, sin caché.

---

## Cómo funciona

El proyecto sigue una arquitectura hexagonal (puertos y adaptadores):

```
tioanime.go                  API pública del scraper (paquete apianime)
errors.go                    Errores públicos
users.go                     Contrato y tipos públicos de usuarios
userstore/                   Adaptadores públicos de usuarios (sqlite/ y mysql/)
types/                       Alias públicos de los DTO
extract/                     Extractores de video
config/                      Configuración pública
pkg/logger/                  Registro con Zerolog

internal/
  domain/
    dto/                     Estructuras de datos
    services/                Servicios de TioAnime, usuarios, autenticación y cache-aside
    apperrors/               Errores normalizados (Kind), sentinelas y Wrap
  ports/                     Contratos: CachePort, ScraperPort, SQLPort, Token, ...
  adapters/
    scrapers/tioanime/       Cliente y parsers de TioAnime
    cache/                   Valkey, no-op y tokens en memoria
    cachefactory/            Elige el almacenamiento según la configuración
    videoextractor/          Extractores de URLs de video
    auth/                    Tokens JWT y hash de contraseñas
    sqlstore/                Usuarios con GORM (sqlite/ y mysql/)
    httpapi/                 API HTTP (en construcción)
  config/                    Carga de configuración
  mocks/                     Mocks de los puertos

documents/                   Diagramas de la base de datos

test/
  unit/                      Pruebas unitarias
  integration/tioanime/      Pruebas de integración
```

### Flujo de una consulta

1. El método público delega en el servicio correspondiente.
2. El servicio normaliza el identificador (minúsculas y sin espacios) y construye la clave de caché.
3. El patrón cache-aside consulta el caché. Si hay un acierto, devuelve el resultado.
4. Si hay un fallo de caché, ejecuta el scraper, que respeta un límite de peticiones por segundo.
5. El resultado se guarda en el caché con su tiempo de vida y se devuelve.
6. Cualquier error se normaliza con su servicio, operación y categoría antes de llegar al llamador.

### Decisiones de diseño

- **Puertos pequeños por capacidad.** Los servicios dependen de interfaces, no de implementaciones concretas. Esto permite probar con mocks y añadir nuevas fuentes sin modificar los servicios.
- **Caché deshabilitado como implementación no-op.** Cuando `CACHEENABLED` es `false`, se inyecta un adaptador que siempre devuelve un fallo de caché y descarta las escrituras. Los servicios no necesitan comprobar nada.
- **Errores normalizados.** Un tipo de error propio (`Error`) con servicio, operación y categoría (`Kind`) reemplaza a los `fmt.Errorf` dispersos. `Wrap` clasifica el error original (contexto cancelado, tiempo agotado, fallo externo) y evita envolverlo dos veces, y los errores sentinela (`ErrEmptyAnimeID`, `ErrInvalidEpisode`) describen las validaciones de entrada.
- **Fallo de caché diferenciado.** El puerto de caché expone `ErrCacheMiss` para distinguir una clave inexistente de un error real de Valkey.
- **Rate limiting.** El cliente limita las peticiones a la fuente para no sobrecargarla.

---

## Pruebas

```bash
# Todas las pruebas
go test ./...

# Solo pruebas unitarias
go test ./test/unit/...

# Solo pruebas de integración
go test ./test/integration/...

# Con cobertura
go test ./... -cover

# Una prueba concreta
go test ./... -v -run TestServiceSearch
```

| Tipo | Ubicación | Qué cubre |
|---|---|---|
| Unitarias | `test/unit/` | Caché, almacén de tokens, extractores de video y parsers de TioAnime |
| Integración | `test/integration/tioanime/` | Servicios y API pública (`Search`, `AnimeInfo`, `EpisodeStreamingProvider`, recientes y cancelación de contexto) |

Los mocks de los puertos están en `internal/mocks/mocks_tioanime.go`.

> [!NOTE]
> Las pruebas de integración consultan el sitio real de TioAnime, por lo que requieren conexión a internet y pueden fallar si la estructura HTML cambia. Las de caché y tokens necesitan un Valkey con el módulo JSON en ejecución, y las de extractores necesitan Chrome o Chromium.

> [!NOTE]
> Los adaptadores de SQLite y MySQL todavía no tienen pruebas en el repositorio.

---

## Preguntas frecuentes

**¿Es obligatorio usar Valkey?**
No. El caché es opcional y la librería funciona sin él.

**¿Funciona con Redis?**
El caché usa comandos `JSON.*`. Redis los ofrece mediante el módulo RedisJSON, pero esta librería está probada únicamente con Valkey y `valkey-json`.

**¿Por qué recibo advertencias `unknown command 'JSON.SET'`?**
El servidor no tiene el módulo JSON cargado. Consulte la sección [Caché con Valkey y JSON](#caché-con-valkey-y-json), o desactive el caché.

**¿Qué ocurre con AnimeFlv?**
Fue eliminado de la librería porque el servicio dejó de estar disponible.

**¿Los enlaces de reproducción caducan?**
Algunos servidores emiten URLs temporales. Ajuste `CACHETTL` a un valor menor si necesita enlaces más frescos.

**¿Puedo usarla en producción?**
El scraping depende de la estructura HTML del sitio de origen, que puede cambiar sin aviso. Monitorice los errores de las consultas y mantenga la librería actualizada.

**¿La librería crea archivos en mi equipo?**
El scraper no. El adaptador SQLite crea su base de datos en el directorio de configuración del usuario.

---

## Aviso legal

Este proyecto tiene fines educativos y personales. Respete los términos de servicio y el archivo `robots.txt` del sitio de origen.

Se espera que quien use la librería:

- Aplique límites de peticiones razonables.
- No sobrecargue el servicio de origen ni realice scraping masivo.
- Cite la fuente de los datos.
- No la use con fines comerciales sin autorización de los titulares correspondientes.

Los autores no se hacen responsables del uso que se haga de la librería.

---

## Licencia y contribuciones

Distribuido bajo licencia MIT. Consulte el archivo [LICENSE](LICENSE).

Las contribuciones son bienvenidas. Consulte [CONTRIBUTING.md](CONTRIBUTING.md) antes de abrir un pull request.

- Reportar errores: [Issues](../../issues)
- Proponer mejoras: [Discussions](../../discussions)
- Enviar código: [Pull Requests](../../pulls)

Autor: Steven ([@dst3v3n](https://github.com/dst3v3n))
