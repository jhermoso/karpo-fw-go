## analista

- ¿Los tests de arquitectura de cada contexto (prefijo m+"/pkg/domain/...") y las 4 reglas de pkg/testing/archtest que miran contexts/, cmd/ y host/smoke deben arreglarse en una PR previa en el repo actual, o dentro del propio paso de separación?
- ¿El arnés de motores (var engines en integration/integration_test.go) se exporta desde un paquete del framework (p. ej. pkg/testing/enginetest) o se duplica en el ERP?
- ¿Qué documentos de docs/ y .claude/ quedan en el framework público? Hace falta una lista cerrada para filter-repo, porque hoy el framework filtrado conserva PARTIES.md, RRHH.md, etc. con su historia.
- Theros fija FrameworkCommit = 3d70d7f, que deja de existir en el público tras reescribir: ¿se separa después de la demo, o Theros fija antes una copia local del ERP?
- ¿Se pide al soporte de GitHub que purgue las refs de PR (refs/pull/*) del repositorio viejo, o basta con archivarlo en privado?

# Respuestas del asesor — tarea «ensayo-separacion-fw-erp»

Leído en `C:/Git/Paranoia/karpo-fw-go-separacion` (rama `docs/ensayo-separacion`, `origin/main` = `6349fec`, 2026-11-27) y en `C:/Git/Paranoia/Theros` (sólo lectura). No he compilado ni ejecutado pruebas. A GitHub sólo he hecho dos lecturas con `gh api`.

## 1. Tests de arquitectura: ¿PR previa o dentro de la separación?

**Recomendación: PR previa en el repositorio actual.** El paso de separación debe quedar puramente mecánico: filter-repo, sustitución de la ruta del módulo y `go.mod`.

Hechos:
- 19 contextos declaran `const m = "github.com/jhermoso/karpo-fw-go"` y lo usan para dos cosas: `m+"/pkg/domain/..."` (framework) y `m+"/contexts/<ctx>/domain"` (módulo propio). Ejemplo: `contexts/parties/parties_test.go:1618-1621`.
- La sustitución `karpo-fw-go/contexts` → `karpo-erp-go/contexts` del paso 3 no alcanza esas cadenas, porque están partidas en constante más sufijo.
- En `pkg/testing/archtest/archtest_test.go`, la regla 7 (línea 128) recorre `contexts/` y la regla 9 (línea 174) incluye el árbol `contexts`.
- `pkg/testing/archtest/smoke_test.go` (regla 10) vigila `host/smoke`, `cmd/karpo-smoke` y `cmd/karpo-smoke-postgres`. Comprueba que `cmd/<programa>` tiene ficheros Go (línea 145), así que en el framework solo fallaría.
- `rules.go` ya exporta `Imports`, `AssertTreeDoesNotImport` y `AssertOnlyImports`, de modo que el ERP puede usarlas importando el framework.

Qué haría la PR previa (opinión):
- **Contextos:** dos constantes, una para el framework y otra para el módulo propio, hoy con el mismo valor. En la separación sólo cambia la segunda. La alternativa es escribir las rutas completas como literales para que la sustitución del paso 3 las cubra sin caso especial.
- **Regla 7:** extraerla a una función exportada en `rules.go`, por ejemplo `AssertContextsUseContracts(t, dir, prefijoDeMódulo)`. El framework la aplica a `examples/` y el ERP a `contexts/`. Sirve también a lo que genera Theros.
- **Regla 9:** quitar `contexts` del bucle del framework y repetir la aserción en una prueba del lado ERP.
- **Regla 10:** mover `smoke_test.go` entero a una prueba junto a `host/`, porque es una regla del ERP.
- **Guarda en el guion del ensayo:** que falle si queda algún `m+"/pkg/` o alguna mención a `contexts`, `cmd/` u `host/` en `pkg/testing/archtest`. `feat/mapas-pmtiles` se fusiona antes y puede traer el patrón de nuevo.

Por qué antes: es reversible, pasa la revisión normal (D-139) con la batería en verde en el monorrepo, y acorta la ventana de congelación. Es la refactorización preparatoria de Fowler y Beck («make the change easy, then make the easy change»).

## 2. Arnés de motores: ¿exportar o duplicar?

**Recomendación: exportarlo desde el framework en `pkg/testing/enginetest`, sin importar drivers. En el ERP sólo se duplica lo que no es Go.**

Hechos:
- El `go.mod` raíz no tiene ningún driver. `integration/` es módulo aparte justo para eso (cabecera de `integration/integration_test.go`).
- `engine` es nombre, variable de entorno, nombre de driver (una cadena) y `sqlrepo.Dialect`. Los dialectos viven en `pkg/persistence/sqlrepo/{postgres,sqlserver,oracle,mysql}`.
- `open` y `openWith` sólo usan `database/sql`, `os` y `sqlrepo`. Por tanto el paquete puede vivir en el módulo raíz sin arrastrar drivers.
- Las pruebas de contexto lo usan de forma uniforme: 29 llamadas a `open(t, e)` y 1 a `openWith`.

Diseño (opinión):
- `enginetest.Engine` con campos exportados, `enginetest.All()`, `Open(t, e)` y `OpenWith(t, e, adjust)`.
- Cada módulo `integration/` (el del framework y el del ERP) hace sus cuatro importaciones en blanco de drivers y los declara en su `go.mod`. Esa duplicación es inevitable y correcta.
- No lo pondría en `sqlconformance`. No he comprobado si alguna prueba interna de un dialecto lo importa; si así fuera habría ciclo. Un paquete nuevo lo evita.
- Descarto publicar un paquete importable dentro del módulo `integration` del framework. Obligaría a etiquetar un módulo anidado (`integration/v0.1.0`) y a que el ERP dependa de dos módulos del framework.
- Se duplican en el ERP `docker-compose.yml` (66 líneas) y `run.ps1` (31), con nombre de proyecto Compose y ranura propios, para no chocar con la batería del framework.
- `resetParties` y `dropPartiesTables` son de `examples/parties` y se quedan en el framework.

También va en la PR previa de la consulta 1: es reversible y se prueba hoy.

## 3. Lista cerrada de `docs/` y `.claude/` para el framework público

**Recomendación: lista de permitidos (`--paths-from-file`), no de excluidos.** Una lista de excluidos hecha con las rutas de hoy deja en la historia pública las rutas que ya no existen, como el contexto Imports retirado.

**Se quedan en el framework, con historia** (12 documentos más el `CLAUDE.md` de la carpeta):

| Documento | Nota |
|---|---|
| `docs/ARQUITECTURA.md` | |
| `docs/AUTORIZACION.md` | |
| `docs/APROBACIONES.md` | |
| `docs/CONTRATO-MANTENIMIENTO.md` | |
| `docs/ESQUEMA-MIGRACIONES.md` | Cita `contexts/` |
| `docs/EVENTOS-INTEGRACION.md` | |
| `docs/EXTENSIBILIDAD.md` | Cita `contexts/` |
| `docs/INVENTARIO-PATRONES.md` | Cita `contexts/` |
| `docs/LENGUAJE-UBICUO.md` | |
| `docs/OBSERVABILIDAD.md` | Cita `contexts/` |
| `docs/RASGOS-TRANSVERSALES.md` | |
| `docs/FORMA-DE-TRABAJO.md` | Cita `contexts/` |
| `docs/CLAUDE.md` | |

Los cinco que citan `contexts/` necesitan retoque de enlaces en el commit de limpieza. Su historia conserva menciones de texto al ERP, no código.

**Van al ERP** (todo lo demás de `docs/`):
- Los documentos de contexto: ACTIVOS, CAMBIO, COBROS, COMPRAS, CONTABILIDAD, CUENTAS-CLIENTES, DOCUMENTOS, ENVIOS, EXPORTACION, FACTURACION, FISCAL, GEOGRAFIA, GEOGRAFIA-NUTS, HISTORIAL, INSTALACIONES, INVENTARIO, MODULOS, NOMINAS, PAGOS, PARTIES, PARTIES-MODELO-COMUN, PARTIES-UDM, PEDIDOS, PRODUCTOS, RRHH, SEGURIDAD, TESORERIA, TRABAJOS.
- Los del anfitrión y los contratos: ANFITRION, PUBLICADORA-DE-HUMO, SMOKE-MANUAL, CONTRATO-PARTIES-V1.
- DECISIONES-COMUNES (plan §1).
- `docs/archivo/`, `docs/plan/` y `docs/trabajo/` enteros.

**Sin historia en el público** (opinión firme): `README.md`, `CLAUDE.md`, `BACKLOG.md` y `.github/workflows/ci.yml` de la raíz, e `integration/CLAUDE.md`. Su historia es casi toda ERP, sobre todo el backlog. Se excluyen de la lista y se escriben nuevos en el commit de limpieza. En el ERP conservan la historia.

**`.claude/`** (`agents/`, `workflows/cinco-roles.js`, `hooks/guard.ps1`, `hooks/guard.tests.ps1`, `settings.json`): va en los dos. El público necesita el hook que vigila los nombres prohibidos.

**Resto de la lista de permitidos:** `pkg/`, `examples/`, `go.mod`, `go.sum`, `LICENSE`, y de `integration/` sólo `go.mod`, `go.sum`, `integration_test.go`, `docker-compose.yml` y `run.ps1`.

Comprobaciones que el guion del ensayo debería hacer:
- `git filter-repo --analyze` antes de filtrar. Da todas las rutas históricas y los renombrados; un fichero renombrado pierde la historia anterior si no se lista su nombre viejo.
- Tras filtrar, `git log --all --name-only --format= | sort -u` comparado con la lista: cero rutas de más.
- Buscar en toda la historia filtrada los nombres prohibidos (los del hook) y `karpo-fw-go/contexts`.
- `git log -p -S"contexts/" -- integration/integration_test.go`. No he comprobado si versiones antiguas importaban contextos.

Javier debe saber que los mensajes de los commits mixtos sobreviven (por ejemplo `feat(parties): …` en un commit que también tocó `pkg/`). Los commits que quedan vacíos los poda filter-repo. Revelan nombres de módulos, no código; me parece aceptable. La alternativa es `--message-callback`.

## 4. Theros y `FrameworkCommit = 3d70d7f`

**Recomendación: separar después de la demo, como ya dicen el plan §5 y §7. Además, antes de la señal irreversible, Theros debe tener el commit a salvo.** Hacen falta las dos cosas.

Hechos:
- `3d70d7f` es el merge de la PR #64 (2026-11-07) y es ancestro de `origin/main`.
- Theros lo fija en `measure/probe.go:19`.
- El CI de Theros lo fija con el SHA completo en `.github/workflows/ci.yml:38-39` (`repository: jhermoso/karpo-fw-go`, `ref: 3d70d7ff…`), sin secreto.
- Ese checkout falla en cuanto el repositorio público tenga la historia reescrita, aunque Theros no toque nada. La frase del plan §5 («no la rompe mientras Theros no mueva su copia») vale para la copia local, no para el CI.
- `platform/` de Theros importa `host`, `host/serve` y los contextos parties, security, geography y exports (`00-entrada-theros.md`). Tras la separación no compila contra el público.

Consecuencias para el plan (opinión):
- El SHA no se pierde: sigue en el repositorio viejo archivado en privado. Ninguno de los dos nuevos lo tiene, porque filter-repo reescribe todos los SHA.
- Guardar `.git/filter-repo/commit-map` de las dos pasadas en el ERP privado. Traduce `3d70d7f` a su equivalente en cada repositorio nuevo.
- Condición previa a la señal: la sesión de Theros confirma que tiene copia local fijada de `3d70d7f`, o acceso de lectura al archivo privado, y que su CI ya no clona ese SHA del público. No he podido comprobar la copia local: `.work/ref` no aparece en el checkout principal de Theros.
- Es trabajo de Theros (desdoblar `FrameworkCommit`, credencial de lectura). Se le pide a su sesión; no se hace desde aquí.
- **Decisión de producto para Javier:** de qué compila `platform/` de Theros. Opciones: credencial de lectura al ERP privado, también en su CI; o dejar algún contexto en el público. Recomiendo la credencial. Dejar parties y security públicos contradice el motivo de la separación.

## 5. `refs/pull/*`: ¿soporte de GitHub o basta archivar?

**Recomendación: basta archivar, si el público se recrea como repositorio nuevo.** No hace falta soporte.

La secuencia es la del 2026-10-16: renombrar el viejo, pasarlo a privado y archivarlo; crear `karpo-fw-go` nuevo y subir la historia filtrada.

Hechos:
- El repositorio tiene 125 PR, 0 forks y 1 estrella (`gh api`, hoy).
- Las refs `refs/pull/*` son de sólo lectura para el dueño y mantienen alcanzables los commits antiguos.
- La guía de GitHub «Removing sensitive data from a repository» pide contactar con soporte sólo cuando se reescribe con push forzado sobre el mismo repositorio. Ese camino hay que evitarlo.
- Con repositorio nuevo, las refs de PR quedan en el viejo, que es privado.
- Con 0 forks no queda ninguna copia pública desprendida. Al pasar un repositorio a privado, los forks públicos se separan y siguen públicos.

Conviene repetir la consulta de forks justo antes de la señal.

Lo que GitHub no cubre, y no he comprobado:
- **Caché de módulos de Go.** Si alguien pidió alguna vez el módulo por el proxy, `proxy.golang.org` conserva el zip de esa pseudo-versión con `contexts/` dentro. Se mira con `https://proxy.golang.org/github.com/jhermoso/karpo-fw-go/@v/list` y `/@latest`. Si hay algo, la retirada se pide con una incidencia en `golang/go`. No lo he consultado para no sacar datos del proyecto a un servicio externo sin que Javier lo pida; va como paso de verificación del guion.
- Clones ajenos y archivadores (Software Heritage, GH Archive). No se pueden deshacer; el plan §0 ya lo asume.

Dos entradas más para la lista de irreversibles:
- La etiqueta `v0.1.0`. En cuanto el proxy la sirva es inmutable: no se mueve nunca, se saca `v0.1.1`.
- El orden renombrar → privado → archivar → crear el nuevo. Al crear un repositorio con el nombre antiguo se pierde la redirección del viejo, y las estrellas no se recuperan.

El ERP privado necesita `GOPRIVATE=github.com/jhermoso/karpo-erp-go` en las máquinas y en el CI.

## Anexo: la pregunta de Javier sobre firmar las librerías

No está entre las cinco consultas, pero viene en su mensaje.

**No hace falta comprar un certificado en ninguno de los tres ecosistemas.**

| Ecosistema | Qué garantiza la integridad | Firma de autor |
|---|---|---|
| Go | `go.sum` más la base de sumas pública (`sum.golang.org`), que detecta si una versión cambia tras publicarse. No existe firma de módulos. | No aplica. Los módulos privados van con `GOPRIVATE` y sólo los cubre el `go.sum` propio. |
| NuGet | nuget.org firma todo paquete que acepta (firma de repositorio) y las versiones son inmutables. | Opcional. Exige certificado de firma de código de pago. Sólo compensa si un cliente la impone. |
| npm | Procedencia con Sigstore (`npm publish --provenance` desde el CI). | Sin certificado propio. |

Recomendación barata (opinión): etiquetas de git firmadas con la clave SSH o GPG de Javier, y publicar siempre desde CI con procedencia o atestaciones de artefactos de GitHub. Eso cubre «no manipulado» sin autoridad de certificación.

## Rutas citadas

- `C:/Git/Paranoia/karpo-fw-go-separacion/docs/plan/SEPARACION-FW-ERP.md`
- `C:/Git/Paranoia/karpo-fw-go-separacion/docs/trabajo/ensayo-separacion-fw-erp/00-entrada-theros.md`
- `C:/Git/Paranoia/karpo-fw-go-separacion/pkg/testing/archtest/archtest_test.go`
- `C:/Git/Paranoia/karpo-fw-go-separacion/pkg/testing/archtest/smoke_test.go`
- `C:/Git/Paranoia/karpo-fw-go-separacion/pkg/testing/archtest/rules.go`
- `C:/Git/Paranoia/karpo-fw-go-separacion/integration/integration_test.go`
- `C:/Git/Paranoia/karpo-fw-go-separacion/contexts/parties/parties_test.go`
- `C:/Git/Paranoia/Theros/measure/probe.go`
- `C:/Git/Paranoia/Theros/.github/workflows/ci.yml`

## analista

- Theros: ¿parties, security, geography/infrastructure, exports/infrastructure y host pasan al framework como contextos de ejemplo, o Theros recibe acceso de lectura (clave de despliegue) al ERP privado, también desde su CI?
- El arnés de integración (engines, open, openWith de integration_test.go): ¿se copia en los dos repositorios o se publica como paquete del framework?
- ¿Se publica integration/ del framework como módulo propio con la etiqueta integration/v0.1.0, o sólo v0.1.0 en la raíz?

Respuestas del asesor a las tres consultas de «ensayo-separacion-fw-erp» (leído en `C:/Git/Paranoia/karpo-fw-go-separacion`, main `6349fec`, y en Theros `origin/main`, sólo lectura).

## Consulta 1. Theros: ¿contextos al framework o acceso de lectura al ERP?

**Recomendación: acceso de lectura al ERP privado (clave de despliegue de sólo lectura), también en el CI de Theros. No se pasa ningún contexto al framework.** La elección afecta a qué queda público, así que debe llegar a Javier como decisión, con esta recomendación.

Hechos comprobados:
- **Pasar `host` al framework equivale a no separar.** `go list -deps ./host/...` arrastra los 25 contextos, y `host/serve` importa `host` (124 paquetes de `contexts/` en su cierre).
- **Los contextos pedidos no son hojas.** `contexts/parties` depende de `facilities` y `geography`; `contexts/security` depende de `parties`. Sólo `geography/infrastructure` y `exports/infrastructure` se quedan en su propio contexto.
- **`platform/` de Theros usa el ERP de verdad.** En `origin/main` importa `host` (`platform/host/host.go:15`), `host/serve` (los dos `main.go` y `platform/host/serve/serve.go:17`), `parties/application` y `parties/domain` (`platform/contexts/subscriptions/infrastructure/clients.go`), `security/application` y `security/contracts` (`platform/host/entitlements.go`, `provider.go`) y `exports/infrastructure`. `geography/infrastructure` sólo aparece en una prueba (`platform/host/host_test.go:18`).
- **El repositorio `jhermoso/theros` es privado** (`gh repo view`), así que dar a su CI una credencial de lectura no expone nada.
- **El framework ya tiene su ejemplo público**, `examples/parties`, que no importa el ERP.
- **Lo generado por Theros sólo importa `pkg/`** (según `00-entrada-theros.md`), así que ese trabajo del CI sigue sin secreto. El secreto sólo hace falta para `platform/`, el medidor y el extractor.

Cómo quedaría (opinión, sin ejecutar):
- **En el CI de Theros:** un segundo `actions/checkout` con `repository: jhermoso/karpo-erp-go`, `ssh-key: ${{ secrets.<clave> }}`, `ref` fijado y `path: .work/ref/karpo-erp-go-<commit>`. Es el mismo método de copia fijada que ya usa en `ci.yml:38-44`.
- **Clave de despliegue**, no token personal: vale para un solo repositorio y es de sólo lectura (docs.github.com, *Managing deploy keys*). El `GITHUB_TOKEN` de Actions no lee otros repositorios privados.
- **`platform/go.mod`** pasa a requerir `karpo-erp-go` además de `karpo-fw-go`, con `replace` a la copia fijada.
- **Quién lo hace:** la clave la crea Javier; el cambio en Theros lo hace la sesión de Theros. En el plan va como paso reversible posterior al push del ERP.

Dos avisos para el plan:
- **La pseudo-versión de Theros deja de existir.** `platform/go.mod` fija `karpo-fw-go v0.0.0-20261107210635-3d70d7ff25de`; tras reescribir la historia ese commit no estará en el remoto. Theros tiene que mover sus dos copias fijadas en el mismo tramo, no «cuando pueda».
- **El proxy de Go puede guardar el ERP.** Si alguna vez se resolvió una versión por `proxy.golang.org`, el proxy conserva el zip con `contexts/` dentro, y `filter-repo` no lo borra. No lo he consultado, para no enviar el nombre del repositorio a un servicio externo. Comprobación para el analista o Javier: `curl https://proxy.golang.org/github.com/jhermoso/karpo-fw-go/@v/list` y el `.info` de la pseudo-versión anterior. Si aparece, va a la lista de «lo que la reescritura no borra», junto a los forks y las referencias de PR. No sé con seguridad si el proxy atiende peticiones de retirada.

A medio plazo (opinión, fuera de esta tarea): si `platform/` sólo quiere de `host/serve` el arranque genérico, esa parte es candidata a subir a `pkg/` en otra tarea.

## Consulta 2. El arnés de integración: ¿copiar o publicar?

**Recomendación: publicarlo como paquete del módulo raíz del framework, sin importar drivers, por ejemplo `pkg/testing/enginetest` con `Engines`, `Open` y `OpenWith`. Cada módulo de integración hace sus importaciones en blanco de los drivers. `resetParties` y `dropPartiesTables` no se comparten: cada repositorio tiene los suyos.**

Hechos comprobados:
- **El arnés son unas 50 líneas** (`integration/integration_test.go:46-93`). Al estar en un `_test.go` no se puede importar: de ahí el `undefined: engines` del ensayo.
- **Sólo necesita el nombre del driver como texto** (`sql.Open(e.driver, dsn)`) y los dialectos de `pkg/persistence/sqlrepo/{postgres,sqlserver,oracle,mysql}`. Ningún fichero de `pkg/` importa pgx, go-mssqldb, go-ora ni mysql. El `go.mod` raíz sigue sin drivers, que es la razón de ser del módulo `integration/` (cabecera de `integration_test.go`).
- **Hay precedente:** `pkg/testing/repotest` y `sqlrepo/sqlconformance` ya son paquetes no de prueba que importan `testing`.
- **La lista de motores es conocimiento del framework**: `supabase`, `oracle-dotnet-guids` y `mysql`. Las pruebas del ERP usan `e.name` 84 veces.
- **`dropPartiesTables` mezcla hoy tablas del ejemplo y del Parties del ERP** (`internal_org_approval_action`, `party_facility_roles`…). En el framework debe quedar sólo con las del ejemplo, y el ERP llevarse la suya. Lo usan 9 ficheros del ERP.

Por qué no copiar (opinión): la regla «un poco de copia es mejor que un poco de dependencia» (Go Proverbs) vale cuando lo copiado es estable. Aquí lo copiado es la matriz de motores, que cambia con el framework, y la copia del ERP dejaría de probar una variante nueva sin que nada falle. Además el ERP ya depende del framework, así que no se añade ninguna dependencia.

Coste: `engine` pasa a tener campos exportados y entra en la API de la v0. Si falta un driver, el error es claro (`sql: unknown driver`). Conviene documentar en el paquete qué driver corresponde a cada nombre.

Este cambio es reversible y va antes de la etiqueta: entra en el paso reversible 2 del plan, y el guion puede comprobarlo con `go vet` en el `integration/` de los dos clones.

## Consulta 3. ¿Etiqueta `integration/v0.1.0` o sólo `v0.1.0`?

**Recomendación: sólo `v0.1.0` en la raíz. `integration/` del framework se queda como módulo anidado sin publicar.**

Hechos comprobados:
- **No hay nada que importar.** `integration/` del framework sólo tiene ficheros `_test.go` (`ls integration/*.go | grep -v _test` no devuelve nada).
- **Su `go.mod` no sirve como dependencia.** Requiere `karpo-fw-go v0.0.0` con `replace => ../`; Go ignora los `replace` de un módulo consumido como dependencia y `v0.0.0` no existe (go.dev/ref/mod, §*replace directive*).
- **El zip de `v0.1.0` no incluye las carpetas con `go.mod` propio** (`integration/`, `cmd/karpo-postgres`, `cmd/karpo-smoke-postgres`), según go.dev/ref/mod, §*Module zip files*. No estorban a la etiqueta raíz.
- **Con la respuesta 2, el arnés viaja en el módulo raíz** y la etiqueta de subcarpeta deja de tener motivo.

Opinión: cada etiqueta es una entrada irreversible en sum.golang.org. Una etiqueta se puede añadir más adelante, pero no quitar. La lista de irreversibles queda con una sola etiqueta: `git push origin v0.1.0`.

Para el plan: el `integration/` del ERP tendrá su propio `go.mod` con `require karpo-fw-go v0.1.0` y `replace karpo-erp-go => ../`, sin etiqueta. Mientras dure el ensayo, también `replace` del framework.

## No comprobado
- El CI de Theros con clave de despliegue: el repositorio privado aún no existe.
- El contenido de `proxy.golang.org` para este módulo.
- Que `pkg/testing/enginetest` compile: es un diseño, no lo he escrito, porque no me toca.
- Las consecuencias de la GPL v2 para `platform/` y para el código generado: no se preguntaba y no es asesoría legal.

## orquestador (por planificador)

El juez ha suspendido 2 veces esta entrega del planificador. Da directrices concretas para que apruebe a la siguiente.

Entrega:
He rehecho el plan con los 7 hallazgos del juez resueltos. Está en `C:/Git/Paranoia/karpo-fw-go-separacion/docs/trabajo/ensayo-separacion-fw-erp/02-plan.md` (vuelta 2, rama `docs/ensayo-separacion`, sin commit). No he ejecutado ningún comando sobre remotos.

## Resultado
- **Comandos irreversibles completos (§5.7, hallazgo 1).** Usan una ruta fija, `/c/Git/Paranoia/separacion-final`, y variables `FW`, `ERP` y `ARCH` con las URL. El paso 0 es reversible: lanza el guion y genera `refs-a-borrar.txt` con `git ls-remote --refs --heads --tags`, que deja fuera sólo `refs/heads/main`; hoy salen unas 101 refs. El borrado se hace con `xargs -n 20 git push $FW --delete < refs-a-borrar.txt`, y después `ls-remote` sirve para comprobarlo. Para volver a clonar, la copia vieja se renombra a `-antiguo` (no se borra) y se clonan `karpo-fw-go` y `karpo-erp-go`.
- **Qué se empuja (hallazgos 2 y 5).** En cada clon, el guion hace un commit después del filtrado y se empuja la rama `solo` de cada uno:
  - **Framework:** README, CLAUDE.md y `ci.yml` propios, la guarda y `.gitignore`. Esos ficheros se preparan en `main` bajo `scripts/separacion/fw/`. `BACKLOG.md` y el resto de `.claude/` se quedan en el ERP.
  - **ERP:** el módulo, las importaciones, la constante `e`, `require v0.1.0` sin `replace` y su CI.
  - El `integration/go.mod` exacto del ERP está en §5.5. El ensayo con `replace` se hace en una copia aparte, `erp-replace`, que no se commitea.
- **La guarda (hallazgo 3).** El paso irreversible lo ejecuta Javier en su terminal y la guarda no se toca antes. Una tarea nueva, F, viene después: actualiza `$rewriteCutoff` y quita la regla del `pushurl` en los dos repositorios.
- **El arnés en `main` (hallazgo 4).** Medido: 34 ficheros usan `engines`, 32 `open` y 2 `openWith`. La tarea A los reescribe a `enginetest.*` y `e.Name` en un solo commit, sin alias. `resetParties` y `dropPartiesTables` (19 usos) pasan a `integration/parties_helpers_test.go`, y ese fichero se queda en los dos repositorios. Así no hay doble declaración.
- **Nombres (hallazgo 6).** La lista de hashes y `Test-BannedName` se sacan de `guard.ps1` a `banned-names.ps1`. Un script nuevo, `comprobar-nombres.ps1`, lee por la entrada estándar la salida de `git log -p --all` y sale con 1 si encuentra el nombre. B pasa a Sonnet medio.
- **Menores (hallazgo 7).**
  - §0 ya atribuye los tres arreglos sólo a A.
  - `host/archtest_erp_test.go` lleva sus propias `m`, `e` y `root()`; esta última encuentra la raíz desde `host/` con `archtest.FindProjectRoot(".")`.
  - Ramas medidas: de las 26 con worktree, sólo dos tienen cambios sobre `main`: `feat/parties-documento-repetido-en-la-party` (7 ficheros, ninguno en `pkg/`) y `prueba/juntar-2026-11-06` (69, 5 en `pkg/` o `examples/`). `feat/fw-aprobaciones` y `feat/d153-facturacion-parcial` ya están en `main`.

## Sin ejecutar
- La integración en contenedores.
- `enginetest`, `banned-names.ps1` y el commit posterior al filtrado: son diseño y no están escritos.
- Lo que haya en proxy.golang.org para este módulo.
- El acceso de Theros al repositorio privado.
- La compilación de `front/` y `e2e/`.
- Si `C:/Git/Paranoia/Karpo.Fw.Go` sigue en uso.

## Decisiones de Javier
1. Dar a Theros una clave de despliegue de sólo lectura sobre `karpo-erp-go`.
2. Una sola señal para §5.7, que él ejecuta a mano después de ver `SEPARACION OK` y leer `refs-a-borrar.txt`.

Para comprobar el plan: `git -C C:/Git/Paranoia/karpo-fw-go-separacion status --short` debería mostrar `?? docs/trabajo/ensayo-separacion-fw-erp/`.

Hallazgos:
- [juez-plan] Vuelta 2. He comprobado contra el repositorio los hallazgos de la vuelta 1 y están resueltos: 34/32/2 ficheros del arnés, 19 con los auxiliares de parties, 24 pruebas con `const m`, 101 refs remotas, dos ramas con cambios (los worktrees desprendidos 154 y pr114 ya están en main), `FindProjectRoot` desde `host/` (no hay `host/go.mod`) y ninguna colisión de `m`, `e` ni `root` en `host_test`. Quedan cinco defectos, todos de arreglo corto.
- [juez-plan] 1. Drivers del ERP (§5.1 y §5.5). Las cuatro importaciones en blanco de drivers (`go-sql-driver/mysql`, `pgx/v5/stdlib`, `go-mssqldb` y `go-ora/v2`) sólo están en `integration/integration_test.go`, y ese fichero sale del ERP. `enginetest` no las puede llevar, porque el framework no depende de drivers. Así, el `integration/` del ERP no importa ningún driver: `go mod tidy` quita los cuatro `require` del go.mod que §5.5 llama «exacto», `go vet` pasa igual y, en contenedores, `sql.Open` falla con «unknown driver». Arreglo: que la tarea A ponga los cuatro `_` en `integration/parties_helpers_test.go`, que se queda en los dos repositorios, o en un `drivers_test.go` presente en ambos. El guion debe comprobar después de `tidy` que los cuatro `require` siguen en el ERP.
- [juez-plan] 2. `main` desactualizado antes del `push --force` (§5.7, paso 0). El guion clona el `main` local de `C:/Git/Paranoia/karpo-fw-go`, y los PR se fusionan en GitHub, como #124, #125 o la futura `feat/mapas-pmtiles`. Si el `main` local va por detrás de `origin/main`, el paso 3 sustituye el `main` público por una historia a la que le faltan commits fusionados. Hoy coinciden (6349fec), pero no hay nada que lo garantice. Arreglo: una precondición o primera orden del paso 0, `git -C /c/Git/Paranoia/karpo-fw-go fetch origin && test "$(git -C … rev-parse main)" = "$(git -C … rev-parse origin/main)"`, o que el guion use `origin/main` como `ref`. Lo mismo se vuelve a comprobar justo antes del paso 3.
- [juez-plan] 3. Respaldo con `clone --mirror` (§5.7, paso 2). `git clone --mirror $FW` también trae los `refs/pull/*` (unos 125 PR, cada uno con `head` y `merge`). GitHub rechaza esos refs en `push --mirror` con «deny updating a hidden ref», así que la orden sale distinta de 0 y llena la pantalla de rechazos, y el plan no avisa de ello en «Qué debe verse». Arreglo: `git clone --bare $FW $F/archivo.git` y después `push --mirror` (el procedimiento de duplicado que documenta GitHub). Otra opción es empujar sólo `'refs/heads/*:refs/heads/*' 'refs/tags/*:refs/tags/*'`. Hay que decir qué debe verse: `ls-remote $ARCH | wc -l` igual a lo que se respaldó.
- [juez-plan] 4. La tarea F se queda corta (D6, §6). `.claude/hooks/guard.ps1` llega al ERP y, tras E, bloquea su propio repositorio. Línea 83: `$siblingRoot` sólo admite `Karpo.Fw.Go|karpo-fw-go`, así que `C:/Git/Paranoia/karpo-erp-go` cuenta como repositorio hermano y se deniega todo Write/Edit. Línea 250: `$inside` exige un `origin` `karpo-fw-go`. Líneas 274-275: la regla de dominio puro admite `karpo-fw-go/contexts/<ctx>/domain`, y tras el `sed` es `karpo-erp-go/...`, así que pide permiso en cada dominio. F tiene que adaptar esas tres reglas en el ERP, además de `$rewriteCutoff` y el `pushurl`. En la copia del framework hay que quitar la parte de `contexts/`. Con eso, F deja de ser «dos líneas»: Sonnet bajo, con `guard.tests.ps1` en verde en los dos repositorios.
- [juez-plan] 5. Menores, que deben quedar escritos para construir sin preguntar. (a) §5.2: las pruebas de humo que se mueven no usan `m`, sino `module` (`readSmoke` compara con `module+smokePackage`, y también `TestSmoke_TheRuleBites`). En `host/archtest_erp_test.go`, eso y `module+"/contexts/"` deben pasar a `e`. Si no, en el ERP la regla compara con la ruta del framework y deja de morder sin que `TheRuleBites` lo note, porque los dos lados usan la misma constante. (b) Tarea D: «`platform/go.mod` a v0.1.0» no basta, porque `platform` importa `host` y `contexts/*`, que ya no estarán en `karpo-fw-go`. El encargo a Theros debe decir que `platform/go.mod` requiere también `karpo-erp-go`, por `replace` a la copia fijada o con GOPRIVATE y la clave. (c) §5.4: con `set -euo pipefail`, un `grep` sin resultados sale con 1 y aborta el guion justo en el caso bueno. Hay que decir cómo se comprueba el vacío, por ejemplo `test -z "$(…)"`. (d) §5.6: el commit del ERP no adapta su README ni su CLAUDE.md, que siguen describiendo «el framework (`pkg/`)».

## Directrices del asesor para la vuelta 3 del plan (ensayo-separacion-fw-erp)

**Recomendación:** no rehagas el plan. El juez da por resueltos los 7 hallazgos anteriores; arregla sólo los 5 nuevos, con una decisión única y escrita para cada uno, y repasa las secciones que cada arreglo toca de rebote (§0, §1, §5.6, §6, §7, §9, §10). El juez comprueba cada cifra contra el repositorio: toda cifra nueva se mide antes de escribirla.

He comprobado en `C:/Git/Paranoia/karpo-fw-go-separacion` que los cinco hallazgos son ciertos (líneas 83, 250 y 274-275 de `.claude/hooks/guard.ps1`; los cuatro `_` sólo en `integration/integration_test.go:26-29`; `const module` en `pkg/testing/archtest/archtest_test.go:12`).

### 1. Drivers del ERP (§5.1, §5.5, §5.6)
- Crea un fichero propio, `integration/drivers_test.go` (paquete `integration`), con los cuatro `_`, y quítalos de `integration_test.go`. Es mejor que meterlos en `parties_helpers_test.go`: su nombre dice lo que es.
- Trátalo igual que `parties_helpers_test.go`: está en `fw-paths.txt`, no está en `erp-out.txt`, se queda en los dos repositorios. Actualiza la fila de `integration/` de §1 y la lista de §5.6.
- En §5.4, tras `go mod tidy` del ERP, el guion comprueba los cuatro `require` en `erp/integration/go.mod` con un bucle de `grep -q` (aquí sí conviene que un fallo aborte).
- Deja de llamar «exacto» al go.mod de §5.5 sin esa comprobación; di que la garantiza el guion.

### 2. `main` desactualizado (§5.4, §5.7)
- Haz las dos cosas que pide el juez, con un dato intermedio:
  - Paso 0: `git -C /c/Git/Paranoia/karpo-fw-go fetch origin` y `test "$(git -C … rev-parse main)" = "$(git -C … rev-parse origin/main)"` antes de lanzar el guion.
  - El guion imprime `BASE=<sha>` y lo guarda en `$F/base.txt`.
  - Justo antes del paso 3: `test "$(git ls-remote $FW refs/heads/main | cut -f1)" = "$(cat $F/base.txt)"`. Compara con el remoto real, no con una copia local, y cubre un PR fusionado entre el paso 0 y el 3.
- Escribe qué se hace si falla: se borra `$F` y se repite el paso 0.
- Opinión: añade como precondición que `main` no tenga protección de rama que impida el `--force` (`gh api repos/jhermoso/karpo-fw-go/branches/main/protection`; un 404 significa que no la hay). No lo he comprobado; si no lo mides, va a §10.

### 3. Respaldo (§5.7, paso 2)
- `git clone --bare $FW $F/archivo.git` y después `git -C $F/archivo.git push --mirror $ARCH`. Es el procedimiento «Duplicating a repository» de la documentación de GitHub; un clon `--bare` no trae `refs/pull/*`.
- Qué debe verse, con las dos órdenes: `git -C $F/archivo.git for-each-ref | wc -l` igual a `git ls-remote --refs $ARCH | wc -l` (hoy 102: 101 más `main`; mídelo).
- Di expresamente que el respaldo no incluye `refs/pull/*`. La lista de SHA para la purga sale entonces de las ramas, y la historia completa queda además en `karpo-fw-go-antiguo`.

### 4. La guarda (D6, §5.6, §6) — el punto con más riesgo
- Hecho que el juez no ha dicho y puede decir en la vuelta 3: si la adaptación del ERP se deja para F, **F no se puede hacer con Write/Edit**. La línea 83 deniega cualquier ruta bajo `C:/Git/Paranoia/karpo-erp-go`, también a la sesión del propio ERP.
- Por eso las tres reglas se adaptan **en el commit posterior al filtrado** (§5.6), no después de E:
  - En `main` (tarea B, junto con `banned-names.ps1`): la guarda saca a constantes, al principio del fichero, el nombre del repositorio propio y el módulo del framework. Las líneas 83, 250 y 275 usan la primera; la 274 (`…/pkg/domain`) usa siempre el framework. El comportamiento no cambia y `guard.tests.ps1` sigue en verde.
  - En el ERP, el commit posterior cambia sólo la constante del repositorio propio a `karpo-erp-go`, y lo mismo en `guard.tests.ps1` (hoy tiene 11 líneas con el nombre del repositorio; di cuáles cambian).
  - En el framework, la copia quita la rama `contexts/` de las líneas 273-275.
  - El guion ejecuta `pwsh -NoProfile -File .claude/hooks/guard.tests.ps1` en `fwpub` y en `erp`, y eso entra en `SEPARACION OK`.
- F queda para lo que depende de la fecha de E: `$rewriteCutoff` y la regla y el mensaje del `pushurl` (líneas 57 y 112-113), en los dos repositorios, más la memoria del orquestador. Sonnet bajo, con `guard.tests.ps1` en verde en ambos.
- Evita mantener a mano una segunda copia de `guard.ps1` en `scripts/separacion/fw/`: se desincroniza. Que el guion la derive del original, o di quién la mantiene igual.
- Opinión: no admitas los dos repositorios en la misma guarda. Rompe la regla de `CLAUDE.md` de que los hermanos sólo se leen.

### 5. Menores
- **(a) §5.2.** En `host/archtest_erp_test.go` no queda `module`: `readSmoke`, `TestSmoke_TheRuleBites` y `module+"/contexts/"` usan `e`. Añade una aserción que impida la regresión que describe el juez: la prueba falla si el paquete de humo esperado no empieza por la ruta del módulo que devuelve `go list -m` en la raíz. Así `e` no puede quedarse apuntando al framework sin que nadie lo note.
- **(b) Tarea D.** Escribe el encargo a Theros con sus dos `require`: `karpo-fw-go v0.1.0` y `karpo-erp-go`, este por `replace` a la copia fijada en local y por `GOPRIVATE=github.com/jhermoso/karpo-erp-go` más la clave en CI. No he podido leer `platform/go.mod` de Theros (no está en `C:/Git/Paranoia/Theros/platform/`); cita la ruta real de `00-entrada-theros.md`.
- **(c) §5.4.** Usa `test -z "$(git -C fwpub log --all --name-only --format= | grep -E '^(contexts|host|cmd|front|contracts|e2e)/' | head -5)"`. El estado de una sustitución dentro de `test` no aborta con `set -e`.
  - No uses `! … | grep -q`: con `pipefail`, `grep -q` corta la tubería, `git` muere con SIGPIPE (141) y la negación da verde justo cuando hay rutas del ERP.
  - Añade la contraprueba: la misma expresión sobre el clon sin filtrar debe dar no vacío.
  - Repasa con el mismo criterio cualquier otro `grep` del guion.
- **(d) §5.6.** El commit del ERP incluye `README.md` y `CLAUDE.md` propios, preparados por C en `scripts/separacion/erp/`. Di qué cambia: descripción (ERP privado que importa el framework por go.mod), tabla de carpetas sin `pkg/`, proyectos hermanos con el framework como hermano y el párrafo de la historia reescrita. Súmalo a la tarea C en §6.

### Coherencia que el juez mirará de rebote
- Cabecera con los «cambios respecto a la vuelta 2»; §9 ya no dice «Ninguna».
- §6: F a Sonnet bajo con su porqué; B crece (guarda con constantes, pruebas de la guarda en los dos clones, comprobación de drivers); C suma los dos ficheros del ERP. Justifica el modelo de B con la lista real de piezas.
- §7: suma las pruebas nuevas (drivers tras `tidy`, guarda en los dos clones, contraprueba del `grep`, aserción de `e`).
- §5.7: el paso 1 empuja el ERP con `require v0.1.0` antes de que la etiqueta sea pública (paso 4). Escribe en «Qué debe verse» que el primer CI del ERP no resuelve el framework hasta el paso 4 y se relanza después. Opinión: basta con anotarlo; no reordenes los pasos en la tercera vuelta.
- §5.7: di qué hacer si el `xargs … --delete` falla a medias: regenerar `refs-a-borrar.txt` con la misma orden y repetir. Es idempotente.
- Ningún fichero lleva el nombre real del ERP original: es «Trench».

### Seguro y opinión
- **Seguro (comprobado en el repositorio o documentado por Git y GitHub):** los cinco hallazgos; que `clone --bare` no trae `refs/pull/*`; que la línea 83 bloquea Write/Edit en `karpo-erp-go`; el comportamiento de `pipefail` con `grep -q`.
- **Opinión:** `drivers_test.go` separado; constantes en la guarda en vez de dos copias; no reordenar §5.7; la precondición de protección de rama.
- **No comprobado:** la protección de `main` en GitHub, el `platform/go.mod` de Theros y el número exacto de refs del respaldo.

Rutas: `C:/Git/Paranoia/karpo-fw-go-separacion/docs/trabajo/ensayo-separacion-fw-erp/02-plan.md`, `C:/Git/Paranoia/karpo-fw-go-separacion/.claude/hooks/guard.ps1`, `C:/Git/Paranoia/karpo-fw-go-separacion/.claude/hooks/guard.tests.ps1`, `C:/Git/Paranoia/karpo-fw-go-separacion/integration/integration_test.go`, `C:/Git/Paranoia/karpo-fw-go-separacion/pkg/testing/archtest/archtest_test.go`.
