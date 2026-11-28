# Plan: separar karpo.fw.go (público) y karpo.erp.go (privado)

**Fecha**: 2026-11-14 · **Estado**: propuesta, pendiente de las decisiones de §6 · **Quién lo ejecuta**: la
sesión «Orquestador Karpo Go» (el repositorio es suyo) · **Leído de**: `jhermoso/karpo-fw-go`,
`origin/main` `ea4eba0` (13-nov). No se ha compilado ni ejecutado nada.

## 0. En una pantalla

- Hoy hay **un repositorio público** (`jhermoso/karpo-fw-go`, GPL v2) con **dos cosas**: el framework
  (`pkg/`, 182 ficheros Go) y el ERP (`contexts/`, 459 ficheros Go en 25 contextos, más `host/`,
  `front/`, `contracts/`, `e2e/`).
- **La frontera ya está limpia en un sentido**: ningún fichero de `pkg/` importa el ERP. La única
  pieza mezclada es `integration/`: 35 de sus 36 ficheros (todos pruebas) importan contextos.
- Resultado: **`karpo-fw-go`** (público, framework, licencia permisiva, versiones etiquetadas) y
  **`karpo-erp-go`** (privado, el ERP, que importa el framework como cualquier otra aplicación).
- **El ERP ya es público hoy**: separarlo no borra lo publicado (historia del repositorio y
  clones ajenos). Cuanto antes se haga, menos se expone.

## 1. Qué va a cada repositorio

| Ruta actual | Destino | Nota |
|---|---|---|
| `pkg/` | fw | El framework |
| `integration/` (driver por motor) | fw | Sólo el código no ERP: el adaptador de cada motor y su conformidad |
| `integration/*_context_test.go` y demás pruebas que importan contextos | erp | Pasan a un `integration/` del ERP |
| `examples/` | fw | No importa el ERP (comprobado) |
| `cmd/karpo-postgres`, `cmd/karpo-smoke*`, `cmd/karpo` | erp, salvo los que sólo usen `pkg/` | Revisar uno a uno |
| `contexts/`, `host/`, `front/`, `contracts/`, `e2e/` | erp | |
| `docs/` | repartir | Arquitectura, patrones, rasgos, esquema → fw; un documento por módulo (PARTIES, RRHH…) → erp |
| `docs/DECISIONES-COMUNES.md` | erp | Es negocio de todos los proyectos; privado |
| `README.md`, `CLAUDE.md`, `BACKLOG.md`, `.github/workflows/ci.yml` | los dos | Cada uno el suyo |

## 2. Pasos

1. **Congelar** `main` de `karpo-fw-go` mientras dura la separación (sin PR nuevas).
2. **Crear `jhermoso/karpo-erp-go` privado** a partir de un clon completo, conservando la historia,
   con `git filter-repo` quedándose con las rutas del ERP. *(`git filter-repo` reescribe un clon
   dejando sólo las rutas indicadas, con su historia.)*
3. **Módulo del ERP**: `module github.com/jhermoso/karpo-erp-go`; cambiar las importaciones de
   `karpo-fw-go/contexts/...` → `karpo-erp-go/contexts/...`; `require github.com/jhermoso/karpo-fw-go vX`
   (mientras no haya etiqueta, un `replace` local o una pseudo-versión).
4. **Limpiar `karpo-fw-go`**: borrar las rutas del ERP en un commit («el ERP pasa a karpo-erp-go»),
   dejar `integration/` sólo con lo del framework, rehacer README y CI.
5. **Licencia del framework** (decisión §6.1) y **primera etiqueta** `v0.1.0`.
6. **¿Reescribir la historia pública?** (decisión §6.2). Si sí, como el 2026-10-16/20: respaldo,
   `filter-repo` quitando las rutas del ERP de toda la historia, archivo del viejo, aviso a quien
   tenga clones. Si no, el ERP viejo sigue legible en la historia pública.
7. **Verificar**: `go build ./... && go vet ./... && go test ./...` en los dos, el ERP contra la
   etiqueta del framework; la batería de motores en los dos.
8. **Avisar** a Theros (§4) y a Karpo C# si cita rutas.

## 3. Riesgos

- `integration/` es el único corte con dependencias en los dos sentidos: hay que separar el
  adaptador por motor (fw) de las pruebas de contextos (erp) sin perder la batería de conformidad.
- Rutas y enlaces en documentos de otros proyectos (Theros, Karpo C#, registro común).
- Copias locales: `C:\Git\Paranoia\Karpo.Fw.Go` y `C:\Git\Paranoia\karpo-fw-go` son dos clones del
  mismo repositorio, con `main` locales viejas; tras la separación conviene volver a clonar.

## 4. Impacto en Theros

- **Lo que genera Theros importa sólo el framework** (`pkg/`), así que su dependencia sigue siendo
  `karpo-fw-go`. Hay que comprobarlo: `grep` de `karpo-fw-go/contexts` en `packs/karpo-go` y en
  `testdata/harness`.
- **Lo que Theros mide sí es el ERP**: el medidor, el extractor y los modelos `testdata/karpo_go/*`
  leen Parties, Seguridad, etc. de la copia fijada `.work/ref/karpo-fw-go-<commit>`. Pasarán a dos
  copias: el framework (para compilar lo generado, `.work/karpo-fw-go`) y el ERP (para medir,
  `.work/ref/karpo-erp-go-<commit>`), con dos commits fijados en vez de uno
  (`measure.FrameworkCommit` se desdobla).
- El CI de Theros saca el framework de un repositorio público sin secretos; el ERP privado
  necesitará credenciales en el CI (hoy desactivado) o medirse sólo en local.
- **Decisión de Javier (2026-11-28): Theros recibe una clave de sólo lectura** sobre `karpo-erp-go`,
  también para su CI. Ningún contexto pasa al framework (`host` arrastra los 25). La clave se crea
  en el paso irreversible, cuando exista el repositorio, y la guarda Theros como secreto, nunca en
  ficheros.
- Mover las copias fijadas es una tarea explícita de Theros que vuelve a medir; no la hace el
  orquestador de Karpo Go.

## 5. Orden con lo que está en curso

Theros prepara la demo (Go, monolito, Parties + Seguridad) contra `3d70d7f`. La separación no la
rompe mientras Theros no mueva su copia fijada: conviene hacerla **después de la demo** o, si es
antes, que Theros no mueva su copia hasta terminarla.

## 6. Decisiones de Javier (2026-11-14, cerradas)

1. **Licencia de `karpo-fw-go`**: sigue GPL v2.
2. **Historia pública**: se reescribe para quitar el ERP de toda la historia (respaldo, filter-repo, repositorio viejo archivado en privado, volver a clonar).
3. **Nombre**: `karpo-erp-go`.

## 7. Comprobado por el orquestador de Karpo Go (main ea4eba0, 2026-11-14)
- pkg/ y examples/ no importan contexts/ ni host/: 0 ficheros.
- integration/ es un módulo Go propio (su go.mod) con 40 ficheros; 35 importan contexts o host y van al ERP. Se quedan en el framework docker-compose.yml, go.mod, go.sum, integration_test.go y run.ps1; los adaptadores por motor viven en pkg/, así que la conformidad se queda entera en el framework.
- Los cuatro de cmd/ (karpo, karpo-postgres, karpo-smoke, karpo-smoke-postgres) importan el ERP: van todos al ERP.
- Estado: sólo preparación. No se ha creado el repositorio privado, no se han borrado rutas ni reescrito historia; las decisiones de §6 ya están tomadas; lo irreversible espera a la demo de Theros (§5).

### Pasos reversibles hechos (rama `refactor/preparar-separacion`, 2026-11-28)

Según el ensayo de separación (su análisis sigue sin commit en el worktree del ensayo; lo que hace falta del guion está copiado en «Cambios al guion», más abajo):

- **Las reglas de arquitectura del ERP salen de `pkg/`.** `pkg/testing/archtest` ya no lee
  `contexts/`, `cmd/` ni `host/`. La regla 7 (contextos a través de contratos), la parte de los
  contextos de la regla 9 (OpenTelemetry) y las reglas 10 y 11 (publicadora de humo, con su prueba
  de que muerden) están en `contexts/archrules`, que lee la ruta del módulo de su `go.mod`: siguen
  valiendo cuando el ERP sea `karpo-erp-go`. La regla 7 falla si no ve ninguna importación entre
  contextos, para no pasar en falso con un módulo equivocado.
- **Arnés de motores en `pkg/testing/enginetest`** (`Engines`, `Open`, `OpenWith`, `DotNetGUIDs`),
  sólo con la biblioteca estándar y `sqlrepo`, sin drivers: cada `integration/` importa en blanco
  los suyos en `integration/drivers_test.go`, un fichero propio que va a los dos lados. `integration/` usa el arnés en todos sus ficheros.
- **Tablas de Parties, una lista por lado.** El ERP tiene `dropPartiesTables` en
  `integration/parties_tables_test.go`; el framework, `dropExampleTables` en `integration_test.go`.
  Mientras compartan repositorio comparten bases de integración, y las tablas del contexto Parties
  apuntan a `parties`, así que la lista del framework lleva todavía las del ERP. **Tras separar, se
  reduce a las del ejemplo** (`parties`, `party_contacts` y las del migrador).
- **Constante `e` en las 24 pruebas de arquitectura de los contextos**: `const e` es el módulo del
  ERP y se usa en `e+"/contexts/..."`; `m` sigue siendo el framework. Hoy valen lo mismo.

Cambios al guion del ensayo (§5 de su análisis), comprobados en un clon desechable:

- `integration/parties_tables_test.go` y `contexts/archrules/` van al ERP (ya lo hacía la lista).
- `integration/drivers_test.go` va a los dos lados: se añade a `fw-paths.txt` y **no** a
  `erp-out.txt`. Sin él, la integración del ERP compila pero no abre ningún motor
  (`sql: unknown driver`) y `go mod tidy` le quitaría los drivers del `go.mod`.
- El bucle que añadía `const e` sobra; en su lugar, en el ERP:
  `sed -i "s#const e = \"$OLD\"#const e = \"$NEW\"#"` sobre los ficheros con `const e`.
- `integration/` del ERP: módulo `$NEW/integration`, `require` y `replace` de los dos módulos
  (el framework hacia su clon o su etiqueta, el ERP hacia `../`).
- Después de separar, en el framework: reducir `dropExampleTables` a `parties`, `party_contacts`,
  `schema_migrations` y `schema_migrations_lock`.
