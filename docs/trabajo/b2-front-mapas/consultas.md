# Consultas al asesor: b2-front-mapas

## 1. Dónde se anotan los supervivientes y la cobertura anteriores a la tarea (planificador)

- **Consulta.** El plan sólo puede tocar `front/react/` y la memoria de la tarea, pero FORMA-DE-TRABAJO §5 exige
  listar en `BACKLOG.md` los mutantes vivos de código anterior (con fichero, línea, tipo y herramienta) y el déficit
  de cobertura anterior de los ficheros tocados. ¿Dónde se anotan?
- **Respuesta del asesor (resumen).** En `BACKLOG.md` §2g («Mapa de delimitaciones: lo que queda»), como excepción
  de alcance declarada en el plan y en la PR: una sola viñeta nueva al final de §2g, sin tocar las que ya hay. Fuera
  de esa viñeta, el alcance sigue siendo `front/react/` y `docs/trabajo/b2-front-mapas/`.
- **Aplicado.** Plan §0 y §4.8; viñeta escrita por el constructor el 2026-11-28.

## 2. Caja por clave del mapa al subir desde una URL con teselas (constructor)

- **Consulta.** En la vuelta a mano, al subir desde `level=city&code=28` a «España» con el `.pmtiles` real, el mapa
  no encuadra España y el estado cuenta 16 comunidades de 19: las migas abiertas desde la URL no llevan caja. ¿Basta
  con la limitación anotada, o se pide la caja (¿junto con B-19?)?
- **Respuesta del asesor (resumen).** Basta con la limitación, sin cambiar código del mapa en esta PR, con dos
  ajustes: completar la viñeta de §2g con el síntoma (encuadre y recuento parciales, un dato incorrecto en pantalla)
  y anotar B-29 en `PETICIONES-BACKEND.md` (un `/geo/karpo.bbox.json` que genere `tools/geo/build.sh`). No va con
  B-19: la API no tiene geometría y meter la caja en la semilla costaría migración en seis motores y sincronía con
  cada regeneración del IGN. Con la caja, el front tendría que encuadrar a ella antes de leer las entidades.
- **Aplicado.** Segunda vuelta de `03-construccion.md`, 2026-11-28.

(El arnés no había escrito este fichero en el worktree; lo escribe el constructor con lo que recoge el plan.)

## 3. Rótulos con claves de registro en el PMTiles real (juez de UX)

- **Consulta.** Con la geometría real, M-6 («un nivel, un criterio») rotula todo un nivel con el código en cuanto en
  una sola delimitación sólo cabe el código: comunidades, provincias y municipios salen como `ES-CL`, `28` o
  `28079`. M-6 nació como apaño mientras llegaba la geometría real (Q-8). ¿Se revisa en esta rama?
- **Respuesta del asesor (resumen, recogida en el hallazgo del juez).** Sí, en esta rama, sólo en `front/react/` y
  sin dependencias nuevas: el código sólo es variante de rótulo en el mundo (`level === 'country'`, alfa-2). En los
  demás niveles sólo valen `full` y `short`; la delimitación en la que no cabe ninguna se queda sin rótulo (la
  nombran la tabla, el `title` y el estado al pasar el ratón). Se mantiene un solo `data-kx-kind` por nivel. Es una
  decisión técnica y reversible, no de producto: se explica a Javier en una línea de la PR.
- **Aplicado.** Tercera vuelta de `03-construccion.md`, 2026-11-28.

## 4. Segunda viñeta de `BACKLOG.md`, en §2f (constructor)

- **Consulta.** El plan limita lo de fuera de `front/react/` a una viñeta de `BACKLOG.md` §2g. El juez de UX pidió
  además anotar en §2f (`shortName`, B-24) que la Comunidad de Madrid queda sin rótulo. ¿Se da por buena esa
  segunda viñeta o hay que volver al planificador o a Javier?
- **Respuesta del asesor (resumen).** Se da por buena y basta con declararla en la PR. Es aditiva (sólo líneas
  nuevas al final de §2f), está dentro de las reglas («lo pendiente va a `BACKLOG.md`»; FORMA-DE-TRABAJO §5) y nace
  de un cambio de comportamiento posterior al plan. Condiciones: la línea de alcance de la PR nombra las dos
  viñetas y dice que la de §2f la pidió el juez de UX y que el orquestador puede moverla o retirarla; `02-plan.md` no
  se reescribe; ninguna otra línea de `BACKLOG.md`, y si otro juez pide una tercera, se consulta de nuevo. Riesgo
  bajo de conflicto al fusionar en §2f, que resuelve el orquestador.
- **Aplicado.** Línea de alcance para la PR en `03-construccion.md`, 2026-11-28.

## planificador

- FORMA-DE-TRABAJO §5 exige listar en BACKLOG.md (raíz del repositorio) los mutantes supervivientes del código anterior y los déficits de cobertura previos, pero esta tarea sólo puede tocar front/react/ y docs/trabajo/. ¿Se admite (a) una subsección en BACKLOG.md como única excepción al alcance, o (b) un fichero front/react/docs/MUTACION.md, enlazado desde el README del front, que el orquestador traslade después a BACKLOG.md? La propuesta del plan es (b).

**Recomendación: (a), no (b).** Los supervivientes y los déficits de cobertura anteriores van en `BACKLOG.md`, en §2g («Mapa de delimitaciones (B-2 y B-26): lo que queda»), como única excepción al alcance, y la excepción se declara en el plan y en la PR.

**Hechos comprobados**

- `docs/FORMA-DE-TRABAJO.md` §5, juez de construcción (líneas 102-112), nombra el fichero literalmente y con fecha de Javier (2026-11-27):
  - el déficit de cobertura anterior «se anota en `BACKLOG.md`»;
  - un mutante vivo en código anterior «cuenta como explicado si se lista en `BACKLOG.md` con su fichero, su línea y su tipo, y se dice con qué herramienta se midió».
- La línea 117 añade que `BACKLOG.md` cambia «en la misma rama», y `CLAUDE.md` raíz dice «Lo pendiente va a `BACKLOG.md`».
- Con (b), el mutante no queda explicado según el texto hasta que el orquestador lo traslade, es decir, después de que el juez haya tenido que aprobar. Un superviviente sin explicar impide aprobar.
- Hay precedente en la misma tarea: la parte de backend (PR 126) ya anotó en `BACKLOG.md` §2g sus supervivientes de gremlins y su cobertura por debajo del 80 %, con ese formato. La lista de B-15 está en §2b.
- §2g ya tiene una viñeta que remite al front («Las migas del front desde la URL con el `.pmtiles` real son trabajo del front»), así que la sección es el sitio natural.
- No he encontrado en `FORMA-DE-TRABAJO.md` ninguna regla que limite el alcance por carpetas. La restricción «sólo se toca `front/react/`» viene del enunciado de la tarea.

**Opinión**

- La restricción de alcance busca que no se cambie el backend ni otros contextos. Una entrada de pendientes en `BACKLOG.md` no va contra esa intención, y sí es lo que pide un criterio fijado por Javier.
- Entre apartarse del enunciado de la tarea o apartarse de un criterio de aprobación, lo primero es lo menor. Es reversible y queda a la vista en la PR.
- (b) crea un segundo sitio para lo mismo, que es justo lo que la regla evita, y depende de un traslado manual que puede olvidarse.
- No puedo autorizar la excepción: la decide quien fijó el alcance. Si el orquestador la niega, entonces (b), con dos condiciones:
  - la PR lleva el texto exacto de la subsección para `BACKLOG.md`;
  - el juez de construcción deja constancia en `veredictos.md` de que aprueba condicionado al traslado.

**Cómo hacerlo en (a)**

- Una sola viñeta nueva al final de §2g, sin tocar las existentes, para que no haya conflictos con otras ramas. Por ejemplo «Front (`front/react`): supervivientes de mutación y cobertura anteriores a la rama».
- Contenido de la viñeta:
  - herramienta y versión (StrykerJS x.y), comando de §8 y fecha;
  - totales de muertos, vivos y sin cubrir;
  - cada mutante anterior con fichero, línea:columna y tipo de mutador;
  - cada paquete o carpeta bajo el 80 %, con la cifra en `origin/main` y en la rama.
- Sólo se listan ahí los mutantes de código anterior del que el cambio no depende. Los del código nuevo o tocado se matan con pruebas, no se anotan.
- En `02-plan.md` y en la PR, una línea: «Excepción de alcance: `BACKLOG.md` §2g, exigida por FORMA-DE-TRABAJO §5».
- Esta consulta y su respuesta van a `docs/trabajo/b2-front-mapas/consultas.md`.

Ficheros citados:
- `C:\Git\Paranoia\Karpo.Fw.Go\.claude\worktrees\brave-elion-03b5d4\docs\FORMA-DE-TRABAJO.md`
- `C:\Git\Paranoia\Karpo.Fw.Go\.claude\worktrees\brave-elion-03b5d4\BACKLOG.md`
- `C:\Git\Paranoia\Karpo.Fw.Go\.claude\worktrees\brave-elion-03b5d4\CLAUDE.md`

## constructor

- Al subir desde una URL abierta con teselas (por ejemplo, de la ciudad 28 a España), la miga no tiene caja y el mapa no encuadra el país entero; el estado cuenta sólo las comunidades de las teselas cargadas (16 de 19). El plan acepta esta limitación y queda anotada en BACKLOG §2g. ¿Basta con eso, o conviene pedir ya al backend una caja (bbox) por clave del mapa junto con B-19 (filtro ?code=)?

## Respuesta del asesor: caja por clave del mapa al subir desde una URL con teselas

**Recomendación.** Para esta PR basta con la limitación anotada, con dos ajustes baratos y dentro del alcance. No conviene pedir la caja «junto con B-19»: si se pide, va como petición aparte (B-29, P2) y no a la API de geografía, sino al generador de la tesela.

### Qué hacer en esta tarea

1. **Completar la viñeta de BACKLOG §2g.** Hoy dice que las migas abiertas desde la URL no llevan caja, pero no dice el síntoma que ve el usuario. Añadir que, al subir desde una URL abierta con teselas, el encuadre y el recuento del estado («16 comunidades» de 19) salen de las teselas cargadas con la cámara donde estaba. El recuento parcial es un dato incorrecto en pantalla, no sólo un encuadre feo: los jueces deben poder leerlo tal cual.
2. **Añadir la fila B-29 en `front/react/docs/PETICIONES-BACKEND.md`** (cabe en el alcance, es sólo anotar). Texto propuesto:
   - Petición: «Caja (bbox) por clave del mapa».
   - Hoy en el front: las migas abiertas desde la URL van sin caja; al subir, encuadre y recuento parciales.
   - Propuesta: que `tools/geo/build.sh` genere, junto a `karpo.pmtiles`, un fichero estático `/geo/karpo.bbox.json` con `{nivel, code} → [oeste, sur, este, norte]`, sólo para las delimitaciones que se pueden abrir (países, comunidades, provincias e islas).
   - Origen: B-2.
3. **No cambiar código del mapa en esta PR.** El plan lo aceptó y el caso es estrecho: URL profunda, teselas y subir dos niveles.

### Por qué no va con B-19

- **Son artefactos distintos.** B-19 es un filtro sobre la base de datos (`?code=`). La caja deriva de la geometría, y la API de geografía no tiene geometría: `front/react/docs/analisis/02-api-karpo-go.md` §5 dice que no hay coordenadas ni cajas.
- **Meterla en la API costaría mucho más.** Habría que guardar un dato derivado de la tesela en la semilla (migración y seis motores) y mantenerlo sincronizado con cada regeneración trimestral del IGN.
- **El generador ya tiene lo necesario.** `tools/geo/build.sh` usa GDAL (`ogr2ogr -dialect sqlite`, línea 80) para la capa `labels`; sacar la envolvente por entidad es una consulta más.
- **El servido ya existe.** `MountPMTiles` en `host/serve` y los ficheros estáticos públicos como patrón (commit `195f8b6`) cubren un fichero más en `/geo/`.

### Lo que sé y lo que opino

**Comprobado en el código:**
- Con teselas, las entidades salen de `querySourceFeatures` en cada `idle` (`front/react/src/map/MapCanvas.tsx:376-398`), es decir, sólo de las teselas cargadas.
- El encuadre es `loadedBounds ?? crumbBox` (`front/react/src/map/MapView.tsx:281-283`): la caja de la miga sólo se usa si no se ha leído ninguna entidad.
- El recuento del estado es `features.length` (`MapView.tsx:276`).

**Consecuencia para quien implemente B-29:** tener la caja no arregla nada por sí sola. Habría que cambiar la precedencia para que, con teselas y caja conocida, se encuadre primero a la caja y se lean las entidades después. Así se corrigen a la vez el encuadre y el recuento.

**Opinión, sin comprobar:**
- El fichero aparte es mejor que meter la caja como propiedad en la tesela, porque una propiedad obliga a tener cargada la tesela del padre, que es justo el problema. Estimo unas 330 entradas y menos de 20 KB.
- Hay un arreglo sólo de front, sin backend: al subir a una miga sin caja, saltar sin animación a la vista del mundo, esperar a `idle`, leer la caja del padre (los niveles están desde z0, `docs/GEOGRAFIA.md` línea 245) y encuadrar. No lo recomiendo ahora: son dos movimientos de cámara y un estado más en `use-map-level.ts`, y B-29 lo dejaría sin uso.
- Los países que cruzan el antimeridiano (RU, FJ, US) necesitan que el generador decida un convenio de caja. Debe constar en la petición.

No he ejecutado el mapa ni comprobado cuáles son las tres comunidades que faltan.

Ficheros citados:
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/BACKLOG.md` (§2g, líneas 298-300)
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/docs/PETICIONES-BACKEND.md` (B-19 en la línea 33; la última fila es B-28)
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/MapView.tsx`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/MapCanvas.tsx`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/tools/geo/build.sh`

## juez-ux

- Al asesor: con el PMTiles real, la regla R3-4/M-6 («un nivel, un criterio»: la variante más corta de las elegidas para todo el nivel) hace que los niveles país y ciudad se rotulen enteros con códigos ISO o INE (ES-CL, 28079), y que la Comunidad de Madrid se quede sin rótulo. ¿Basta en esta rama con documentarlo (§2g, B-24/B-26) y plantearle a Javier la decisión de producto? ¿O hay que cambiar ya el front para que las delimitaciones en las que no cabe ninguna variante legible no arrastren al resto del nivel? Y, en ese caso, ¿basta `shortName` (B-24) o hay que revisar la regla?

## Respuesta del asesor a juez-ux (b2-front-mapas): rótulos con el PMTiles real

**Recomendación: no basta con documentarlo. Hay que revisar la regla en esta rama, con un cambio pequeño. `shortName` (B-24) no lo arregla solo. No hace falta una decisión de producto de Javier: se toma, se anota y se le cuenta en la PR.**

### Lo que sé con seguridad (leído en el repositorio)

- **M-6 nació como apaño provisional hasta que llegara la geometría real.**
  - `front/react/docs/jurado/ronda-2.md` §6: «Depende de Q-8. Mientras tanto, conviene un criterio único».
  - `front/react/docs/analisis/ronda-3.md` §M-6, punto 3: «Consecuencia buscada y aceptable mientras llegue la geometría real (Q-8)».
  - Esta rama es la que trae esa geometría, así que la condición de la regla caduca aquí.
- **La regla es del jurado y del plan de la ronda 3, no de Javier.** No aparece en `front/react/docs/CONSULTAS-JAVIER.md`; Q-8 sólo decide las fuentes. Es técnica, reversible y sólo de front.
- **Cómo arrastra el código al nivel** (`front/react/src/map/labels.ts`, `commonKind`; `front/react/src/map/MapCanvas.tsx`, líneas 478 a 482):
  - El criterio del nivel es la variante más corta entre los rótulos visibles de la primera pasada.
  - Las delimitaciones en las que no cabe nada ya no votan (`fitLabel` devuelve `null`).
  - Las que arrastran son aquellas en las que sólo cabe el código: basta una para que todo el nivel salga en código.
- **Por qué `shortName` no basta.**
  - En la rejilla esquemática los tamaños de un nivel eran parecidos. En la geometría real difieren en órdenes de magnitud (Castilla y León frente a Ceuta, Madrid capital frente a un municipio de 5 km²).
  - Con un mínimo sobre todo el nivel, siempre habrá alguna delimitación en la que sólo quepa `28079` o `ES-CE`, haya o no nombre corto.
  - `shortName` mejora los casos intermedios, pero no cambia el resultado del nivel.
  - Además, el fichero real no lo emite (`BACKLOG.md` §2g) y depende del backend.

### Lo que es mi opinión

- **Un mapa municipal rotulado con códigos INE no cumple el primer criterio del juez de UX** («primero la funcionalidad», `docs/FORMA-DE-TRABAJO.md` §5).
  - El alfa-2 de país es una abreviatura que la gente reconoce (ES, FR, US).
  - `ES-CL` y `28079` son claves de registro, no rótulos.
  - La práctica cartográfica habitual es omitir el rótulo que no cabe y dar prioridad a las delimitaciones grandes, no sustituirlo por una clave. Es lo que hace la colisión de símbolos de MapLibre y Mapbox.
- **Omitir no es mezclar.** El defecto del jurado era «CA» junto a «Rusia». Un nivel con nombres en las que caben y sin rótulo en las demás sigue teniendo un solo criterio.

### Regla revisada que propongo

- **El código sólo es variante de rótulo en el nivel mundo** (`level === 'country'`, alfa-2). Ahí todo sigue como hoy, y se conserva lo que el jurado de la ronda 3 dio por resuelto.
- **En los demás niveles las variantes son `full` y `short`.**
  - `commonKind` elige entre esas dos.
  - La delimitación en la que no cabe ninguna se queda sin rótulo.
  - La siguen nombrando la tabla del nivel, el `title` y el estado al pasar el ratón, así que no hay pérdida de accesibilidad.
- **Alcance del cambio:**
  - Un parámetro de variantes admitidas en `fitLabel` y `labelVariants`, y su uso en `MapCanvas.tsx`.
  - Pruebas en `labels.test.ts` y `MapView.test.tsx`.
  - El invariante del e2e (`e2e/mapa.e2e.ts:225`, un solo `data-kx-kind` por nivel) no cambia.
  - Todo queda dentro de `front/react/`, sin dependencias nuevas.
- **A comprobar por el constructor:** si algún nivel de la demo por debajo del mundo cae hoy a código, cambiarán sus capturas.
- **Documentación que cambia:**
  - El comentario de cabecera de `labels.ts`.
  - El apartado de rótulos de `front/react/README.md`.
  - La nota de `03-construccion.md` («caen al código… como estaba previsto» deja de ser cierta).
  - Una entrada 3 en `docs/trabajo/b2-front-mapas/consultas.md`.
  - Una línea en la PR para Javier.

### Lo que sigue pendiente de B-24

- La Comunidad de Madrid seguirá sin rótulo: «Comunidad de Madrid» no cabe y no hay nombre corto.
- Con la regla revisada ya no arrastra a nadie, y es exactamente el caso que `shortName` resuelve («Madrid», «Asturias», «Murcia»).
- Conviene que B-24 y `BACKLOG.md` §2f lo digan con ese ejemplo. No toca §2g: la viñeta de `shortName` ya remite a §2f.

### Alternativa si el juez lo considera fuera del alcance del plan

- Documentar el síntoma y abrir tarea aparte.
- No lo recomiendo: la PR dejaría el camino del PMTiles real, que es el objetivo de la tarea, con mapas rotulados en claves.
- Aun así no sería una pregunta de producto para Javier, sino una tarea de front pendiente.

### Lo que no he comprobado

- No he ejecutado la aplicación ni he visto las capturas.
- La causa de que Madrid quede sin rótulo la deduzco del código: ni el nombre ni `ES-MD` caben en su caja al encuadre de España. No la he medido.
- No he comprobado qué niveles de la demo cambiarían de variante con la regla revisada.

### Rutas

- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/labels.ts`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/src/map/MapCanvas.tsx`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/docs/analisis/ronda-3.md`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/front/react/docs/jurado/ronda-2.md`
- `C:/Git/Paranoia/Karpo.Fw.Go/.claude/worktrees/brave-elion-03b5d4/docs/trabajo/b2-front-mapas/consultas.md`

## constructor

- La viñeta de BACKLOG.md §2f la pidió el juez de UX y amplía la excepción de alcance, que el plan limitaba a una viñeta de §2g. ¿Se da por buena con la declaración en la PR?

**Recomendación: sí, se da por buena. Basta con declararla en la PR; no hace falta volver al planificador ni preguntar a Javier.**

**Lo que es seguro (comprobado en el repositorio):**

- La viñeta de §2f es sólo aditiva: `git diff origin/main -- BACKLOG.md` muestra 4 líneas nuevas al final de §2f, sin tocar las que había. Con la de §2g, es todo lo que cambia fuera de `front/react/` y `docs/trabajo/b2-front-mapas/`.
- Está dentro de las reglas del repositorio:
  - `CLAUDE.md`, «Documentación y decisiones»: «Lo pendiente va a `BACKLOG.md`».
  - `docs/FORMA-DE-TRABAJO.md` §5, juez de construcción: «La documentación del contexto y, si toca, `BACKLOG.md` cambian en la misma rama».
- La ampliación ya está escrita en `docs/trabajo/b2-front-mapas/03-construccion.md` (línea 150: «Excepción de alcance ampliada… Va también en la PR») y en su lista de documentación (línea 133).
- No toca nada de lo que la restricción de alcance protege: ni backend, ni código, ni el registro de decisiones.

**Mi opinión (criterio, no regla escrita):**

- El límite del plan a «una viñeta de §2g» respondía a la consulta 1 (dónde listar los supervivientes). No era una prohibición general de anotar pendientes.
- Esta viñeta nace de un cambio de comportamiento posterior al plan: los rótulos sin claves por debajo del mundo, que dejan a la Comunidad de Madrid sin rótulo. Es un dato nuevo para una tarea ya pedida (§2f, el `shortName` de B-26), y §2f es su sitio.
- Es documentación reversible y la pidió un juez. No es una desviación de patrón de las que §5 manda llevar a Javier como decisión; va informada en la PR.

**Condiciones para que el juez de construcción no la devuelva:**

1. En la PR, la línea de alcance nombra las dos viñetas, §2g y §2f. Dice que la de §2f la pidió el juez de UX y que el orquestador puede moverla o retirarla.
2. `02-plan.md` no se reescribe: es del planificador. La ampliación queda en `03-construccion.md`, donde ya está.
3. Comprobar que la entrada 3 de `docs/trabajo/b2-front-mapas/consultas.md` recoge la petición del juez de UX. Yo no la he abierto; `03-construccion.md` dice que existe. Esta consulta se añade como entrada nueva.
4. Ninguna otra línea de `BACKLOG.md` fuera de esas dos viñetas. Si otro juez pide una tercera, se consulta de nuevo en vez de ampliar por goteo.

**Riesgo:** conflicto de fusión en `BACKLOG.md` si otra rama añade al final de §2f. Es bajo y trivial de resolver; lo resuelve el orquestador al fusionar.
