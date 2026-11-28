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
