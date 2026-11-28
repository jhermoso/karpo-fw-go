// El PMTiles real que sirve Go en /geo/karpo.pmtiles (KARPO_PMTILES; lo genera tools/geo/build.sh, fuera
// del repositorio). Prueba opcional: sólo corre con `KARPO_PMTILES=<fichero>`; en la batería se salta.
// Comprueba lo que el front da por hecho: cabecera y zooms, capas, atribución (Q-8) y claves (B-2).
import { open, type FileHandle } from 'node:fs/promises';
import { PMTiles, type RangeResponse, type Source } from 'pmtiles';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { decodeTile, type DecodedLayer } from '../test/mvt';
import { sourceAttribution } from './attribution';
import { truthy } from './geo';
import { TILE_MAXZOOM } from './use-map-level';

const FILE = process.env.KARPO_PMTILES;

/** Lectura por rangos del disco: no carga el fichero entero. */
function fileSource(handle: FileHandle, key: string): Source {
  return {
    getKey: () => key,
    getBytes: async (offset: number, length: number): Promise<RangeResponse> => {
      const buffer = Buffer.alloc(length);
      const { bytesRead } = await handle.read(buffer, 0, length, offset);
      return { data: buffer.buffer.slice(buffer.byteOffset, buffer.byteOffset + bytesRead) as ArrayBuffer };
    },
  };
}

describe.skipIf(!FILE)('karpo.pmtiles real (KARPO_PMTILES)', () => {
  let handle: FileHandle;
  let archive: PMTiles;
  let layers: DecodedLayer[];
  const layer = (name: string) => layers.find((l) => l.name === name)!;

  beforeAll(async () => {
    handle = await open(FILE!, 'r');
    archive = new PMTiles(fileSource(handle, FILE!));
    const tile = await archive.getZxy(0, 0, 0);
    expect(tile).toBeDefined();
    layers = decodeTile(new Uint8Array(tile!.data));
  });
  afterAll(async () => handle?.close());

  it('cabecera PMTiles v3 de teselas MVT, de z0 al zoom máximo del front', async () => {
    const header = await archive.getHeader();
    expect(header.specVersion).toBe(3);
    expect(header.tileType).toBe(1); // MVT
    expect(header.minZoom).toBe(0);
    expect(header.maxZoom).toBe(TILE_MAXZOOM);
  });

  it('los metadatos declaran las capas boundaries y labels', async () => {
    const metadata = (await archive.getMetadata()) as { vector_layers: { id: string }[] };
    expect(metadata.vector_layers.map((l) => l.id)).toEqual(expect.arrayContaining(['boundaries', 'labels']));
  });

  it('la atribución viaja en el TileJSON (la del IGN) y el front la escribe sin etiquetas', async () => {
    const tilejson = (await archive.getTileJson('pmtiles://x')) as { attribution?: string };
    expect(tilejson.attribution).toContain('ign.es');
    const text = sourceAttribution(tilejson);
    expect(text).toBe(tilejson.attribution!.replace(/<[^>]*>/g, '').replace(/\s+/g, ' ').trim());
    expect(text).toContain('ign.es');
    expect(text).not.toMatch(/[<>]/);
  });

  it('z0, capa boundaries: claves del mapa de la API, sin NUTS 1 ni NUTS 2 ni provincias insulares', () => {
    const features = layer('boundaries').features;
    expect(features.length).toBeGreaterThan(0);
    for (const f of features) {
      expect(typeof f.properties.code).toBe('string');
      expect(['country', '2', '3', 'local']).toContain(f.properties.level);
      if (f.properties.level !== 'country') expect(f.properties.parentCode, String(f.properties.code)).toBeTruthy();
    }
    const codes = new Set(features.map((f) => String(f.properties.code)));
    for (const code of ['ES', 'ES-MD', '28']) expect(codes.has(code), code).toBe(true);
    expect([...codes].filter((code) => /^ES\d{1,2}$/.test(code))).toEqual([]);
    for (const code of ['07', '35', '38']) expect(codes.has(code), code).toBe(false);
    const madrid = features.find((f) => f.properties.code === 'ES-MD')!;
    expect(truthy(madrid.properties.hasChildren)).toBe(true);
  });

  it('z0, capa labels: los municipios cuelgan de su provincia o, en las islas, de su isla', () => {
    const labels = layer('labels').features;
    expect(labels.find((f) => f.properties.code === '28079')?.properties.parentCode).toBe('28');
    expect(labels.find((f) => f.properties.code === '07040')?.properties.parentCode).toBe('ES532');
  });
});
