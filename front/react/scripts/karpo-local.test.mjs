// Pruebas de las piezas puras de `npm run karpo:local` (scripts/karpo-local.mjs) para --pmtiles.
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import os from 'node:os';
import path from 'node:path';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';
import { PMTILES_PATH, PMTILES_SOURCE, VITE_CONFIG_SOURCE, checkPmtilesRange, optionValue, resolvePmtiles, withMapSource } from './karpo-local.mjs';

const manifest = JSON.parse(readFileSync(new URL('../demo/config/manifest.json', import.meta.url), 'utf8'));
const mapLevels = (m) => m.entities.flatMap((e) => (e.overlay?.views ?? []).filter((v) => v.kind === 'map').flatMap((v) => v.levels));

describe('withMapSource', () => {
  it('cambia la fuente de todos los niveles de las vistas de mapa y nada más', () => {
    const out = withMapSource(manifest, 'karpo-pmtiles');
    expect(mapLevels(manifest).length).toBeGreaterThan(0);
    expect(mapLevels(out).every((level) => level.source === 'karpo-pmtiles')).toBe(true);
    // Fuera del `source` de los niveles, el manifiesto es el mismo.
    const strip = (m) => JSON.parse(JSON.stringify(m, (key, value) => (key === 'source' && typeof value === 'string' ? undefined : value)));
    expect(strip(out)).toEqual(strip(manifest));
    expect(out.map.sources).toEqual(manifest.map.sources);
    // No toca el original.
    expect(mapLevels(manifest).some((level) => level.source === 'karpo-pmtiles')).toBe(false);
  });

  it('respeta las vistas que no son de mapa y las entidades sin vistas', () => {
    const tiny = {
      entities: [
        { id: 'a', overlay: { views: [{ kind: 'tree', source: { type: 'flat' } }, { kind: 'map', levels: [{ id: 'world', source: 'demo' }] }] } },
        { id: 'b' },
      ],
    };
    expect(withMapSource(tiny, 'x')).toEqual({
      entities: [
        { id: 'a', overlay: { views: [{ kind: 'tree', source: { type: 'flat' } }, { kind: 'map', levels: [{ id: 'world', source: 'x' }] }] } },
        { id: 'b' },
      ],
    });
  });
});

describe('opción --pmtiles', () => {
  it('lee el fichero que sigue a la opción y falla si no lo hay', () => {
    expect(optionValue(['--smoke', '--pmtiles', 'a.pmtiles'], '--pmtiles')).toBe('a.pmtiles');
    expect(optionValue(['--smoke'], '--pmtiles')).toBeUndefined();
    expect(() => optionValue(['--pmtiles'], '--pmtiles')).toThrow(/--pmtiles necesita un fichero/);
    expect(() => optionValue(['--pmtiles', '--smoke'], '--pmtiles')).toThrow(/necesita un fichero/);
  });

  it('el fichero tiene que existir y ser un fichero; se nombra en el error', () => {
    const dir = mkdtempSync(path.join(os.tmpdir(), 'karpo-local-test-'));
    try {
      writeFileSync(path.join(dir, 'x.pmtiles'), 'PMTiles');
      expect(resolvePmtiles('x.pmtiles', dir)).toBe(path.join(dir, 'x.pmtiles'));
      expect(() => resolvePmtiles('no.pmtiles', dir)).toThrow(/no existe el PMTiles .*no\.pmtiles/);
      expect(() => resolvePmtiles('.', dir)).toThrow(/no es un fichero/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it('la configuración de Vite añade el proxy del PMTiles y el manifiesto con la fuente sólo con KARPO_MAP_SOURCE', () => {
    expect(PMTILES_PATH).toBe('/geo/karpo.pmtiles');
    expect(PMTILES_SOURCE).toBe('karpo-pmtiles');
    expect(manifest.map.sources[PMTILES_SOURCE]).toMatchObject({ type: 'pmtiles', url: PMTILES_PATH });
    expect(VITE_CONFIG_SOURCE).toContain("...(mapSource ? ['/geo/karpo.pmtiles'] : [])");
    expect(VITE_CONFIG_SOURCE).toContain('process.env.KARPO_MAP_SOURCE');
    expect(VITE_CONFIG_SOURCE).toContain("import { withMapSource } from '../scripts/lib/map-source.mjs'");
  });
});

describe('comprobación por rangos del PMTiles', () => {
  let server;
  let base = '';
  const header = Buffer.concat([Buffer.from('PMTiles'), Buffer.from([3]), Buffer.alloc(119)]);
  beforeAll(async () => {
    server = createServer((req, res) => {
      if (req.url === '/bien' && req.headers.range === 'bytes=0-126') {
        res.writeHead(206, { 'Accept-Ranges': 'bytes', 'Content-Range': 'bytes 0-126/1000' });
        res.end(header);
      } else if (req.url === '/entero') {
        res.writeHead(200);
        res.end(Buffer.concat([header, Buffer.alloc(10)]));
      } else {
        res.writeHead(206, { 'Accept-Ranges': 'bytes' });
        res.end(Buffer.alloc(127));
      }
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    base = `http://127.0.0.1:${server.address().port}`;
  });
  afterAll(() => new Promise((resolve) => server.close(resolve)));

  it('acepta 206, Accept-Ranges y 127 bytes de un PMTiles v3', async () => {
    expect(await checkPmtilesRange(`${base}/bien`)).toBeNull();
  });

  it('dice qué falla si no se sirve por rangos o no es un PMTiles', async () => {
    expect(await checkPmtilesRange(`${base}/entero`)).toBe('HTTP 200, Accept-Ranges ausente, 137 bytes');
    expect(await checkPmtilesRange(`${base}/otro`)).toBe('no es un PMTiles v3');
  });
});
