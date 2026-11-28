// Fuente de geometría de las vistas de mapa del manifiesto (para `npm run karpo:local -- --pmtiles`). Puro.

/**
 * Copia del manifiesto con el `source` de cada nivel de cada vista `map` cambiado a `sourceId`; el resto
 * (fuentes, otras vistas, otras entidades) no se toca.
 * @template T
 * @param {T} manifest
 * @param {string} sourceId
 * @returns {T}
 */
export function withMapSource(manifest, sourceId) {
  const copy = structuredClone(manifest);
  for (const entity of copy.entities ?? []) {
    for (const view of entity.overlay?.views ?? []) {
      if (view.kind !== 'map') continue;
      view.levels = (view.levels ?? []).map((level) => ({ ...level, source: sourceId }));
    }
  }
  return copy;
}
