# CLAUDE.md — Karpo Go, el framework

## Qué es

`jhermoso/karpo-fw-go` (público, GPL v2): **sólo el framework** de Karpo en Go. Es la traducción
idiomática del framework de Karpo C#, sobre DDD, arquitectura limpia y CQRS. No contiene
contextos de negocio ni anfitrión: el ERP es otro repositorio, privado, que lo importa por
`go.mod`. Para entender el diseño, empezar por `docs/ARQUITECTURA.md`.

| Carpeta | Qué |
|---|---|
| `pkg/` | El framework (reglas propias en `pkg/CLAUDE.md`) |
| `pkg/testing/enginetest/` | Arnés de motores para las pruebas de integración; sólo biblioteca estándar, sin drivers |
| `examples/parties/` | Ejemplo del framework y banco de pruebas de Theros |
| `integration/` | Módulo aparte: pruebas contra servidores reales (`integration/CLAUDE.md`) |
| `docs/` | Documentos de arquitectura, patrones, rasgos y esquema |

## Sesiones y proyectos hermanos

| Proyecto | Carpeta | Qué es |
|---|---|---|
| Karpo Go, framework | este repositorio | — |
| Karpo Go, ERP | `C:\Git\Paranoia\karpo-erp-go` | El ERP privado; importa este framework |
| Trench | — | El ERP original en C#; sigue evolucionando |
| Karpo C# | `C:\Git\Paranoia\Karpo` | Karpo en C# |
| Theros | `C:\Git\Paranoia\Theros` | Generador de código; compila lo que genera contra este framework |

- Cada proyecto tiene **una sola sesión de orquestación**. Un **carril** es una sesión lanzada
  para una sola tarea, en su propia rama y worktree: informa a la sesión que la lanzó y no
  fusiona, salvo que Javier teclee `/fusionar` en ella (D-166).
- Los otros repositorios **sólo se leen**. Si hace falta un cambio allí, se anota y se pide a su
  sesión de orquestación.
- **La API pública de `pkg/` es un contrato con versiones.** Un cambio que rompe a un consumidor
  exige versión nueva (`v0.1.1`, `v0.2.0`…): una etiqueta publicada no se rehace. Se avisa al
  ERP y a Theros, que genera código contra este framework.

## Reglas fijas

### Git

- **La historia se reescribió** (2026-10-16 y, al separar el ERP, el 2026-11-28). Una copia anterior
  puede conservar historia antigua; las ramas salen siempre de `origin/main`, y nunca se empuja
  un commit de la historia antigua (el hook lo comprueba).
- **Empezar una tarea:** `git fetch origin`, y `git worktree add <ruta> -b <rama> origin/main`.
  Ramas `feat/…`, `fix/…`, `docs/…`. Commits como `feat(persistence): …`.
- **Una rama y una PR por tarea**, con un commit al abrirla; los arreglos posteriores van en
  commits nuevos, sin reescribir lo empujado. A `main` no se empuja nunca.
- **Fusionar** es cosa de la sesión de orquestación, con la batería en verde y una revisión
  independiente sin bloqueos. Si Javier teclea **`/fusionar`** en cualquier sesión, carriles
  incluidos, esa sesión fusiona su PR con las mismas condiciones y avisa a la orquestadora
  (D-166 del registro de karpo-erp-go).
- Nunca se saltan los hooks (`--no-verify`). `--force` sólo si Javier lo pide.

### Nombres

El repositorio es público. El ERP original se llama **Trench**. Los nombres reales de terceros
que se quitaron de la historia no se escriben en ningún fichero, comentario, commit ni PR. En el
chat y en los mensajes entre sesiones, sí.

### Datos

- **Seis motores:** SQLite (pruebas unitarias), PostgreSQL, Supabase, SQL Server, Oracle y MySQL
  (`integration/`).
- **Sólo bases desechables:** SQLite temporal en las pruebas y los contenedores de `integration/`
  en un slot propio. Nunca una base viva: ni se lee, ni se borra, ni se recrea.

### Código

- **El framework nunca depende de drivers.** Los drivers de base de datos sólo entran en los
  módulos aparte (`integration/`, que los importa en `integration/drivers_test.go`).
- **Dependencias:** ninguna nueva en un `go.mod` sin el visto bueno de Javier.
- **El dominio es puro.** `pkg/domain` sólo usa la biblioteca estándar (y `shopspring/decimal`
  fuera de `pkg/domain` y `pkg/domain/spec`): lo comprueba `pkg/testing/archtest`, regla 1.
- **Secretos:** ninguno en código ni en configuración.
- **Sencillez:** la implementación más sencilla que cumpla; las dudas de diseño se resuelven
  antes de escribir código.
- **Idioma:** documentación, comentarios, commits y PR en español; identificadores y nombres de
  prueba en inglés.

## Comprobar

```
go build ./... && go vet ./... && go test -count=1 ./...
cd integration && go vet ./...
```

- **Formato** de los `.go` cambiados: `gofmt -l` sobre ficheros sueltos (el checkout puede tener
  CRLF; en Bash, `tr -d '\r' < f | gofmt -l`).
- **Integración** (si se toca persistencia o un dialecto): la suite de `integration/` en un
  **slot** propio, ver `integration/CLAUDE.md`. Tarda mucho: en segundo plano.
- **Sólo documentación:** basta con que ningún enlace relativo apunte a un fichero que no existe.
- La CI (`.github/workflows/ci.yml`) hace build, vet y test de la raíz y `go vet` de
  `integration/`; no levanta servidores.

**El hook** `.claude/hooks/guard.ps1` comprueba antes de ejecutar las reglas que se pueden
comprobar. Si se cambia, sus casos tienen que seguir pasando:
`pwsh -NoProfile -File .claude/hooks/guard.tests.ps1`.

Trampas de esta máquina (Windows): un comando de PowerShell con `//` al principio de una línea se
bloquea, así que el código Go se escribe con las herramientas de edición, no con here-strings.

## Cómo informar a Javier

- **Siempre en español**, también al resumir lo que un subagente o una herramienta dijo en inglés.
- Informes cortos. Lo primero, el resultado; después, lo que no se ha ejecutado o comprobado.
- Cada informe que cierra una tarea termina con **un comando que él pueda ejecutar** y lo que
  debería ver.
- Como mucho tres decisiones por mensaje, y sólo las de producto o las irreversibles.
- Un término de una herramienta ajena se explica en una frase, con un ejemplo.
