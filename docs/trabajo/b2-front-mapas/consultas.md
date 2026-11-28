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
