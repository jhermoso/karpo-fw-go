# Construcción: b2-front-mapas

Rama `feat/front-react-mapas-pmtiles` (desde `0ab9cf2` = `origin/main`), 2026-11-28. Ejecuta `02-plan.md`.

## T0. Línea base (antes de tocar código)

- **StrykerJS 10.1.1** instalado como desarrollo (`@stryker-mutator/core` y `@stryker-mutator/vitest-runner`,
  Apache-2.0, versiones exactas). `npm run licencias -- --check`: correcto (613 paquetes, 52 directas) tras
  regenerar `docs/LICENCIAS.md`. Opciones confirmadas en `node_modules/@stryker-mutator/core/schema/stryker-schema.json`
  y en el esquema del vitest-runner (`vitest.configFile`; el HTML va en `htmlReporter.fileName`).
- **Cobertura de líneas** (`vitest --coverage`, `src/map`): `aggregate.ts` 98,52 %, `sources.ts` 96,92 %,
  `use-map-level.ts` 97,26 %, `geo.ts` 100 %, `MapView.tsx` 95 %, `MapCanvas.tsx` 90,07 %, `nav.ts` y
  `src/api/normalizers.ts` 100 %; **por debajo del 80 %: `engine.ts` 76,47 % e `i18n.ts` 78,26 %**. Total:
  1650 pruebas en verde.
- **Mutación** (`aggregate.ts`, `nav.ts`, `sources.ts`): 395 muertos, 4 por tiempo, 55 vivos y 43 sin cubrir
  (80,28 %). Por fichero: `aggregate.ts` 171/0/24/0, `nav.ts` 122/1/13/29, `sources.ts` 102/3/18/14.
- **UUID deterministas de la demo** (SHA-256 de `stableStringify`): ids de instalaciones
  `7646306a…aa61ee`, ids de delimitaciones `f3b2d129…65ce99`. Fijados en `scripts/demo-dataset.test.mjs`.

## Lo hecho

Todo como el plan, §4.1 a §4.8 (las desviaciones, abajo):

- **Claves.** `boundaryCode` devuelve sólo `code`; `Boundary` gana `code` y `parentCode`.
- **Migas por la API.** `loadCodeIndex` (índice `code → {parentCode, name}` de un nivel, todas las páginas) y
  `resolveTrail` con `lookup`; `lookupCode` en `use-map-level.ts` con la caché `['map','codes',nivel]`;
  `TILE_MAXZOOM`. Desaparece `parentCandidates`.
- **Atribución.** `Protocol({ metadata: true })`, `attribution.ts` (`sourceAttribution`), `onAttribution` en
  `MapCanvas` y la línea «Datos: …» en `MapView` (sólo con fuentes no esquemáticas).
- **Demo ISO/INE.** `spain.mjs` (`SPAIN_REGIONS`, `SPAIN_LEVEL3`), `dataset.mjs` (`code`/`parentCode`,
  `byCode`, `province`), 24 geodatos regenerados (`region-ES-MD`, `city-28`…; los 21 antiguos con `git rm`),
  `karpo-demo.pmtiles` regenerado (338 796 bytes), manifiesto (`defaultCode` y fuente `karpo-pmtiles`),
  sembrador por `code`, e2e y capturas con las rutas nuevas.
- **PMTiles real.** `karpo:local --pmtiles <fichero>` (Go con `KARPO_PMTILES`, proxy de `/geo/karpo.pmtiles` y
  manifiesto con `karpo-pmtiles` en los niveles, `withMapSource`), comprobación por rangos en `--smoke`, y
  `src/map/pmtiles-real.test.ts` (opcional). El lector MVT pasa a `src/test/mvt.ts` y lee todos los tipos de valor.
- **StrykerJS.** `stryker.config.mjs`, `vitest.stryker.config.ts` y `npm run mutacion`; `reports/` y
  `.stryker-tmp/` ignorados por git y eslint.
- **Documentación.** README, PETICIONES-BACKEND (B-2 y B-26 hechas, B-19 y B-23 al día), CONSULTAS-JAVIER (Q-8),
  y la viñeta de `BACKLOG.md` §2g (la excepción de alcance del plan).

## Comandos y resultados (2026-11-28)

| Comando | Resultado |
|---|---|
| `npm run check` | Verde: 1682 pruebas y 5 saltadas (unit + components), 176 de contrato, licencias, iconos, i18n, build, presupuesto (213,1 kB de 215) y `pack:check` |
| `npm run test:e2e` | 16 ficheros en verde y 1 saltado (`local.e2e.ts`, sin `KARPO_LOCAL=1`): 181 pruebas y 3 saltadas |
| `npm run capturas` | 41 capturas; las tres versionadas no cambian (sólo cambiaba la fecha del README de capturas, que no se sube) |
| `npm run coverage` (líneas) | `aggregate.ts` 98,46 %, `sources.ts` 97,5 %, `use-map-level.ts` 97,56 %, `MapView.tsx` 95,09 %, `MapCanvas.tsx` 90,31 %, `geo.ts` 100 %, `attribution.ts`, `nav.ts` y `normalizers.ts` 100 %; `engine.ts` 76,47 % (igual que la línea base; la línea nueva está cubierta) |
| `npm run mutacion` | 451 muertos, 8 por tiempo, 37 vivos y 42 sin cubrir (85,32 %). `attribution.ts` 22/22. Ningún vivo ni sin cubrir en código nuevo o tocado; los anteriores, en `BACKLOG.md` §2g |
| `KARPO_PMTILES=C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles npx vitest run --project unit src/map/pmtiles-real.test.ts` | 5 de 5 en verde (sin la variable, 5 saltadas) |
| `node scripts/karpo-local.mjs --smoke --pmtiles C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles` | Todo OK: login, instalaciones por Go y por el proxy, manifiesto con `karpo-pmtiles` en todos los niveles, `GET /geo/karpo.pmtiles` por rangos (206, 127 bytes, PMTiles v3) directo y por el proxy. El sembrador resolvió los 40 festivos por `code` |
| Vuelta automatizada en el navegador (playwright-core, `/facility?view=map&level=city&code=28` contra `karpo:local --pmtiles`) | Migas «Mundo › España › Comunidad de Madrid › Madrid»; «Ciudad: 179 delimitaciones»; pie «Datos: Natural Earth (dominio público); Obra derivada de BDDAE 2026-11 CC-BY 4.0 ign.es»; ninguna petición fuera del origen |
| `go build ./... && go vet ./... && go test -count=1 ./...` | Verde (93 paquetes `ok`); no se toca Go |
| `grep -rnE "\bES(30\|300\|51\|511)\b" src scripts demo e2e --exclude-dir=dist` | Sólo la columna `nuts` de `spain.mjs` |
| Enlaces relativos de los `.md` tocados | Ninguno roto |

## Desviaciones del plan

1. **Sin subagentes.** Esta sesión no tiene la herramienta Agent: T0 a T5 los hizo el constructor en orden.
2. **La clave `attribution` va en `src/locales/{es,en,ar}/map.json`**, no en `src/map/i18n.ts` (allí sólo está el
   cargador). Se añade también en árabe («البيانات: {{text}}»), para que los tres idiomas de la demo tengan las mismas claves.
3. **`withMapSource` vive en `scripts/lib/map-source.mjs`** y `karpo-local.mjs` la reexporta: la configuración de
   Vite generada la importa sin arrastrar el sembrador. La prueba está en `scripts/karpo-local.test.mjs`, como pide el
   plan, junto con `optionValue`, `resolvePmtiles` y `checkPmtilesRange`.
4. **`resolveTrail` sin el `break`** del pseudocódigo (`si d > 0 y parent === null: parar`): sin él, `code = null`
   termina el bucle igual, y Stryker lo daba como mutante equivalente. Por lo mismo, `skipped` mira primero
   `siblings?.length === 1` y después `found?.hasChildren`.
5. **`lookupCode` se exporta** (la prueba de «API sin permiso» la usa con un `QueryClient` real) y **`truthy` se
   exporta de `geo.ts`** (la usa `pmtiles-real.test.ts`, como dice el plan). Ninguna de las dos entra en `src/map/index.ts`.
6. **`nutsCode` aparece en pruebas** (`aggregate.test`, `sources.test`, `pmtiles-file.test`, `demo-*.test`) como caso
   negativo o como dato; en código sólo donde dice el plan.
7. **`MapView.test.tsx`, rótulos:** la escala de «el código es la última variante» pasa de 27 a 34, porque `ES-NA`
   tiene un carácter más que `ES22`. `labels.test.ts`: el ancho de 52 pasa a 60 por lo mismo.
8. **Mutantes de código anterior matados de paso** (baratos y en código del que depende el cambio): `str` con un nivel
   numérico o una clave que no es texto (`aggregate.ts`) y el antecesor ya colocable que no se vuelve a pedir
   (`loadChains`, `sources.ts`).

## Observado en la vuelta a mano (no se corrige aquí)

- **Subir desde una URL con teselas encuadra mal.** Tras entrar por `level=city&code=28` y pulsar «España», el mapa
  no encuadra España entera (la miga no tiene caja) y el estado cuenta 16 comunidades, las que pintan las teselas
  cargadas. Es la limitación que el plan acepta. Tras la consulta 2 al asesor (`consultas.md`) no se cambia código:
  la viñeta de §2g dice ya el síntoma (encuadre y recuento parciales) y se pide B-29 (caja por clave en un fichero
  estático que genere `tools/geo/build.sh`, no en la API ni con B-19).
- **Rótulos con el PMTiles real (corregido en la tercera vuelta).** En la primera vuelta los rótulos caían al código
  (`28079`, `ES-CL`) en todo el nivel en cuanto en una sola delimitación sólo cabía el código (M-6). No estaba
  previsto: M-6 era un apaño mientras llegaba la geometría real. Ver «Tercera vuelta».

## Pendiente para el orquestador

- Añadir a FORMA-DE-TRABAJO §8 el comando del front: `cd front/react && npm run mutacion` (fuera del alcance).
- Decidir si se retira la viñeta «Las migas del front desde la URL con el `.pmtiles` real» de `BACKLOG.md` §2g.
- Aviso en la PR: `boundaryCode` (exportado en `src/map/index.ts`) cambia de semántica; el paquete es privado y
  Theros no lo consume.

## Segunda vuelta (2026-11-28): respuesta del asesor sobre la caja al subir desde una URL con teselas

Sin cambios de código, como recomienda el asesor (consulta 2 de `consultas.md`):

- **`BACKLOG.md` §2g**, misma viñeta de la excepción de alcance: se añade el síntoma que ve el usuario (al subir desde
  una URL con teselas, encuadre y recuento del estado parciales, «16 comunidades» de 19) y la referencia a B-29.
- **`front/react/docs/PETICIONES-BACKEND.md`**: fila nueva **B-29** (P2, origen B-2), «Caja (bbox) por clave del
  mapa»: un `/geo/karpo.bbox.json` generado por `tools/geo/build.sh` junto al `.pmtiles`, sólo para lo que se puede
  abrir, con convenio para el antimeridiano; y el cambio de precedencia que necesitaría el front.
- Comprobación: sólo documentación; ningún enlace relativo de los `.md` tocados apunta a un fichero que no existe. La
  batería del front y la de Go no se repiten (no cambia código desde la primera vuelta).
- Commit nuevo encima del primero, sin reescribir; sin push.

## Tercera vuelta (2026-11-28): hallazgos de los jueces de construcción y de UX

**1. La atribución es de la fuente que se pinta (juez de construcción).** La condición
`attribution?.source === state.sourceId` de `MapView.tsx` no tenía prueba. Prueba nueva en `MapView.test.tsx`
(bloque «teselas reales»): un manifiesto que mezcla `karpo-pmtiles` en el mundo y un GeoJSON propio no esquemático
debajo. El pie enseña la atribución en el mundo, desaparece al bajar a España y vuelve al regresar al mundo.
Comprobado a mano que la prueba falla si la condición se cambia por `attribution !== null`.

**2. El código deja de ser rótulo por debajo del mundo (juez de UX, M-6).** Con la geometría real, M-6 rotulaba
niveles enteros con claves (`ES-CL`, `28`, `28079`) en cuanto una sola delimitación sólo admitía el código. Cambio
técnico y reversible, sólo en `front/react/`:

- `labels.ts`: `codeIsLabel(level)` (sólo `country`, el alfa-2 del mundo). Cabecera reescrita.
- `MapCanvas.tsx`: fuera del mundo el código llega vacío a `fitLabel`, así que `labelVariants`, `fitLabel` y
  `commonKind` sólo ven `full` y `short`. La delimitación sin sitio se queda sin rótulo y no entra en
  `commonKind`: no arrastra al nivel. Se mantiene el invariante de un solo `data-kx-kind` por nivel.
- Pruebas: en `labels.test.ts`, que `codeIsLabel` sólo admite `country`, que por debajo del mundo no se elige el
  código (ni forzado con `only`) y que una delimitación sin sitio no cambia la variante común. En `MapView.test.tsx`,
  la escala 40 del nivel de comunidades da `short` (antes `code`), la escala 34 deja Navarra sin rótulo y ninguna
  comunidad con su clave, un nivel de teselas con Melilla diminuta sigue rotulado con nombres y en el mundo el
  alfa-2 sigue siendo la última variante.
- Documentación: `front/react/README.md` (apartado «Rótulos del mapa», y el recuento parcial con B-29 en
  «Teselas reales y migas», como pedía el juez de construcción); B-24 y B-26 en `PETICIONES-BACKEND.md`;
  `BACKLOG.md` §2f (una viñeta: el ejemplo de la Comunidad de Madrid); entrada 3 de `consultas.md`.

**Comandos y resultados** (sobre el árbol de trabajo de esta vuelta):

| Comando | Resultado |
|---|---|
| `npm run check` | En verde: 1688 pruebas y 5 saltadas, 176 de contrato; presupuesto 213,1 kB de 215 |
| `npm run test:e2e` | 181 en verde y 3 saltadas (incluida la de un solo `data-kx-kind` en el mundo) |
| `npm run capturas` | 41 capturas; las tres versionadas no cambian (sólo la fecha de `docs/capturas/README.md`) |
| `npm run coverage` | `labels.ts` 97,16 %, `MapCanvas.tsx` 90,31 %, `MapView.tsx` 95,09 % de líneas |
| `npx stryker run --mutate "src/map/labels.ts:59-61"` (StrykerJS 10.1.1) | 5 de 5 muertos, ninguno vivo ni sin cubrir |
| Vuelta a mano: `npm run karpo:local -- --pmtiles C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles` | Ciudad `28`: rótulos «Madrid» y «Aranjuez» (`full`), ningún código; migas «Mundo › España › Comunidad de Madrid › Madrid»; pie con la atribución del IGN. España: 10 comunidades con nombre, la Comunidad de Madrid sin rótulo. Mundo: 48 rótulos con el alfa-2 (`code`) |

**No ejecutado:** la batería de Go (no se toca ningún `.go`) y la integración (no se toca persistencia ni el
anfitrión). `labels.ts` no entra en `npm run mutacion` (el plan fija cuatro ficheros); se midió sólo lo nuevo, con
`--mutate` por líneas. `MapCanvas.tsx` y `MapView.tsx` son componentes y no los mide StrykerJS.

**Excepción de alcance ampliada:** además de la viñeta de §2g, una viñeta al final de `BACKLOG.md` §2f, que pidió
el juez de UX. El asesor la da por buena (consulta 4 de `consultas.md`). Ninguna otra línea de `BACKLOG.md` cambia;
si otro juez pidiera una tercera, se consulta de nuevo.

**Línea de alcance para la PR:** «Fuera de `front/react/` y `docs/trabajo/b2-front-mapas/` sólo cambian dos viñetas
nuevas de `BACKLOG.md`, al final de §2g (supervivientes de mutación, cobertura y limitaciones con teselas, exigida
por FORMA-DE-TRABAJO §5) y al final de §2f (el mapa necesita `shortName`; la pidió el juez de UX). No se toca
ninguna viñeta anterior. El orquestador puede mover o retirar la de §2f.»

**Línea para la PR (Javier):** «Los rótulos del mapa ya no usan claves por debajo del mundo: con la geometría real,
la regla de un solo criterio por nivel (M-6) llenaba comunidades, provincias y municipios de códigos (`ES-CL`,
`28079`). Ahora una delimitación en la que no cabe el nombre se queda sin rótulo y la nombra la tabla. Es técnico y
reversible; los nombres cortos (B-24) devolverán el rótulo a las pequeñas.»

## Entrega del constructor: b2-front-mapas (cuarta vuelta: hallazgos de los jueces y respuesta del asesor)

**Resultado.** Todos los hallazgos de los jueces están resueltos y se cumplen las cuatro condiciones del asesor. La rama `feat/front-react-mapas-pmtiles` tiene cuatro commits sobre `origin/main` (`0ab9cf2`):

| Commit | Qué trae |
|---|---|
| `0e68891` | El plan completo, de T0 a T5 |
| `38d6e65` | B-29 y el síntoma anotado en BACKLOG §2g |
| `3c8d114` | Los hallazgos del juez de construcción y del juez de UX |
| `87135d5` | La consulta 4 al asesor y la línea de alcance para la PR. Sólo documentación |

No hay push ni PR, y el árbol de trabajo queda limpio.

### Hallazgos resueltos (commit `3c8d114`)

**Juez de construcción: la atribución depende de la fuente.**
- Hay una prueba nueva en el bloque «teselas reales (karpo-pmtiles)» de `front/react/src/map/MapView.test.tsx`.
- Comprueba que el pie «Datos: …» desaparece al pasar a un nivel con otra fuente no esquemática y que vuelve al regresar al nivel de teselas.
- Si la condición `attribution?.source === state.sourceId` se cambia por `true`, la prueba falla.

**Juez de construcción: README.**
- El apartado «Teselas reales y migas» de `front/react/README.md` dice ahora que el recuento del estado sale parcial (16 comunidades de 19) y remite a B-29.

**Juez de UX: rótulos M-6** (técnico y reversible; sólo `front/react/`; sin dependencias nuevas).
- `labels.ts` tiene una función nueva, `codeIsLabel(level)`: el código sólo sirve de rótulo en el mundo (`country`, el alfa-2).
- En `MapCanvas.tsx`, por debajo del mundo `labelVariants`, `fitLabel` y `commonKind` sólo admiten `full` y `short`.
- Una delimitación en la que no cabe ninguna de las dos se queda sin rótulo, y no cambia el rótulo de las demás del nivel.
- Se mantiene la regla de un solo `data-kx-kind` por nivel.
- Pruebas nuevas:
  - en `labels.test.ts`: por debajo del mundo nunca se elige el código (tampoco forzado con `only`), y una delimitación sin sitio no cambia la variante común;
  - en `MapView.test.tsx`: escala 40 de comunidades da `short`; escala 34 deja Navarra sin rótulo y ninguna comunidad con su clave; un nivel de teselas con Melilla diminuta sigue rotulado con nombres; en el mundo el alfa-2 sigue siendo la última variante.
- Documentación:
  - la cabecera de `labels.ts` y el apartado de rótulos del README;
  - B-24 y B-26 en `PETICIONES-BACKEND.md`;
  - la entrada 3 de `consultas.md`;
  - la tercera vuelta de `03-construccion.md`, que corrige la frase «caen al código… como estaba previsto»;
  - una viñeta nueva al final de `BACKLOG.md` §2f con el ejemplo de la Comunidad de Madrid.

### Condiciones del asesor (commit `87135d5`)

1. **La línea de alcance para la PR nombra las dos viñetas.** Está en `03-construccion.md`, en la vuelta de M-6:
   - la de §2g la exige FORMA-DE-TRABAJO §5;
   - la de §2f la pidió el juez de UX, y el orquestador puede moverla o retirarla.
2. **`02-plan.md` no se ha reescrito.** `git diff 38d6e65 HEAD -- docs/trabajo/b2-front-mapas/02-plan.md` sale vacío.
3. **`consultas.md` lleva la entrada 3 y una entrada 4 nueva.**
   - La entrada 3 recoge la petición del juez de UX.
   - La entrada 4 es esta consulta al asesor, con su respuesta y las condiciones.
4. **`BACKLOG.md` no cambia nada más.**
   - `git diff origin/main -- BACKLOG.md` sólo añade líneas: no borra ni cambia ninguna.
   - Las líneas nuevas son las dos viñetas, al final de §2f y al final de §2g.

### Comandos y resultados

Se ejecutaron en la vuelta de `3c8d114`, sobre su árbol de trabajo.

| Comando | Resultado |
|---|---|
| `npm run check` | En verde: 1688 pruebas y 5 saltadas, 176 de contrato. Presupuesto de tamaño: 213,1 kB de 215 |
| `npm run test:e2e` | 181 pruebas en verde y 3 saltadas |
| `npm run capturas` | Las tres capturas versionadas no cambian |
| `npm run coverage` | Líneas cubiertas: `labels.ts` 97,16 %, `MapCanvas.tsx` 90,31 %, `MapView.tsx` 95,09 % |
| `npx stryker run --mutate "src/map/labels.ts:59-61"` (StrykerJS 10.1.1) | Mata los 5 mutantes: ninguno vivo ni sin cubrir |
| Vuelta a mano con `karpo:local --pmtiles` y el fichero real, en el nivel de ciudad `28` | «Madrid» y «Aranjuez» con nombre y ningún código. Migas «Mundo › España › Comunidad de Madrid › Madrid» y la atribución del IGN al pie |
| Vuelta a mano: España | 10 comunidades con nombre; la Comunidad de Madrid, sin rótulo |
| Vuelta a mano: Mundo | Los rótulos llevan el alfa-2 |

En esta vuelta (`87135d5`) sólo se comprobó que el diff de `BACKLOG.md` no quita ni cambia líneas y que `02-plan.md` no cambia.

### Qué no se ha ejecutado

- Tras `87135d5` no se repitieron ni la batería del front ni la de Go, porque ese commit sólo cambia documentación de la tarea.
- La batería de Go no se repitió desde `0e68891`: no se toca ningún `.go`.
- La integración no se ejecutó: no se tocan persistencia, esquema ni el anfitrión.
- StrykerJS no mide `labels.ts` en `npm run mutacion`, porque el plan fija cuatro ficheros. Lo nuevo de `labels.ts` se midió aparte, con `--mutate` por líneas.
- StrykerJS tampoco mide `MapCanvas.tsx` ni `MapView.tsx`, porque son componentes.

### Desviaciones

- Las de la primera vuelta siguen en `03-construccion.md`.
- **Alcance ampliado:** se añadió la viñeta de `BACKLOG.md` §2f. El asesor la dio por buena y se declara en la PR.

### Pendiente para el orquestador

- Al abrir la PR, incluir:
  - la línea de alcance que nombra las dos viñetas;
  - la línea para Javier sobre M-6 (las dos están en `03-construccion.md`);
  - el aviso de que `boundaryCode` cambia de semántica.
- Añadir a FORMA-DE-TRABAJO §8 el comando de mutación del front: `cd front/react && npm run mutacion`.
- Decidir si se retira la viñeta antigua de §2g sobre las migas por URL.

### Ficheros

- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/labels.ts
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/MapCanvas.tsx
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/MapView.test.tsx
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/labels.test.ts
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/README.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/docs/PETICIONES-BACKEND.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/BACKLOG.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/docs/trabajo/b2-front-mapas/03-construccion.md
- C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/docs/trabajo/b2-front-mapas/consultas.md

**Comando para Javier:**

```
cd C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react && npm run karpo:local -- --pmtiles C:/Git/Paranoia/geo-downloads/out/karpo.pmtiles
```

Después, abrir `http://localhost:5173/facility?view=map&level=city&code=28`. Debería verse:

- los municipios reales de Madrid, con su nombre donde cabe, sin rótulo donde no cabe y nunca con el código `28079`;
- las migas «Mundo › España › Comunidad de Madrid › Madrid»;
- al pie, «Datos: Natural Earth (dominio público); Obra derivada de BDDAE 2026-11 CC-BY 4.0 ign.es».
