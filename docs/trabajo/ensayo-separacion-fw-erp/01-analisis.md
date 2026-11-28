# Análisis: ensayo de la separación framework / ERP (vuelta 3, con las respuestas del asesor)

Fecha 2026-11-28 · rama `docs/ensayo-separacion` · main `6349fec` · ensayo en
`%TEMP%\ensayo-sep-1795821574` (clones desechables). No se ha creado ningún repositorio, no se ha
hecho push, no hay etiquetas en el remoto y no se ha reescrito el repositorio real.

## 1. Resultado medido (hechos)

| Medida | Valor |
|---|---|
| Clon de partida | 604 commits en `main` (622 en todas las ramas); pack de 11,83 MiB |
| filter-repo del framework (`--paths-from-file`, 18 rutas) | 1,3 s. Quedan 169 commits y un pack de 795 KiB tras `gc --aggressive`. En la historia hay 0 rutas de `contexts/ host/ front/ cmd/ contracts/ e2e/` y 0 apariciones del nombre real de Trench |
| filter-repo del ERP (`--invert-paths` de `pkg/`, `examples/` e `integration/integration_test.go`) | 1,5 s. Quedan 587 commits y un pack de 10,51 MiB |
| Framework solo: `go build`, `go vet` | Verde |
| Framework solo: `go test ./...` | **4 fallos**, todos en `pkg/testing/archtest`. `TestContexts_DependOnEachOtherThroughContracts` y `TestOpenTelemetry_StaysOutOfTheFramework` leen `contexts/`. `TestSmoke_IsNotImportedByThePrograms` y `TestSmoke_StaysBehindItsTag` leen `cmd/` y `host/smoke`. Son reglas del ERP |
| ERP con `replace => ../fwpub`: build y vet | Verde, después de cambiar el módulo y las importaciones con `sed` |
| ERP con `replace`: `go test ./...` | Primero, 24 pruebas de arquitectura en rojo, porque usan `const m = ".../karpo-fw-go"` y `m+"/contexts/..."`. Con una constante `e` para el ERP, **todo verde** (1 min 34 s) |
| ERP con la etiqueta local `v0.1.0` (`GOPRIVATE`, `GOPROXY=direct`, `url.insteadOf` hacia `file://`) | `go.sum` registra `karpo-fw-go v0.1.0 h1:…`. Build, vet y test **verdes** (2 min 14 s) |
| `integration/` del ERP: `go vet` | **Rojo**: `undefined: engines`. El arnés (`engines`, `open`, `openWith`) está en `integration_test.go`, que se queda en el framework |
| `integration/` del framework: `go vet` | Verde |
| `gofmt -l contexts` en el ERP | Lista ficheros por el CRLF de Windows, un problema ya conocido. No lo causa la separación |

No ejecutado: la batería de integración en contenedores, que el encargo excluye.

## 2. Situación de partida

- `docs/plan/SEPARACION-FW-ERP.md` tiene 91 líneas, de §0 a §7. Las decisiones de Javier del
  2026-11-14 (GPL v2, reescribir la historia pública y el nombre `karpo-erp-go`) **constan en su
  §6**, no en `docs/DECISIONES-COMUNES.md`. Lo comprobado en §7 corresponde a `ea4eba0`.
- Cambios de `ea4eba0` a `6349fec` que afectan al plan:
  - `integration/` tiene ahora 42 ficheros y 36 importan el ERP; antes eran 40 y 35. Sólo
    `integration_test.go` es del framework, pero las pruebas del ERP usan su arnés.
  - §7 no recogía las 24 pruebas de arquitectura de los contextos ni las 4 de
    `pkg/testing/archtest`.
  - Los 4 programas de `cmd/` siguen importando el ERP.
- `pkg/` y `examples/` no importan `contexts/`, `host/`, `cmd/` ni `contracts/`: 0 ficheros con
  `grep`.
- `feat/mapas-pmtiles` existe en local y apunta a `6349fec`, el mismo commit que main, así que hoy
  no tiene commits propios. Si al fusionarse sólo toca `contexts/geography` o `front/`, todo va al
  ERP. Si toca `pkg/`, por ejemplo con un servidor de teselas, hay que volver a mirar la frontera.
  El guion se relanza después de esa fusión.
- Theros, según `00-entrada-theros.md` (Theros main b89bcf71):
  - `platform/` importa `host`, `host/serve`, `contexts/parties` (raíz, application, domain e
    infrastructure), `contexts/security` (raíz, application, contracts y domain),
    `contexts/geography/infrastructure` y `contexts/exports/infrastructure`.
  - Una prueba escrita a mano importa `contexts/parties`.
  - El código generado sólo importa `pkg/`; lo vigila `measure/imports.go`.
  - `.github/workflows/ci.yml` de Theros (líneas 7 y 38) clona `jhermoso/karpo-fw-go` **sin
    secreto**, porque el repositorio es público. Con el ERP privado, `platform/` no compila sin
    credencial.
- `docs/DECISIONES-COMUNES.md`: ninguna D-n trata la separación, la licencia ni el repositorio
  privado (`grep` de «separaci», «GPL», «karpo-erp» y «NuGet»: 0 resultados). Sólo aplican de forma
  indirecta D-46 (verde antes de subir) y D-139 (el orquestador fusiona con verde en local y
  revisión).
- Karpo C# (`C:\Git\Paranoia\Karpo`) es un único repositorio. `Directory.Build.props` pone
  `IsPackable=false` y `nuget.config` sólo consume nuget.org (`<clear />`). **Hoy no publica
  paquetes NuGet ni ha hecho la separación.** La respuesta de Javier («repo privado aunque
  publiquemos en NuGet») marca la dirección, pero no está escrita en ese repositorio.
- Trench (su copia local, leída hoy: raíz y `NuGet.Config`): un único repositorio con front, back,
  IA y bases de datos juntos; su `NuGet.Config` sólo declara nuget.org y no hay feed propio.
  **No separa framework y ERP ni publica paquetes.** No hay precedente que copiar.

## 3. Fuentes y por qué encajan

- **git filter-repo** (github.com/newren/git-filter-repo, `Documentation/git-filter-repo.txt`,
  apartados *Path filtering* y *Sensitive data removal*). La documentación de Git la recomienda en
  lugar de `filter-branch`. `--paths-from-file` e `--invert-paths` son exactamente los dos cortes
  que hacen falta. Avisa de que reescribir no borra los clones ajenos, los forks ni la caché de
  GitHub; para eso hay que pedir la purga a GitHub (docs.github.com, *Removing sensitive data from
  a repository*).
- **Go Modules Reference** (go.dev/ref/mod):
  - §*replace*: sirve para el desarrollo en local.
  - §*Versions* y §*Module path*: la etiqueta `vX.Y.Z` va en la raíz. Un `go.mod` en una
    subcarpeta, como `integration/`, necesita la etiqueta `integration/vX.Y.Z`.
  - §*Private modules*: `GOPRIVATE` implica `GONOPROXY` y `GONOSUMDB`.

  Encaja porque el ERP privado se descarga con `GOPRIVATE` y git con credencial, y el framework
  público pasa por el proxy.
- **Base de sumas** (sum.golang.org; go.dev/ref/mod §*Checksum database*; diseño en
  go.dev/design/25530-sumdb). En cuanto alguien descarga `karpo-fw-go v0.1.0` por el proxy, su
  hash queda en un registro al que sólo se añade. Si después se mueve o se rehace la etiqueta,
  todos reciben `checksum mismatch`. Por eso la etiqueta es irreversible y va después de reescribir
  la historia.

  Esto responde a la pregunta de Javier: en Go no hace falta firmar con certificado. En NuGet,
  nuget.org firma como repositorio todos los paquetes, y la firma de autor con certificado es
  opcional (learn.microsoft.com, *Signed packages*). En npm se usa `--provenance`. Los commits y
  las etiquetas firmados con GPG o SSH prueban quién es el autor, no la integridad del paquete.
- **Respaldo y reescritura del 2026-10-16/20**: el mismo procedimiento ya se aplicó con éxito.

## 4. Plan actualizado

Pasos reversibles:
1. Fusionar `feat/mapas-pmtiles` en main, relanzar el guion (`./ensayo.sh main`) y comprobar que
   sigue en verde. Hoy la rama no tiene commits propios (`git log main..feat/mapas-pmtiles`: 0); si
   al fusionarse añade algo bajo `pkg/` (un servidor de teselas, por ejemplo), se revisa la lista de
   rutas del framework antes de seguir.
2. En `main`, antes de filtrar:
   - mover al ERP las 4 pruebas de `pkg/testing/archtest` que leen `contexts/`, `cmd/` o `host/`;
   - publicar el arnés como paquete del módulo raíz, sin drivers: `pkg/testing/enginetest` con
     `Engines`, `Open` y `OpenWith` (respuesta 2 del asesor). Cada `integration/` importa en blanco
     sus drivers. `resetParties` y `dropPartiesTables` no se comparten: el framework se queda con
     las tablas del ejemplo y el ERP con las suyas (9 ficheros las usan);
   - añadir la constante `e` del ERP en las 24 pruebas de arquitectura.
   El guion lo comprueba con `go vet` en el `integration/` de los dos clones.
3. Theros (respuesta 1 del asesor, **decisión de Javier**): no pasa ningún contexto al framework
   (`go list -deps ./host/...` arrastra los 25 contextos). Theros recibe una **clave de despliegue
   de sólo lectura** sobre `karpo-erp-go`, también en su CI (segundo `actions/checkout` con
   `ssh-key`, `ref` fijado y `path: .work/ref/karpo-erp-go-<commit>`). La clave la crea Javier; el
   cambio lo hace la sesión de Theros. `jhermoso/theros` es privado, así que la credencial no se
   expone. Lo generado sólo importa `pkg/` y sigue sin secreto.
4. Theros mueve sus dos copias fijadas **en el mismo tramo** que el paso irreversible 3: su
   `platform/go.mod` fija `karpo-fw-go v0.0.0-20261107210635-3d70d7ff25de`, un commit que deja de
   existir en el remoto al reescribir la historia.

Pasos irreversibles, con una sola señal de Javier y en este orden:
1. `gh repo create jhermoso/karpo-erp-go --private` y `git push` del clon filtrado del ERP.
2. Respaldo: `gh repo create jhermoso/karpo-fw-go-archivo --private` y `git push --mirror` del clon
   completo sin filtrar.
3. `git push --force --all` y `git push --force --tags` del framework filtrado a
   `jhermoso/karpo-fw-go`. Esto reescribe la historia pública. Las referencias de los PR antiguos
   siguen en GitHub; hay que pedir su purga al soporte de GitHub.
4. `git push origin v0.1.0`, **sólo esa etiqueta** (respuesta 3 del asesor). `integration/` del
   framework se queda como módulo anidado sin publicar: sólo tiene `_test.go`, su `replace => ../`
   no vale como dependencia y el zip de `v0.1.0` no incluye carpetas con `go.mod` propio. Entra en
   sum.golang.org con el primer `go get` y ya no se puede rehacer ni quitar.
5. Volver a clonar `C:\Git\Paranoia\Karpo.Fw.Go` y `C:\Git\Paranoia\karpo-fw-go`, y avisar a
   Theros y a Karpo C#.

## 5. Guion reproducible (bash de Git para Windows)

```bash
set -e
T=$(cygpath -u "$TEMP")/ensayo-sep-$(date +%s); mkdir -p $T; cd $T
SRC=C:/Git/Paranoia/karpo-fw-go; REF=${1:-main}
OLD=github.com/jhermoso/karpo-fw-go; NEW=github.com/jhermoso/karpo-erp-go
git clone -q --no-local $SRC fw; git -C fw branch -f solo $REF
printf '%s\n' pkg/ examples/ integration/integration_test.go integration/go.mod integration/go.sum \
  integration/docker-compose.yml integration/run.ps1 go.mod go.sum LICENSE README.md \
  docs/ARQUITECTURA.md docs/ESQUEMA-MIGRACIONES.md docs/EXTENSIBILIDAD.md docs/INVENTARIO-PATRONES.md \
  docs/OBSERVABILIDAD.md docs/RASGOS-TRANSVERSALES.md docs/EVENTOS-INTEGRACION.md > fw-paths.txt
printf 'pkg/\nexamples/\nintegration/integration_test.go\n' > erp-out.txt
for r in fwpub erp; do git clone -q --no-local --single-branch --branch solo --no-tags fw $r; git -C $r remote remove origin; done
(cd fwpub && time git filter-repo --force --paths-from-file ../fw-paths.txt && git gc -q --prune=now --aggressive && git count-objects -vH | grep size-pack)
(cd erp && time git filter-repo --force --invert-paths --paths-from-file ../erp-out.txt && git gc -q --prune=now --aggressive && git count-objects -vH | grep size-pack)
(cd fwpub && go build ./... && go vet ./... && go test -count=1 ./... || true)
cd erp
grep -rlE "$OLD/(contexts|host|cmd|contracts|e2e|integration)" --include=*.go --include=go.mod . \
  | xargs sed -i -E "s#$OLD/(contexts|host|cmd|contracts|e2e|integration)#$NEW/\1#g"
for f in $(grep -rl "const m = \"$OLD\"" --include=*.go .); do
  sed -i -E "s#^(\s*)const m = \"$OLD\"#\1const m = \"$OLD\"\n\1const e = \"$NEW\"#; s#\bm ?\+ ?\"/(contexts|host|cmd|contracts)#e+\"/\1#g" $f
done
sed -i "s#^module $OLD\$#module $NEW#" go.mod
go mod edit -require=$OLD@v0.0.0 -replace=$OLD=../fwpub
go mod tidy && go build ./... && go vet ./... && go test -count=1 ./...
cd .. && git -C fwpub tag v0.1.0 && cp -r erp erptag && cd erptag
go mod edit -dropreplace=$OLD -require=$OLD@v0.1.0
printf '[url "file:///%s/fwpub"]\n\tinsteadOf = https://%s\n[protocol "file"]\n\tallow = always\n' "$(cygpath -m $T)" "$OLD" > ../gitconfig
GIT_CONFIG_GLOBAL=$(cygpath -m ../gitconfig) GOPRIVATE='github.com/jhermoso/*' GOPROXY=direct \
  GOMODCACHE=$(cygpath -m ../modcache) GOFLAGS=-mod=mod \
  sh -c 'go mod tidy && go build ./... && go vet ./... && go test -count=1 ./...'
```

Lo que debería verse: dos `size-pack`, de unos 0,8 MiB y unos 10,5 MiB. En el framework, 4 fallos
de `archtest` hasta completar el paso reversible 2. El ERP, en verde con `replace` y con la
etiqueta.

## 6. Hechos, opiniones y lo no comprobado

Hechos: la tabla del §1, las rutas citadas y los recuentos.

Opiniones:
- qué siete documentos de `docs/` van al framework;
- publicar el arnés como `pkg/testing/enginetest` en lugar de copiarlo (asesor: la matriz de
  motores cambia con el framework y una copia dejaría de probar variantes sin que nada falle);
- clave de despliegue para Theros en lugar de pasar contextos al framework (asesor);
- una sola etiqueta, `v0.1.0`.

No comprobado:
- la integración en contenedores, excluida por el encargo;
- el acceso de Theros y de su CI a un repositorio privado, porque el repositorio todavía no existe;
- `platform/` de Theros: no existe en mi copia local; me baso en `00-entrada-theros.md` y en lo
  que el asesor leyó en Theros `origin/main` (`platform/host/host.go:15`, `serve.go:17`,
  `entitlements.go`, `clients.go`);
- el efecto de `feat/mapas-pmtiles`, que hoy no tiene commits propios: se mide al relanzar el guion;
- que `pkg/testing/enginetest` compile: es un diseño, sin escribir;
- el contenido de `proxy.golang.org` para este módulo;
- las consecuencias de la GPL v2 para `platform/` de Theros y lo generado (no es asesoría legal);
- `front/` y `e2e/` del ERP, que no se han construido;
- la purga en GitHub.

## 7. Consultas al asesor

Resueltas las tres (Theros, arnés, etiqueta). No quedan consultas abiertas. Queda una decisión de
Javier: dar a Theros una clave de despliegue de sólo lectura sobre `karpo-erp-go`.

---

El análisis completo, sin censurar, está en `C:/Git/Paranoia/karpo-fw-go-separacion/docs/trabajo/ensayo-separacion-fw-erp/01-analisis.md` (vuelta 3, 195 líneas, rama `docs/ensayo-separacion`). Abajo va el resumen y, a continuación, lo que cambia respecto a la vuelta anterior.

## Resultado medido (hechos)
- El ensayo se hizo en clones desechables bajo `%TEMP%\ensayo-sep-1795821574`. No se creó ningún repositorio, no hubo push ni etiquetas en el remoto y el repositorio real no se reescribió.
- **Partida:** 604 commits en main y un pack de 11,83 MiB.
- **filter-repo del framework:** 1,3 s; quedan 169 commits y un pack de 795 KiB. En la historia no queda ninguna ruta del ERP ni ninguna aparición del nombre real de Trench.
- **filter-repo del ERP:** 1,5 s; quedan 587 commits y un pack de 10,51 MiB.
- **Framework solo:** build y vet en verde. `go test` da 4 fallos, todos en `pkg/testing/archtest`, en pruebas que leen `contexts/`, `cmd/` o `host/smoke`. Son reglas del ERP.
- **ERP con `replace`:** todo en verde (1 min 34 s), una vez añadida la constante `e` en las 24 pruebas de arquitectura.
- **ERP con la etiqueta local `v0.1.0`** (GOPRIVATE, GOPROXY=direct e insteadOf hacia file://): todo en verde (2 min 14 s).
- **`integration/` del ERP:** `go vet` falla con `undefined: engines`, porque el arnés se queda en `integration_test.go` del framework.

## Situación de partida
- El plan tiene 91 líneas, de §0 a §7. Las decisiones del 2026-11-14 (GPL v2, reescribir la historia pública y el nombre `karpo-erp-go`) constan en su §6.
- **Cambios de ea4eba0 a 6349fec:**
  - `integration/` pasa de 40 a 42 ficheros, y de 35 a 36 los que importan el ERP.
  - El §7 del plan no recogía las 24 pruebas de arquitectura de los contextos ni las 4 de `pkg/testing/archtest`.
- `docs/DECISIONES-COMUNES.md` no tiene ninguna D-n sobre la separación: el grep de «separaci», «GPL», «karpo-erp» y «NuGet» da 0 resultados. Sólo aplican de forma indirecta D-46 y D-139.
- **Karpo C#:** es un solo repositorio, con `IsPackable=false`, y sólo consume nuget.org. No ha hecho la separación ni publica paquetes.
- **Trench:** es un solo repositorio y su `NuGet.Config` sólo declara nuget.org. Tampoco separa framework y ERP. No hay precedente que copiar.
- **Theros:**
  - `platform/` importa `host`, `host/serve`, `parties`, `security`, `geography/infrastructure` y `exports/infrastructure`.
  - Lo generado sólo importa `pkg/`.
  - Su CI clona el framework sin secreto.
- **`feat/mapas-pmtiles`:** existe en local y no tiene commits propios (0 sobre main). El guion se relanza después de fusionarla.

## Fuentes
- **git filter-repo:** *Path filtering* y *Sensitive data removal*; para lo que queda en GitHub, *Removing sensitive data*.
- **Go Modules Reference:** replace, versiones y etiquetas, módulos privados (GOPRIVATE implica GONOSUMDB) y *Module zip files*.
- **Base de sumas sum.golang.org (go.dev/design/25530-sumdb):** una etiqueta publicada queda registrada para siempre. Por eso es irreversible y va después de reescribir la historia.
- **Respuesta a la pregunta de Javier sobre firmar con certificado:** en Go no hace falta, porque la integridad la da la base de sumas. En NuGet, nuget.org firma todos los paquetes como repositorio y la firma de autor es opcional. Firmar commits prueba quién es el autor, no la integridad del paquete.

## Plan actualizado (con las respuestas del asesor)
**Pasos reversibles:**
1. Fusionar `feat/mapas-pmtiles` y relanzar el guion.
2. Antes de filtrar:
   - mover al ERP las 4 pruebas de archtest;
   - publicar el arnés como `pkg/testing/enginetest` (`Engines`, `Open` y `OpenWith`), sin drivers. `resetParties` y `dropPartiesTables` no se comparten: cada repositorio tiene los suyos;
   - añadir la constante `e` en las 24 pruebas de arquitectura.
3. Theros: ningún contexto pasa al framework, porque `host` arrastra los 25. Theros recibe una clave de despliegue de sólo lectura sobre `karpo-erp-go`, también en su CI.
4. Theros mueve sus dos copias fijadas en el mismo tramo que la reescritura, porque la pseudo-versión 3d70d7ff25de deja de existir en el remoto.

**Pasos irreversibles, con una sola señal de Javier y en este orden:**
1. Crear `karpo-erp-go` privado y hacer push del clon filtrado del ERP.
2. Respaldo: crear `karpo-fw-go-archivo` privado con `push --mirror` del clon completo.
3. `push --force --all/--tags` del framework filtrado.
4. `git push origin v0.1.0`, sólo esa etiqueta.
5. Volver a clonar las dos copias locales y avisar a Theros y a Karpo C#.

Lo que la reescritura no borra: forks, referencias de PR, la caché de GitHub y lo que haya en proxy.golang.org.

El guion reproducible está en el §5 del fichero.

## No comprobado
- La integración en contenedores, excluida por el encargo.
- El acceso de Theros y de su CI al repositorio privado, que todavía no existe.
- Las líneas exactas de `platform/` de Theros: me baso en la entrada de Theros y en lo que leyó el asesor.
- El efecto de `feat/mapas-pmtiles`, que hoy no tiene commits propios.
- `pkg/testing/enginetest`: es un diseño y no está escrito.
- Lo que haya en proxy.golang.org para este módulo. Comprobación para Javier: `curl https://proxy.golang.org/github.com/jhermoso/karpo-fw-go/@v/list`.
- Las consecuencias de la GPL v2 para Theros.
- La compilación de `front/` y `e2e/`.
- La purga en GitHub.

Decisión pendiente de Javier: dar a Theros una clave de despliegue de sólo lectura sobre `karpo-erp-go`.
