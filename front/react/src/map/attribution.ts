// Atribución de la geometría (Q-8): la licencia CC BY 4.0 del IGN obliga a citar la fuente. El texto
// viaja en la metadata del propio PMTiles (`attribution`); el protocolo `pmtiles://` lo pasa a MapLibre
// en el TileJSON y MapLibre lo guarda en la fuente. Aquí sólo se limpia para escribirlo como texto. Puro.

/** Texto de atribución de una fuente de MapLibre (`source.attribution`), sin etiquetas HTML y recortado; '' si no hay. */
export function sourceAttribution(source: unknown): string {
  if (typeof source !== 'object' || source === null) return '';
  const attribution = (source as { attribution?: unknown }).attribution;
  if (typeof attribution !== 'string') return '';
  return attribution.replace(/<[^>]*>/g, '').replace(/\s+/g, ' ').trim();
}
