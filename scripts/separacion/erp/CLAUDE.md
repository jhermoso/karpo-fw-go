# CLAUDE.md — Karpo Go, el ERP

## Qué es

`jhermoso/karpo-erp-go` (**privado**): el ERP de Karpo en Go. Los **contextos de negocio**
(`contexts/`), el **anfitrión** que los monta en un proceso (`host/`) y sus **programas** (`cmd/`).
**Importa el framework por `go.mod`** (`github.com/jhermoso/karpo-fw-go`, público, GPL v2) como
cualquier otra aplicación: el framework no sabe que este repositorio existe. Para entender el
diseño, empezar por la arquitectura del framework (`docs/ARQUITECTURA.md` en su repositorio) y por
`docs/ANFITRION.md` de aquí.

| Carpeta | Qué |
|---|---|
| `contexts/<nombre>/` | Los 25 contextos de negocio (`contexts/CLAUDE.md`) |
| `contexts/archrules/` | Reglas de arquitectura del ERP (contextos a través de contratos, OpenTelemetry, publicadora de humo) |
| `host/`, `cmd/` | Composición y programas: `cmd/karpo` (SQLite, desarrollo: `go run ./cmd/karpo`), `cmd/karpo-postgres` (producción), `cmd/karpo-smoke*` (publicadoras de humo) |
| `integration/` | Módulo aparte: pruebas de los contextos contra servidores reales (`integration/CLAUDE.md`) |
| `e2e/`, `contracts/billing/` | Pruebas de extremo a extremo; casos de cálculo compartidos con Karpo C# |
| `front/angular/` | Configuración del motor de Angular de Karpo C# para los contextos de Go |
| `front/react/` | Front React (`@karpo/react`) |
| `docs/` | Un documento por contexto y por tema (`docs/CLAUDE.md`) |

El framework no está en este árbol: vive en `github.com/jhermoso/karpo-fw-go` y se baja del proxy
de módulos por su etiqueta (`v0.1.0`…). Para desarrollar los dos a la vez, un `replace` local en
`go.mod` (y en `integration/go.mod`) hacia tu copia del framework; **no se commitea**.

Lo que se hace ahora: converger con Karpo C# y Trench en el modelo común, las reglas y el contrato
HTTP, según el registro de decisiones comunes (`docs/DECISIONES-COMUNES.md`), y lo pendiente de
`BACKLOG.md`.

## Historia reescrita

Este repositorio nace del repositorio único anterior (`karpo-fw-go`, con framework y ERP juntos),
filtrado por rutas. En el repositorio público del framework se reescribió la historia para quitar
el ERP; la copia completa anterior está en el respaldo privado `karpo-fw-go-archivo` y, en local,
en `karpo-fw-go-antiguo`. Un commit de esa historia vieja no se vuelve a empujar a ninguna parte.

## Sesiones y proyectos hermanos

| Proyecto | Carpeta | Qué es |
|---|---|---|
| Karpo Go, framework | `C:\Git\Paranoia\karpo-fw-go` | El framework público. **Se lee, no se escribe** desde aquí |
| Karpo Go, ERP | este repositorio | — |
| Trench | — | El ERP original en C#; sigue evolucionando |
| Karpo C# | `C:\Git\Paranoia\Karpo` | Karpo en C#; su motor de Angular es también el front de Go |
| Theros | `C:\Git\Paranoia\Theros` | Generador de código; mide este ERP y compila lo que genera contra el framework |

- Cada proyecto tiene **una sola sesión de orquestación**. Un **carril** es una sesión lanzada
  para una sola tarea, en su propia rama y worktree: informa a la sesión que la lanzó, no fusiona.
- Los otros repositorios **sólo se leen**. Si hace falta un cambio en el framework, se anota y se
  pide a su sesión; mientras tanto, el ERP sigue con la última etiqueta publicada.
- Un cambio de este ERP no puede exigir una API nueva del framework sin una etiqueta nueva.

## Reglas fijas

### Git

- Ramas `feat/…`, `fix/…`, `docs/…`; los carriles, `carril/…`. Commits como
  `feat(shipments): …` o `docs: D-155: …`. Salen de `origin/main`.
- **Una rama y una PR por tarea**, con un commit al abrirla; los arreglos posteriores, en commits
  nuevos. A `main` no se empuja nunca; fusiona la sesión de orquestación, con la batería en verde,
  la integración incluida, y una revisión independiente sin bloqueos.
- Nunca se saltan los hooks (`--no-verify`). `--force` sólo si Javier lo pide.

### Datos

- **Seis motores:** SQLite (pruebas unitarias y `cmd/karpo`), PostgreSQL, Supabase, SQL Server,
  Oracle y MySQL (`integration/`). En producción, PostgreSQL o Supabase.
- **Los esquemas de Go y de C# son distintos a propósito** (D-1, D-127): lo común es el modelo,
  las reglas y el contrato HTTP; en esquema sólo convergen Trench y Karpo C#. Si lo que hace
  Trench es un error, se corrige aquí y se pide a su sesión que lo traslade (D-36).
- **Sólo bases desechables:** SQLite temporal en las pruebas, los contenedores de `integration/`
  en un slot propio y los que levanta `docs/SMOKE-MANUAL.md`. Nunca una base viva.
- Las migraciones: ver `contexts/CLAUDE.md`.

### Código

- **Dependencias:** ninguna nueva en un `go.mod` sin el visto bueno de Javier. Los drivers de base
  de datos sólo entran en los módulos aparte (`integration/`, `cmd/karpo-postgres/`,
  `cmd/karpo-smoke-postgres/`).
- **El dominio de cada contexto es puro:** el `domain/` de un contexto sólo usa la biblioteca
  estándar, `pkg/domain` del framework y su propio dominio. Sólo lo vigila el hook al escribir.
- **Los contextos se hablan a través de contratos**, no de dominios ajenos: lo comprueban las
  reglas de `contexts/archrules` y `host/archtest_erp_test.go`. Sus constantes `e` (este módulo) y
  `m` (el framework) no se confunden.
- **Secretos:** ninguno en código ni en configuración.
- **Sencillez:** la implementación más sencilla que cumpla; las dudas de diseño se resuelven
  antes de escribir código.
- **Idioma:** documentación, comentarios, commits y PR en español; identificadores y nombres de
  prueba en inglés.

### Documentación y decisiones

- El documento de cada contexto cambia en la misma rama que su código.
- **Registro de decisiones comunes** (`docs/DECISIONES-COMUNES.md`): lo mantiene la sesión de
  orquestación. Un carril que reciba una decisión de Javier escribe en su PR el texto de la fila.
- Lo pendiente va a `BACKLOG.md`.

## Comprobar

```
go build ./... && go vet ./... && go test -count=1 ./...
```

- **Formato** de los `.go` cambiados: `gofmt -l` sobre ficheros sueltos (el checkout puede tener
  CRLF; en Bash, `tr -d '\r' < f | gofmt -l`), nunca `gofmt -w` sobre una carpeta.
- **Publicadoras de humo** (`host/smoke`, etiqueta `smoke`), si se toca `host/` o un contexto:
  `go vet -tags smoke ./... && go test -tags smoke -count=1 ./host/smoke/... ./cmd/karpo-smoke/...`
- **Módulos aparte:** `go vet ./...` dentro de `integration/` y de `cmd/karpo-postgres/`;
  `go vet -tags smoke ./... && go test -tags smoke -count=1 ./...` dentro de
  `cmd/karpo-smoke-postgres/`.
- **Integración** (antes de fusionar, si se toca persistencia, esquema o el anfitrión): la suite
  de `integration/` en un **slot** propio (`integration/CLAUDE.md`), y `go test -count=1 ./...`
  dentro de `cmd/karpo-postgres/` con `KARPO_PG_DSN`. Tarda mucho: en segundo plano.
- **Un recorrido de punta a punta** con las publicadoras de humo: `docs/PUBLICADORA-DE-HUMO.md` y
  `docs/SMOKE-MANUAL.md`.
- **Sólo documentación:** basta con que ningún enlace relativo apunte a un fichero que no existe.
- La CI (`.github/workflows/ci.yml`) baja el framework del proxy de módulos de Go; no lo clona.

Trampas de esta máquina (Windows): un comando de PowerShell con `//` al principio de una línea se
bloquea, así que el código Go se escribe con las herramientas de edición, no con here-strings.

## Cómo informar a Javier

- **Siempre en español**, también al resumir lo que un subagente o una herramienta dijo en inglés.
- Informes cortos. Lo primero, el resultado; después, lo que no se ha ejecutado o comprobado.
- Cada informe que cierra una tarea termina con **un comando que él pueda ejecutar** y lo que
  debería ver.
- Como mucho tres decisiones por mensaje, y sólo las de producto o las irreversibles.
- Un término de una herramienta ajena se explica en una frase, con un ejemplo.
