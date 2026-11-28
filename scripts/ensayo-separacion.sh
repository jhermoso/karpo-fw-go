#!/usr/bin/env bash
# Ensayo reproducible de la separación framework / ERP (docs/trabajo/ensayo-separacion-fw-erp,
# plan §5.4–5.6). Trabaja sólo en clones desechables dentro de [dir]: no crea repositorios, no
# toca ningún remoto y no reescribe el repositorio de origen.
#
# Uso (bash de Git para Windows):
#   bash scripts/ensayo-separacion.sh [ref] [dir]
#   ref: commit o rama del repositorio de este guion (main por defecto).
#   dir: carpeta nueva (por defecto $TEMP/ensayo-sep-<timestamp>); para E, $LOCALAPPDATA/Temp/separacion-final.
#
# Lo que debe verse: DIR=…, BASE=…, dos size-pack y, como última línea,
#   SEPARACION OK fw=<sha> erp=<sha>
# Las listas de rutas están en scripts/separacion/ (fw-paths.txt, erp-out.txt). Los ficheros
# nuevos de cada repositorio se copian, si existen, de scripts/separacion/fw/ y scripts/separacion/erp/.
#
# Regla para los grep: el vacío se comprueba con test -z "$(… | grep … | head -5)", porque con
# pipefail un grep sin aciertos abortaría en el caso bueno.

set -euo pipefail

REF=${1:-main}
SCRIPTS=$(cd "$(dirname "$0")" && pwd)
SELF="$SCRIPTS/$(basename "$0")"
SRC=$(git -C "$SCRIPTS" rev-parse --show-toplevel)
SEP="$SCRIPTS/separacion"
T=${2:-$(cygpath -u "$TEMP")/ensayo-sep-$(date +%s)}
OLD=github.com/jhermoso/karpo-fw-go
NEW=github.com/jhermoso/karpo-erp-go

step() { printf '\n== %s\n' "$*"; }
# replace <fichero> <texto> <nuevo>: sustitución literal; aborta si el texto no aparece.
replace() { A=$2 B=$3 perl -0pi -e '$n = s/\Q$ENV{A}\E/$ENV{B}/g; END { exit($n ? 0 : 3) }' "$1"; }
# droplines <fichero> <texto>: borra las líneas que contienen el texto; aborta si no hay ninguna.
droplines() { A=$2 perl -0pi -e '$n = s/^[^\n]*\Q$ENV{A}\E[^\n]*\n//mg; END { exit($n ? 0 : 3) }' "$1"; }
# copynew <origen> <clon>: copia los ficheros nuevos preparados en scripts/separacion/<x>/.
copynew() { if [ -d "$1" ]; then cp -r "$1/." "$2/"; echo "copiado $1"; else echo "no existe $1: no se copia nada"; fi; }

test ! -e "$T"
mkdir -p "$T"
T=$(cd "$T" && pwd)
echo "DIR=$T"
BASE=$(git -C "$SRC" rev-parse "$REF^{commit}")
echo "BASE=$BASE"
echo "$BASE" > "$T/base.txt"

step "Este guion no lleva órdenes sobre un remoto"
test -z "$(grep -nE '\bgh\b|pu[s]h' "$SELF" | head -5)"

step "Clones y filtrado"
cd "$T"
tr -d '\r' < "$SEP/fw-paths.txt" > fw-paths.txt
tr -d '\r' < "$SEP/erp-out.txt" > erp-out.txt
git clone -q --no-local "$SRC" fw
git -C fw branch -f solo "$BASE"
for r in fwpub erp; do
    git clone -q --no-local --single-branch --branch solo --no-tags fw "$r"
    git -C "$r" remote remove origin
done
(cd fwpub && git filter-repo --quiet --force --paths-from-file ../fw-paths.txt && git gc -q --prune=now --aggressive && git count-objects -vH | grep size-pack)
(cd erp && git filter-repo --quiet --force --invert-paths --paths-from-file ../erp-out.txt && git gc -q --prune=now --aggressive && git count-objects -vH | grep size-pack)

step "Ninguna ruta del ERP en la historia del framework (con contraprueba)"
ERPRE='^(contexts|host|cmd|front|contracts|e2e)/'
test -n "$(git -C fw log --all --name-only --format= | grep -E "$ERPRE" | head -5)"
test -z "$(git -C fwpub log --all --name-only --format= | grep -E "$ERPRE" | head -5)"
echo "bien"

step "Framework: commit posterior al filtrado"
cd "$T/fwpub"
copynew "$SEP/fw" .
if [ ! -f .claude/settings.json ]; then cp "$SRC/.claude/settings.json" .claude/settings.json; fi
# La guarda del framework se deriva de la original: fuera la rama contexts/ de la regla de dominio puro.
replace .claude/hooks/guard.ps1 '^(pkg/domain|contexts/[^/]+/domain)' '^(pkg/domain)'
droplines .claude/hooks/guard.ps1 '$ok += "github.com/jhermoso/$ownRepo/contexts/'
droplines .claude/hooks/guard.tests.ps1 'contexts/orders/domain'
# Este caso lee docs/DECISIONES-COMUNES.md, que se queda en el ERP; sin el fichero no hay filas que borrar.
droplines .claude/hooks/guard.tests.ps1 "n = 'reescribir el registro sin una fila'"
git remote add origin https://github.com/jhermoso/karpo-fw-go.git
git add -A
git commit -q -m "chore: el framework queda solo, sin el ERP"
git tag v0.1.0
FW=$(git rev-parse HEAD)

step "Framework: build, vet y test; vet de integration/"
go build ./...
go vet ./...
go test -count=1 ./...
(cd integration && go vet ./...)

step "Framework: los enlaces .md de README.md y CLAUDE.md existen"
for doc in README.md CLAUDE.md; do
    [ -f "$doc" ] || continue
    for l in $(grep -oE '\]\([^)#]+\.md' "$doc" | sed 's/^](//' | grep -vE '^[a-z]+://' || test $? = 1); do
        test -f "$l" || { echo "enlace roto en $doc: $l"; exit 1; }
    done
done
echo "bien"

step "Framework: pruebas de la guarda"
pwsh -NoProfile -File .claude/hooks/guard.tests.ps1 | tail -1

step "Framework: ningún nombre vetado en la historia"
git log -p --all --format='%an %ae%n%cn %ce%n%B' | pwsh -NoProfile -File scripts/comprobar-nombres.ps1

step "ERP: módulo, importaciones y constante e"
cd "$T/erp"
files=$(grep -rlE "$OLD/(contexts|host|cmd|contracts|e2e|integration)" --include=*.go --include=go.mod .)
echo "$files" | xargs sed -i -E "s#$OLD/(contexts|host|cmd|contracts|e2e|integration)#$NEW/\1#g"
efiles=$(grep -rl "const e = \"$OLD\"" --include=*.go .)
echo "$efiles" | xargs sed -i "s#const e = \"$OLD\"#const e = \"$NEW\"#"
echo "constante e en $(echo "$efiles" | wc -l) ficheros"
sed -i "s#^module $OLD\$#module $NEW#" go.mod
grep -q "^module $NEW\$" go.mod
go mod edit -require=$OLD@v0.1.0
(cd integration && go mod edit -dropreplace=$OLD -require=$NEW@v0.0.0 -require=$OLD@v0.1.0 -replace=$NEW=../)
for m in cmd/karpo-postgres cmd/karpo-smoke-postgres; do
    (cd $m && go mod edit -dropreplace=$OLD -require=$NEW@v0.0.0 -require=$OLD@v0.1.0 -replace=$NEW=../../)
done

step "ERP: go.mod con la etiqueta local v0.1.0"
printf '[url "file:///%s/fwpub"]\n\tinsteadOf = https://%s\n[protocol "file"]\n\tallow = always\n' "$(cygpath -m "$T")" "$OLD" > "$T/gitconfig"
# Caché de módulos propia: la v0.1.0 local no debe quedar en la caché de siempre.
tagenv() { env GIT_CONFIG_GLOBAL="$(cygpath -m "$T/gitconfig")" GOPRIVATE='github.com/jhermoso/*' GOPROXY=direct \
    GOMODCACHE="$(cygpath -m "$T/modcache")" GOFLAGS=-mod=mod "$@"; }
tagenv go mod tidy
(cd integration && tagenv go mod tidy)
(cd cmd/karpo-postgres && tagenv go mod tidy)
(cd cmd/karpo-smoke-postgres && tagenv go mod tidy)
for d in github.com/go-sql-driver/mysql github.com/jackc/pgx/v5 github.com/microsoft/go-mssqldb github.com/sijms/go-ora/v2; do
    grep -q "$d " integration/go.mod
done
echo "los cuatro drivers siguen en integration/go.mod"

step "ERP: commit posterior al filtrado"
copynew "$SEP/erp" .
replace .claude/hooks/guard.ps1 "\$ownRepo = 'karpo-fw-go'" "\$ownRepo = 'karpo-erp-go'"
replace .claude/hooks/guard.tests.ps1 'C:/Git/Paranoia/karpo-fw-go/tmp.txt' 'C:/Git/Paranoia/karpo-erp-go/tmp.txt'
replace .claude/hooks/guard.tests.ps1 'git -C "C:\Git\Paranoia\Karpo.Fw.Go"' 'git -C "C:\Git\Paranoia\karpo-erp-go"'
replace .claude/hooks/guard.tests.ps1 "project = 'C:/Git/Paranoia/Karpo.Fw.Go'" "project = 'C:/Git/Paranoia/karpo-erp-go'"
replace .claude/hooks/guard.tests.ps1 'contexts/orders/domain/x.go" "package domain`n`nimport (`n`t`"time`"`n`tfw `"github.com/jhermoso/karpo-fw-go/pkg/domain' \
    'contexts/orders/domain/x.go" "package domain`n`nimport (`n`t`"time`"`n`tfw `"github.com/jhermoso/karpo-erp-go/contexts/orders/domain'
git remote add origin https://github.com/jhermoso/karpo-erp-go.git
git add -A
git commit -q -m "chore: el ERP importa el framework por go.mod"
ERP=$(git rev-parse HEAD)

step "ERP: pruebas de la guarda"
pwsh -NoProfile -File .claude/hooks/guard.tests.ps1 | tail -1

step "ERP con replace (copia erp-replace): build, vet y test; vet de integration/"
cp -r "$T/erp" "$T/erp-replace"
cd "$T/erp-replace"
go mod edit -replace=$OLD=../fwpub
(cd integration && go mod edit -replace=$OLD=../../fwpub)
export GOFLAGS=-mod=mod
go build ./...
go vet ./...
go test -count=1 ./...
(cd integration && go vet ./...)
(cd cmd/karpo-postgres && go mod edit -replace=$OLD=../../../fwpub && go build ./...)
(cd cmd/karpo-smoke-postgres && go mod edit -replace=$OLD=../../../fwpub && go build -tags smoke ./...)
unset GOFLAGS

step "ERP con la etiqueta (copia erptag): build, vet y test; vet de integration/"
cp -r "$T/erp" "$T/erptag"
cd "$T/erptag"
tagenv go build ./...
tagenv go vet ./...
tagenv go test -count=1 ./...
(cd integration && tagenv go vet ./...)
(cd cmd/karpo-postgres && tagenv go build ./...)
(cd cmd/karpo-smoke-postgres && tagenv go build -tags smoke ./...)

echo
echo "SEPARACION OK fw=$FW erp=$ERP"
