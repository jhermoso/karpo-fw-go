# Plan: separación framework / ERP (tras el ensayo), vuelta 3

**Tarea**: ensayo-separacion-fw-erp · **Rol**: planificador · **Parte de**: `01-analisis.md` (vuelta 3, aprobada)
· **Rama**: `docs/ensayo-separacion` · **Sustituye a**: §2, §5 y §7 de `docs/plan/SEPARACION-FW-ERP.md`
(sus §1, §3, §4 y §6 siguen valiendo; la tarea C los funde y conserva el paso 2.4 «rehacer README
y CI», que aquí es §5.6).

Cambios respecto a la vuelta 2 (cinco hallazgos del juez): los drivers del ERP pasan a
`integration/drivers_test.go`, presente en los dos repositorios, y el guion comprueba sus cuatro
`require` tras `tidy` (§1, §5.1, §5.4–5.6); `main` local igual a `origin/main` en el paso 0 y el
remoto igual a `base.txt` antes del paso 3 (§5.7); respaldo con `clone --bare` (§5.7); la guarda
se adapta en el commit posterior al filtrado, con constantes en `main` (D6, §5.6), y F se queda
con lo que depende de la fecha de E (Sonnet bajo); menores: `module`→`e` y su aserción (§5.2),
encargo a Theros con dos `require` (§6, D), comprobaciones de vacío con `test -z` (§5.4),
README y CLAUDE.md del ERP (§5.6).

Cambios respecto a la vuelta 1 (hallazgos del juez): lista y borrado de refs remotas y re-clonado
con rutas fijas (§5.7); commit posterior al filtrado en cada clon, con su contenido (§5.6); quién
ejecuta E y qué pasa con la guarda (§4 D6, §6); transición de `enginetest` en `main` y dónde vive
`dropPartiesTables` (§5.1); `integration/go.mod` del ERP (§5.5); comprobación de nombres sobre la
historia (§5.4); la tarea B pasa a Sonnet medio; menores (§0, §5.2, §4 D5).

## 0. En una pantalla

- El ensayo en clones desechables salió bien: framework filtrado en 1,3 s (169 commits, 795 KiB) y
  ERP filtrado en 1,5 s (587 commits, 10,51 MiB). El ERP pasa en verde contra el framework por
  `replace` y por etiqueta local `v0.1.0`.
- Antes de lo irreversible quedan **tres arreglos en `main`, los tres de la tarea A** y reversibles:
  las 4 pruebas de `archtest` que son reglas del ERP, el arnés de motores (`enginetest`) y la
  constante `e` en las 24 pruebas de arquitectura (con los drivers en su propio fichero). El guion
  (tarea B) hace además el **commit posterior al filtrado** de cada clon, que adapta también la
  guarda del repositorio.
- Lo irreversible son **cinco pasos en orden** (§5.7), con sus comandos exactos. Los ejecuta
  **Javier en su terminal**: la guarda del repositorio los deniega a cualquier sesión, y se deja así.
- No es una tarea de dominio: no se crean agregados, eventos, tablas ni rutas (§2).

## 1. Contextos delimitados afectados

Ninguno cambia de comportamiento. Cambia dónde viven:

| Qué | Cambio |
|---|---|
| Los 25 contextos de `contexts/`, `host/`, `cmd/`, `front/`, `contracts/`, `e2e/` | Pasan a `karpo-erp-go`; su ruta de importación pasa de `github.com/jhermoso/karpo-fw-go/...` a `github.com/jhermoso/karpo-erp-go/...` |
| Las 24 pruebas de arquitectura de los contextos (`const m = "<módulo>"`) | Ganan `const e`: en `main` vale `m`; tras filtrar, `"github.com/jhermoso/karpo-erp-go"` |
| `examples/parties` | Se queda en el framework, sin cambios |
| `integration/` | Se parte: el framework conserva `integration_test.go`, `parties_helpers_test.go`, `drivers_test.go` y la conformidad; al ERP van los 36 ficheros que lo importan y una copia de `parties_helpers_test.go` y de `drivers_test.go` |
| `.claude/hooks/guard.ps1` | Va a los dos repositorios; en cada uno, su constante de repositorio propio (§5.6) |

## 2. Artefactos y patrones obligatorios

- **`pkg/domain` y `pkg/application`**: no aplican. No hay nada de negocio que modelar; crear un
  artefacto de dominio para mover ficheros sería complejidad innecesaria.
- **Migraciones**: ninguna. **Rutas HTTP**: ninguna.
- **Lo único que se añade al framework** es `pkg/testing/enginetest`, junto a `archtest`. Sigue la
  regla de `integration/integration_test.go`: el framework nunca depende de drivers.

## 3. Librerías de terceros

| Candidata | Coste | Complejidad | Funcionalidad | Licencia | Elegida |
|---|---|---|---|---|---|
| `git filter-repo` (herramienta, no entra en `go.mod`) | 0 | Baja: dos órdenes, 1,5 s medidos | Corte por rutas con historia; `--invert-paths` | MIT | **Sí** |
| `git filter-branch` | 0 | Alta, lenta; Git la desaconseja | La misma | GPL v2 | No |
| BFG Repo-Cleaner | 0 | Media; requiere Java | Pensada para blobs, no para rutas | GPL v3 | No |
| `git subtree split` | 0 | Media; un directorio por corte | No sirve para «todo menos `pkg/`» | GPL v2 | No |

**Ninguna dependencia nueva en ningún `go.mod`.** `enginetest` sólo usa la biblioteca estándar y
`pkg/persistence/sqlrepo`.

## 4. Consecuencias (tres niveles)

**D1. Reescribir la historia pública y etiquetar `v0.1.0` (decidido el 2026-11-14).**
1. El commit `3d70d7ff25de` y todos los anteriores dejan de existir en el remoto.
2. La pseudo-versión de `platform/go.mod` de Theros deja de resolverse con `GOPROXY=direct`.
3. Theros mueve sus dos copias en el mismo tramo (tarea D). Además, `v0.1.0` no se puede rehacer
   una vez en sum.golang.org: un error en el framework se arregla sólo con `v0.1.1`.

**D2. Publicar el arnés como `pkg/testing/enginetest`.**
1. `integration/` del ERP compila (hoy `go vet` falla con `undefined: engines`).
2. La matriz de motores vive en un solo sitio; un motor nuevo llega al ERP en la siguiente versión.
3. Es API pública: cambiar sus firmas exige versión nueva. Por eso sólo un tipo y tres funciones.

**D3. Mover al ERP las 4 pruebas de `archtest` que leen `contexts/`, `cmd/` o `host/smoke`.**
1. El framework pasa `go test ./...` solo.
2. Las reglas siguen vigiladas en el ERP con `archtest.Imports` y `archtest.FindProjectRoot`, que son públicas.
3. `TestSmoke_TheRuleBites` se mueve con ellas para que la regla siga probando que muerde.

**D4. Theros con clave de despliegue de sólo lectura (pendiente de Javier, §8).**
1. Theros sigue midiendo el ERP en local y en CI.
2. Es una credencial más que custodiar y rotar, en los secretos de `jhermoso/theros`.
3. Si Javier dice que no, el medidor de Theros sólo corre en local.

**D5. Fusionar `feat/mapas-pmtiles` y congelar las ramas antes.**
1. Hoy no tiene commits propios (0 sobre `main`): el efecto es nulo. Si al fusionarse añade algo
   bajo `pkg/` o `docs/`, se revisa `fw-paths.txt`.
2. Ramas vivas, medidas el 2026-11-28 con `git diff --name-only main...<rama>`: de las 26 ramas con
   worktree, sólo dos tienen cambios. Son `feat/parties-documento-repetido-en-la-party` (7 ficheros,
   ninguno en `pkg/`) y `prueba/juntar-2026-11-06` (69 ficheros, 5 en `pkg/` o `examples/`). Las
   demás, entre ellas `feat/fw-aprobaciones` y `feat/d153-facturacion-parcial`, ya están en `main`.
3. Precondición de E: esas dos se fusionan o se abandonan, y se quitan todos los worktrees. Tras el
   filtrado, ninguna base antigua existe en ninguno de los dos repositorios.

**D6. E la ejecuta Javier a mano; la guarda se adapta en el commit posterior al filtrado.**
1. `.claude/hooks/guard.ps1` deniega `push --mirror` y `...:main`, pregunta en `--force` y
   `--delete`, y `Test-OldHistory` rechaza los commits filtrados anteriores al 2026-10-17.
   Cambiarla sería configuración persistente (decisión de Javier) y abriría la puerta a todas las
   sesiones.
2. Javier ejecuta los comandos de §5.7 en su terminal. La guarda actúa sobre las herramientas de
   Claude, no sobre su terminal, y no se salta ningún hook.
3. La guarda copiada al ERP sin cambios lo bloquearía: la línea 83 (`$siblingRoot`) trata
   `C:/Git/Paranoia/karpo-erp-go` como repositorio hermano y deniega todo Write/Edit allí, también
   a la sesión del propio ERP; la 250 exige un `origin` `karpo-fw-go`; la 275 admite sólo
   `karpo-fw-go/contexts/<ctx>/domain`. Por eso **no puede quedar para F** (F no podría escribir
   en el ERP): en `main` (tarea B) la guarda saca a constantes el repositorio propio y el módulo
   del framework, y el commit posterior al filtrado de cada clon cambia sólo lo suyo (§5.6). No se
   admiten los dos repositorios en una misma guarda: rompería la regla de `CLAUDE.md` de que los
   hermanos sólo se leen. Tras E, F hace lo que depende de la fecha de E, en los dos
   repositorios: `$rewriteCutoff` (línea 57) pasa a la fecha de E (los commits viejos ya estarán
   en `origin/main`) y se retiran la regla y el mensaje del `pushurl` inválido (líneas 112–113).

## 5. Diseño detallado

### 5.1 `pkg/testing/enginetest` y la transición de `integration/` (tarea A)

`pkg/testing/enginetest/enginetest.go`, extraído de `integration/integration_test.go` (líneas 46–94):

```go
type Engine struct {
    Name    string
    Env     string
    Driver  string
    Dialect sqlrepo.Dialect
}
func Engines() []Engine                                                       // copia nueva cada vez
func Open(t testing.TB, e Engine) *sqlrepo.DB                                 // Skip si la variable está vacía
func OpenWith(t testing.TB, e Engine, adjust func(string) string) *sqlrepo.DB
```

Transición en `main`, en un solo commit de A y sin alias:
1. `integration_test.go` borra `engine`, `engines`, `open` y `openWith`, y pasa a usar `enginetest`.
2. Se reescriben los 34 ficheros de `integration/` que usan el arnés: `engines` →
   `enginetest.Engines()` (34), `open(` → `enginetest.Open(` (32), `openWith(` →
   `enginetest.OpenWith(` (2), y `e.name` → `e.Name` (también `e.env`, `e.driver` y `e.dialect` si
   aparecen). Comprobación: `go vet ./...` en `integration/` en verde.
3. `resetParties` y `dropPartiesTables` salen de `integration_test.go`, sin cambios, a un fichero
   nuevo: **`integration/parties_helpers_test.go`**. Hoy los usan 19 ficheros (18 del ERP más
   `integration_test.go`). En el filtrado, ese fichero **se queda en los dos repositorios**: está en
   `fw-paths.txt` y no está en `erp-out.txt`. Así no hay doble declaración en `main` y no hay que
   tocarlo después; cada copia evoluciona por su lado.
4. Los cuatro `_` de drivers (`go-sql-driver/mysql`, `pgx/v5/stdlib`, `go-mssqldb` y
   `go-ora/v2`, hoy en `integration_test.go:26-29`) salen a un fichero propio,
   **`integration/drivers_test.go`** (paquete `integration`, sólo esas importaciones). Se trata como
   `parties_helpers_test.go`: está en `fw-paths.txt`, no está en `erp-out.txt` y se queda en los
   dos repositorios. `enginetest` no los lleva: el framework no depende de drivers.
5. `enginetest_test.go`: `Engines()` da los 6 nombres esperados y dos llamadas no comparten el
   slice; `Open` con la variable vacía llama a `Skip` (con un `testing.TB` falso).

### 5.2 Las 4 pruebas de `archtest` (tarea A)

Se mueven a **`host/archtest_erp_test.go`** (paquete `host_test`), con sus auxiliares de
`smoke_test.go`:
- `TestContexts_DependOnEachOtherThroughContracts`;
- la parte de `contexts` de `TestOpenTelemetry_StaysOutOfTheFramework` (la de `pkg` y `examples`
  se queda);
- `TestSmoke_IsNotImportedByThePrograms` y `TestSmoke_StaysBehindItsTag`;
- y, con ellas, `TestSmoke_TheRuleBites`.

El fichero declara lo suyo:
- `const m = "github.com/jhermoso/karpo-fw-go"` y `const e = m` (tras filtrar, `e` es el ERP);
- no usa `module` (la constante de `archtest_test.go:12`, que se queda en el framework):
  `readSmoke`, `TestSmoke_TheRuleBites` y `module+"/contexts/"` pasan a `e`;
- `TestModule_IsTheOneInGoMod`: ejecuta `go list -m` en la raíz y falla si `e+smokePackage` no
  empieza por esa ruta. Así `e` no puede quedarse apuntando al framework en el ERP sin que nadie lo
  note (los dos lados de `TheRuleBites` usan la misma constante y no lo verían);
- `func root(t *testing.T, parts ...string) string`, igual que la de `archtest_test.go`: llama a
  `archtest.FindProjectRoot(".")`, que sube desde `host/` hasta el primer `go.mod`, el de la raíz
  (en `main` y en el ERP).

### 5.3 Constante `e` (tarea A)

`const e = m` en las 24 pruebas; `m+"/contexts…"`, `m+"/host…"`, `m+"/cmd…"` y `m+"/contracts…"`
pasan a `e+…`. Tras filtrar sólo cambia esa línea en cada fichero.

### 5.4 Guion reproducible (tarea B)

`scripts/ensayo-separacion.sh [ref] [dir]` (bash de Git para Windows), a partir del §5 de
`01-analisis.md`:
- `ref` vale `main` por defecto. `dir` vale `$TEMP/ensayo-sep-<timestamp>` por defecto; para E se
  pasa la ruta fija **`/c/Git/Paranoia/separacion-final`**, que no debe existir. Lo primero que
  imprime es `DIR=<ruta>`.
- `set -euo pipefail`, sin `|| true`: falla si algo sale en rojo.
- Hace el filtrado, el commit posterior de cada clon (§5.6) y la etiqueta local `v0.1.0` sobre el
  commit del framework.
- Lo primero: `BASE=$(git -C <repo> rev-parse <ref>)`; lo imprime como `BASE=<sha>` y lo guarda
  en `$F/base.txt` (§5.7 lo compara con el remoto antes del paso 3).
- **Vacíos sin abortar.** Con `set -euo pipefail`, un `grep` sin resultados sale con 1 y
  abortaría en el caso bueno; y `! … | grep -q` da verde en el malo (`grep -q` corta la tubería,
  `git` muere con SIGPIPE, 141, y la negación lo tapa). Regla para todo `grep` del guion: el vacío
  se comprueba con `test -z "$(… | grep … | head -5)"`; el estado de una sustitución dentro de
  `test` no aborta.
- Comprueba que en el framework no queda ninguna ruta del ERP:
  `test -z "$(git -C fwpub log --all --name-only --format= | grep -E '^(contexts|host|cmd|front|contracts|e2e)/' | head -5)"`.
  **Contraprueba:** la misma expresión sobre el clon sin filtrar debe dar no vacío
  (`test -n "$(…)"`); si no, la expresión está mal y el guion aborta.
- **Drivers:** tras `go mod tidy` en `erp/integration`, un bucle aborta si falta alguno:
  `for d in github.com/go-sql-driver/mysql github.com/jackc/pgx/v5 github.com/microsoft/go-mssqldb github.com/sijms/go-ora/v2; do grep -q "$d " erp/integration/go.mod; done`
  (aquí sí conviene que un `grep -q` sin acierto aborte; no hay tubería).
- **Guarda:** `pwsh -NoProfile -File .claude/hooks/guard.tests.ps1` en `fwpub` y en `erp`, en verde.
- **Nombres:** saca `$bannedHashes` y `Test-BannedName` de `guard.ps1` a
  `.claude/hooks/banned-names.ps1`, que `guard.ps1` carga con `. $PSScriptRoot/banned-names.ps1`
  (las pruebas de la guarda siguen en verde). Añade `scripts/comprobar-nombres.ps1`, que lee la
  entrada estándar entera, la pasa por `Test-BannedName` y sale con 1 si hay acierto, sin imprimir
  la palabra. El guion ejecuta:
  `git -C fwpub log -p --all --format='%an %ae%n%cn %ce%n%B' | pwsh -NoProfile -File scripts/comprobar-nombres.ps1`.
  Ningún fichero contiene el nombre.
- Ejecuta build, vet y test del framework, y `go vet ./...` en `fwpub/integration`.
- Ejecuta build, vet y test del ERP con `replace` (copia `erp-replace`) y `go vet ./...` en su
  `integration/`.
- Ejecuta build, vet y test del ERP con la etiqueta (GOPRIVATE, GOPROXY=direct e insteadOf hacia
  `file://`), como en el análisis.
- No contiene `gh`, `push` ni nada sobre un remoto.

Qué debe verse: `DIR=…`, dos `size-pack` (~0,8 MiB y ~10,5 MiB), los bloques en verde y, como
última línea, `SEPARACION OK fw=<sha> erp=<sha>`, que sólo sale si además pasaron la contraprueba,
los cuatro drivers y las pruebas de la guarda en los dos clones.

### 5.5 `go.mod` del ERP tras el commit posterior

Raíz (`erp/go.mod`): `module github.com/jhermoso/karpo-erp-go` y
`require github.com/jhermoso/karpo-fw-go v0.1.0`, **sin `replace`**. Para el ensayo con `replace`,
el guion trabaja en una copia (`erp-replace`) con
`go mod edit -replace=github.com/jhermoso/karpo-fw-go=../fwpub`, que no se commitea.

`erp/integration/go.mod`, salvo los `require` indirectos que pone `go mod tidy`. Que conserve los
cuatro drivers no lo garantiza este texto sino el guion (bucle de §5.4), porque `drivers_test.go`
los importa:

```
module github.com/jhermoso/karpo-erp-go/integration

go 1.27.0

require (
	github.com/go-sql-driver/mysql v1.10.1
	github.com/jackc/pgx/v5 v5.11.0
	github.com/jhermoso/karpo-erp-go v0.0.0
	github.com/jhermoso/karpo-fw-go v0.1.0
	github.com/microsoft/go-mssqldb v1.11.2
	github.com/sijms/go-ora/v2 v2.9.0
)

replace github.com/jhermoso/karpo-erp-go => ../
```

En `erp-replace` se añade, además, `replace github.com/jhermoso/karpo-fw-go => ../../fwpub`.
El `integration/go.mod` del framework no cambia (`replace github.com/jhermoso/karpo-fw-go => ../`).

### 5.6 Commit posterior al filtrado (lo hace el guion; los ficheros los prepara C)

Los ficheros nuevos del framework se preparan en `main` bajo **`scripts/separacion/fw/`**. Esa
carpeta no está en `fw-paths.txt`, así que sólo entra en la historia pública a través de este
commit; el guion copia su contenido.

**Framework** (`fwpub`, rama `solo`), commit «chore: el framework queda solo, sin el ERP»:
- `fw-paths.txt` añade `.gitignore` e `integration/parties_helpers_test.go`;
- desde `scripts/separacion/fw/`:
  - `README.md`, sólo del framework; sustituye al filtrado, que describe `contexts/`;
  - `CLAUDE.md` del framework;
  - `.github/workflows/ci.yml`: build, vet y test de la raíz y `go vet` de `integration/`, sin
    clonar nada privado;
  - `.claude/settings.json` (sólo el hook) y `.claude/hooks/banned-names.ps1`;
- `fw-paths.txt` añade también `integration/drivers_test.go`, `.claude/hooks/guard.ps1` y
  `.claude/hooks/guard.tests.ps1`. **La guarda no se copia de `scripts/separacion/fw/`**, para no
  mantener a mano una segunda copia: el guion la deriva del original y sólo quita la rama
  `contexts/` de la regla de dominio puro (hoy líneas 273–275: el `-match` acepta sólo
  `pkg/domain` y desaparece la línea `$ok +=`) y las dos pruebas de `guard.tests.ps1` sobre
  `contexts/orders/domain` (hoy líneas 108–109);
  - `scripts/comprobar-nombres.ps1`;
- `BACKLOG.md` y el resto de `.claude/` no pasan: son del ERP;
- la etiqueta local `v0.1.0` va sobre este commit.

**ERP** (`erp`, rama `solo`), commit «chore: el ERP importa el framework por go.mod»:
- el módulo y las importaciones (el `sed` del análisis);
- `const e = "github.com/jhermoso/karpo-erp-go"` en las 24 pruebas y en `host/archtest_erp_test.go`;
- `go.mod` e `integration/go.mod` de §5.5, con sus `go.sum` (`go mod tidy` con la etiqueta local);
- `.github/workflows/ci.yml` del ERP: cambia el módulo y ya no clona el framework, que se baja del
  proxy;
- **la guarda:** sólo la constante del repositorio propio pasa a `karpo-erp-go` (de ella dependen
  las líneas 83, 250 y 275 de hoy); la 274 (`…/pkg/domain`) usa siempre la del framework. En
  `guard.tests.ps1`, de las 11 líneas con el nombre del repositorio cambian la 55 (clon limpio →
  `C:/Git/Paranoia/karpo-erp-go`), la 101 y la 111 (checkout propio) y la 109 (import de
  `karpo-erp-go/contexts/orders/domain`). No cambian la 4 (comentario), la 84
  (`karpo-fw-go/pkg/domain` sigue siendo el framework) ni la 34, 35, 39, 40 y 41 (`pushurl` y
  push), que son de F;
- `README.md` y `CLAUDE.md` propios, preparados por C en **`scripts/separacion/erp/`**: la
  descripción pasa a «ERP privado que importa el framework por go.mod»; la tabla de carpetas, sin
  `pkg/`; los proyectos hermanos, con el framework como hermano (se lee, no se escribe); y un
  párrafo sobre la historia reescrita y `karpo-fw-go-archivo`.

Se empujan **esas dos ramas `solo`**. `erp-replace` y `erptag` quedan sólo como ensayo.

### 5.7 Pasos irreversibles: comandos exactos (Javier, en su terminal, en este orden)

Precondiciones (`main` sin protección de rama, medido el 2026-11-28: `gh api
repos/jhermoso/karpo-fw-go/branches/main/protection` da 404 «Branch not protected»; se vuelve a
mirar antes de E, porque una protección rechazaría el `--force`):
- A–C fusionadas, y también `feat/mapas-pmtiles`;
- las dos ramas de D5, fusionadas o abandonadas;
- `git -C C:/Git/Paranoia/karpo-fw-go worktree list` muestra sólo `main`;
- Theros con la tarea D lista;
- proxy.golang.org comprobado con
  `curl https://proxy.golang.org/github.com/jhermoso/karpo-fw-go/@v/list`.

```bash
F=/c/Git/Paranoia/separacion-final
FW=https://github.com/jhermoso/karpo-fw-go.git
ERP=https://github.com/jhermoso/karpo-erp-go.git
ARCH=https://github.com/jhermoso/karpo-fw-go-archivo.git

# 0. Preparación (reversible). main local igual al remoto; luego el guion en la ruta fija.
git -C /c/Git/Paranoia/karpo-fw-go fetch origin
test "$(git -C /c/Git/Paranoia/karpo-fw-go rev-parse main)" = "$(git -C /c/Git/Paranoia/karpo-fw-go rev-parse origin/main)"
#    Si falla: git -C /c/Git/Paranoia/karpo-fw-go pull --ff-only y se repite el paso 0.
#    El guion imprime BASE=<sha> y lo guarda en $F/base.txt; debe acabar en «SEPARACION OK».
bash /c/Git/Paranoia/karpo-fw-go/scripts/ensayo-separacion.sh main $F
git ls-remote --refs --heads --tags $FW | awk '{print $2}' | grep -vx 'refs/heads/main' > $F/refs-a-borrar.txt
wc -l $F/refs-a-borrar.txt     # hoy 101; Javier lo lee entero antes de seguir

# 1. ERP privado
gh repo create jhermoso/karpo-erp-go --private
git -C $F/erp push $ERP solo:refs/heads/main

# 2. Respaldo completo, privado (antes de tocar nada público)
gh repo create jhermoso/karpo-fw-go-archivo --private
git clone --bare $FW $F/archivo.git          # --bare no trae refs/pull/*, que GitHub rechaza
git -C $F/archivo.git push --mirror $ARCH
git -C $F/archivo.git for-each-ref | wc -l   # hoy 102 (101 + main)
git ls-remote --refs $ARCH | wc -l           # el mismo número

# 3. Reescritura pública: main, y borrado de las refs viejas de la lista
#    Antes: nadie ha fusionado nada en el remoto desde el paso 0.
test "$(git ls-remote $FW refs/heads/main | cut -f1)" = "$(cat $F/base.txt)"
#    Si falla: rm -rf $F y se vuelve al paso 0 (karpo-erp-go y el archivo ya existen: en el
#    paso 1 el push lleva --force, porque aún nadie usa karpo-erp-go; el paso 2 se repite igual).
git -C $F/fwpub push --force $FW solo:refs/heads/main
xargs -n 20 git -C $F/fwpub push $FW --delete < $F/refs-a-borrar.txt
#    Si falla a medias: se regenera refs-a-borrar.txt con la misma orden del paso 0 y se repite;
#    es idempotente.
git ls-remote $FW              # sólo HEAD y refs/heads/main (más refs/pull/*, que no se pueden borrar)

# 4. Primera versión (sólo esa etiqueta)
git -C $F/fwpub push $FW refs/tags/v0.1.0

# 5. Volver a clonar las copias locales (lo viejo se renombra, no se borra)
mv /c/Git/Paranoia/karpo-fw-go /c/Git/Paranoia/karpo-fw-go-antiguo
git clone $FW /c/Git/Paranoia/karpo-fw-go
git clone $ERP /c/Git/Paranoia/karpo-erp-go
#    Si sigue existiendo el checkout C:/Git/Paranoia/Karpo.Fw.Go, se renombra igual (Karpo.Fw.Go-antiguo).
#    El orquestador avisa a Theros y a Karpo C# por sus sesiones.
```

Qué debe verse: tras el paso 1, el primer CI del ERP falla al resolver
`karpo-fw-go v0.1.0`, porque la etiqueta aún no es pública; se relanza tras el paso 4 y pasa a
verde (no se reordenan los pasos). Tras el 2, los dos recuentos iguales. Tras el paso 3, `ls-remote` sin ramas viejas; tras el 4,
`go list -m github.com/jhermoso/karpo-fw-go@v0.1.0` responde desde cualquier máquina.

Lo que la reescritura no borra: forks, `refs/pull/*`, la caché de GitHub (se pide la purga a
soporte con la lista de SHA sacada de las ramas de `$F/archivo.git`; el respaldo **no incluye
`refs/pull/*`**, hoy 125, y la historia completa queda además en `karpo-fw-go-antiguo`) y lo que proxy.golang.org ya tenga.

## 6. Reparto en tareas

| Tarea | Qué | Depende de | Modelo y esfuerzo | Por qué |
|---|---|---|---|---|
| A | §5.1–5.3 en `main`: `enginetest`, reescritura de los 34 ficheros, `parties_helpers_test.go`, las 4 pruebas a `host/` y la constante `e` | — | Sonnet, medio | Mecánico; unos 60 ficheros y una API pública pequeña |
| B | §5.4–5.6: guion (con `BASE`, contraprueba, `test -z`, bucle de drivers y pruebas de la guarda en los dos clones), `banned-names.ps1`, `comprobar-nombres.ps1`, constantes en `guard.ps1` y los dos commits posteriores (con el cambio de la guarda en cada clon) | A | Sonnet, medio | Cinco piezas (guion bash, dos scripts PowerShell, la guarda con constantes y los dos commits), todas con prueba propia; nada de diseño abierto, así que no hace falta Opus |
| C | Fundir este plan en `docs/plan/SEPARACION-FW-ERP.md` y escribir `scripts/separacion/fw/` (README, CLAUDE.md y ci.yml del framework) y `scripts/separacion/erp/` (README y CLAUDE.md del ERP) | — | Sonnet, bajo | Texto nuevo, no sólo copia |
| D | Encargo a Theros: segunda copia fijada; `platform/` (módulo propio de Theros, según `00-entrada-theros.md`, Theros `b89bcf71`; su `go.mod` no se ha podido leer aquí) con dos `require`: `github.com/jhermoso/karpo-fw-go v0.1.0` y `github.com/jhermoso/karpo-erp-go`, éste por `replace` a la copia fijada en local y con `GOPRIVATE=github.com/jhermoso/karpo-erp-go` más la clave en CI | Decisión 1 | La sesión de Theros | Su repositorio |
| E | §5.7 | A–D, guion en verde, señal | **Javier a mano**; el orquestador lanza el paso 0 y revisa las salidas | La guarda lo deniega a las sesiones (D6) |
| F | En los dos repositorios: `$rewriteCutoff` a la fecha de E y fuera la regla y el mensaje del `pushurl` (con sus pruebas 34–41); memoria del orquestador | E | Sonnet, bajo | Pocas líneas, pero en una guarda de seguridad y en dos repositorios, con `guard.tests.ps1` en verde en ambos; Haiku arriesga dejar una regla a medias |

Orden: A y C en paralelo, B tras A y D en paralelo con A–C; E al final y F tras E. El guion se
relanza tras fusionar `feat/mapas-pmtiles` y otra vez justo antes de E (paso 0).

## 7. Pruebas

- **Comprobar** de `CLAUDE.md` en verde en `main` tras A, y `go vet ./...` en `integration/`.
- `enginetest_test.go`: los 6 nombres, la copia y el salto por variable vacía.
- Las pruebas movidas pasan en `host/`, y `TestSmoke_TheRuleBites` demuestra que la regla muerde.
- Las pruebas de la guarda en verde tras extraer `banned-names.ps1`. `comprobar-nombres.ps1` se
  prueba con `KARPO_GUARD_EXTRA_HASHES`: con acierto sale 1 y sin acierto sale 0.
- `TestModule_IsTheOneInGoMod` en `host/`: en verde en `main` y en el ERP; en el ERP, con `e`
  puesta a mano al framework, falla.
- Pruebas de la guarda con constantes en `main` (B), sin cambio de comportamiento, y en `fwpub` y
  `erp` dentro del guion.
- La contraprueba del `grep` de rutas (no vacío sobre el clon sin filtrar) y el bucle de los
  cuatro drivers tras `tidy`.
- El guion de B acaba en `SEPARACION OK`: es la prueba de la separación.
- **Mutación**: no se toca el dominio. En `enginetest`, `gremlins` (§8 de `docs/FORMA-DE-TRABAJO.md`);
  si no arranca, consta como «no ejecutada».
- Integración en contenedores: excluida por el encargo; queda para antes de E.

## 8. Decisiones para Javier

1. **Clave de despliegue de sólo lectura para Theros** sobre `karpo-erp-go`, también en su CI.
2. **La señal única** para §5.7, que ejecuta él en su terminal tras ver `SEPARACION OK` y leer
   `refs-a-borrar.txt`.

## 9. Consultas al asesor

Las de la vuelta 3 (drivers, `main` desactualizado, respaldo, guarda y menores) están respondidas
e incorporadas. No quedan abiertas.

## 10. No comprobado

- La integración en contenedores.
- El acceso de Theros al repositorio privado.
- Lo que haya en proxy.golang.org para este módulo.
- `enginetest`, `banned-names.ps1` y el commit posterior: son diseño y no están escritos.
- La purga de la caché de GitHub.
- `front/` y `e2e/` del ERP.
- Las consecuencias de la GPL v2 para Theros.
- Si el checkout `C:/Git/Paranoia/Karpo.Fw.Go` sigue en uso.
- `platform/go.mod` de Theros: no se ha podido leer; el encargo D se basa en `00-entrada-theros.md`.
- `drivers_test.go`, las constantes de la guarda y `TestModule_IsTheOneInGoMod`: diseño, sin escribir.

---

3 vueltas sin aprobar

- [juez-plan] Bloqueante (criterio «el diseño basta para construir sin preguntar»): la vuelta 3 pide que `guard.tests.ps1` pase en `fwpub` y en `erp` dentro del guion, y que eso sea condición de `SEPARACION OK` (§5.4, §5.6, §7). Tal como está diseñado, no puede pasar. El guion quita `origin` de los clones (`01-analisis.md:143`, `git -C $r remote remove origin`). Entonces `guard.ps1:250` (`$inside = ... $origin -match 'jhermoso/karpo-fw-go'`) da falso, y en `$TEMP` toda escritura sale `allow`. Lo he medido con un clon sin `origin` de esta rama en el temp: «77 casos, 11 mal» (go.mod, secreto, nombre vetado, dominio, registro, migraciones...). Al volver a añadir `origin https://github.com/jhermoso/karpo-fw-go.git`, el resultado es «77 casos, 0 mal». Hace falta que §5.4 diga que el guion pone a cada clon el `origin` de su repositorio antes de las pruebas de la guarda: `karpo-fw-go.git` en `fwpub` y `karpo-erp-go.git` en `erp`, que es la constante nueva. Hay que añadir también que ninguna orden del guion usa ese remoto, y una aserción de que `origin` no se usa para empujar en E: los push de §5.7 ya van por URL.
- [juez-plan] Bloqueante (mismo criterio), específico de E: §5.4 y §5.7 ejecutan el guion con `dir=/c/Git/Paranoia/separacion-final`. Desde ahí, los casos `Wr "$R/..."` de `guard.tests.ps1` escriben bajo `C:/Git/Paranoia/separacion-final/...`. Esas rutas casan con `$siblingRoot` (`guard.ps1:83`), así que salen `deny` (línea 244) aunque esperen `allow`, `ask` o `context`. El guion fallaría justo en el paso 0 de E, aunque en el ensayo en `$TEMP` pase. Hay dos maneras de resolverlo, y el plan debe elegir una y escribirla: (a) que las pruebas de la guarda se ejecuten sobre una copia de cada clon en `mktemp -d` bajo `$TEMP`, con su `origin`; (b) que `$F` pase a una ruta bajo `$TEMP`, ajustando §5.7 y la nota del paso 5.
- [juez-plan] Menor: §5.6 dice que la guarda del framework no se mantiene a mano en `scripts/separacion/fw/`, pero `banned-names.ps1`, que `guard.ps1` carga con `. $PSScriptRoot/banned-names.ps1`, sí se copia desde allí. Hay que añadir `.claude/hooks/banned-names.ps1` a `fw-paths.txt`, igual que `guard.ps1`, para no tener dos copias, o justificar por qué se copia.

---

## Resultado

La vuelta 3 del plan está escrita y resuelve los cinco hallazgos del juez. No he rehecho el plan: sólo he cambiado lo que tocaba cada arreglo. Está en `C:/Git/Paranoia/karpo-fw-go-separacion/docs/trabajo/ensayo-separacion-fw-erp/02-plan.md`, en la rama `docs/ensayo-separacion`, sin commit, y ahora tiene 424 líneas. No he ejecutado ninguna orden que escriba en un remoto.

**Cifras nuevas que he medido hoy:**
- Ramas y etiquetas en el remoto: 102, que son las 101 de `refs-a-borrar.txt` más `main`.
- Refs `refs/pull/*`: 125. El respaldo no las incluye.
- `main` no tiene protección de rama: `gh api …/branches/main/protection` responde 404, «Branch not protected».
- El `main` local y `origin/main` coinciden, los dos en 6349fec.

### 1. Drivers del ERP
- Se crea `integration/drivers_test.go` con los cuatro `_`, que hoy están en `integration_test.go:26-29`.
- Ese fichero está en `fw-paths.txt` y no en `erp-out.txt`, así que llega a los dos repositorios.
- Lo he anotado en la fila de `integration/` de §1, en §5.1 (punto 4) y en §5.6.
- En §5.4, después de `tidy`, un bucle de `grep -q` aborta el guion si falta uno de los cuatro `require`.
- En §5.5 el `go.mod` ya no se llama «exacto»: lo que garantiza los drivers es esa comprobación del guion.

### 2. `main` desactualizado
- **Paso 0:** `fetch` y después `test` de que `main` es igual a `origin/main`. Si falla, `pull --ff-only` y se repite el paso.
- **Guion:** imprime `BASE=<sha>` y lo guarda en `$F/base.txt`.
- **Antes del paso 3:** `test` de que `ls-remote $FW refs/heads/main` es igual a `base.txt`. Si falla, se borra `$F` y se vuelve al paso 0. En ese caso el paso 1 se repite con `--force`, porque nadie usa todavía `karpo-erp-go`.
- La falta de protección de rama queda como precondición medida, y se vuelve a mirar antes de E.

### 3. Respaldo
- Se hace con `git clone --bare` y después `push --mirror`.
- Lo que debe verse: `for-each-ref | wc -l` igual a `ls-remote --refs $ARCH | wc -l`, hoy 102.
- El plan dice que el respaldo no incluye `refs/pull/*`. La lista de SHA para la purga sale de las ramas, y la historia completa queda además en `karpo-fw-go-antiguo`.

### 4. La guarda (D6 y §5.6)
- La adaptación ya no puede quedar para F: la línea 83 de la guarda impediría escribir en `karpo-erp-go`.
- En `main`, la tarea B saca a constantes el nombre del repositorio propio y el módulo del framework.
- En el commit del ERP sólo cambia la constante del repositorio. De las 11 líneas de `guard.tests.ps1` que llevan el nombre del repositorio:
  - cambian la 55, la 101, la 109 y la 111;
  - se quedan igual la 4 y la 84;
  - la 34, la 35, la 39, la 40 y la 41 se cambian en F.
- La guarda del framework no se mantiene a mano en `scripts/separacion/fw/`. Se deriva del original quitando la parte de `contexts/` (líneas 273–275) y sus pruebas (líneas 108–109).
- El guion ejecuta `guard.tests.ps1` en los dos clones, y eso forma parte de `SEPARACION OK`.
- A F le quedan `$rewriteCutoff` (línea 57) y la regla del `pushurl` (líneas 112–113). Pasa a Sonnet bajo, con la explicación en §6.

### 5. Menores
- **(a)** En `host/archtest_erp_test.go`, `module` pasa a `e`. Añado `TestModule_IsTheOneInGoMod`: compara con `go list -m` para que `e` no pueda quedarse apuntando al framework sin que nadie lo vea.
- **(b)** La tarea D lleva los dos `require` para Theros:
  - `karpo-fw-go v0.1.0`;
  - `karpo-erp-go`, por `replace` a la copia fijada, con `GOPRIVATE` y la clave en CI.

  No he podido leer el `platform/go.mod` de Theros. Cito `00-entrada-theros.md` (Theros b89bcf71).
- **(c)** Las comprobaciones de vacío usan `test -z "$(…|head -5)"`. Hay contraprueba sobre el clon sin filtrar y una regla escrita para todos los `grep` del guion.
- **(d)** El commit del ERP incluye su `README.md` y su `CLAUDE.md`, que prepara C en `scripts/separacion/erp/`.

**Coherencia en el resto del plan:**
- La cabecera recoge los cambios respecto a la vuelta 2.
- §0 y §1 tienen la fila nueva de la guarda.
- En §6, B tiene la lista real de piezas y C escribe los dos ficheros del ERP.
- §7 suma las pruebas nuevas.
- §9 ya no dice «Ninguna».
- §10 se amplía.
- §5.7 explica dos cosas:
  - el primer CI del ERP falla hasta el paso 4 y se relanza después;
  - si el `xargs --delete` se corta a medias, se regenera la lista y se repite, porque es idempotente.

## Sin ejecutar
- Las pruebas de integración en contenedores.
- `drivers_test.go`, las constantes de la guarda, `TestModule_IsTheOneInGoMod`, `enginetest` y el commit posterior al filtrado: son diseño y todavía no están escritos.
- El `platform/go.mod` de Theros.
- Lo que haya en proxy.golang.org para este módulo.

## Decisiones de Javier
1. Dar a Theros una clave de despliegue de sólo lectura sobre `karpo-erp-go`.
2. Dar una única señal para §5.7.

Para comprobarlo: `git -C C:/Git/Paranoia/karpo-fw-go-separacion status --short` debería mostrar `?? docs/trabajo/ensayo-separacion-fw-erp/`.

## Arbitraje del orquestador tras la vuelta 3 (2026-11-28)

Los tres hallazgos de la vuelta 3 se resuelven así y el plan queda aprobado por arbitraje:

1. **`origin` en los clones.** Antes de las pruebas de la guarda, el guion pone a cada clon el
   `origin` de su repositorio (`karpo-fw-go.git` en `fwpub`, `karpo-erp-go.git` en `erp`).
   Ninguna orden del guion usa ese remoto, y el guion comprueba que su texto no contiene `push`.
   Los push de §5.7 van siempre por URL.
2. **Ruta de E: opción (b).** `$F` pasa a estar bajo `$TEMP`:
   `F="$(cygpath -u "$LOCALAPPDATA")/Temp/separacion-final"`. Así no casa con `$siblingRoot`.
   El paso 5 de §5.7 no cambia: los re-clonados siguen en `C:/Git/Paranoia`.
3. **`banned-names.ps1`** entra por `fw-paths.txt`, igual que `guard.ps1`. No se copia desde
   `scripts/separacion/fw/`.
