import { QueryClient } from '@tanstack/react-query';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Boundary, BoundaryDetail, EntityApiExt } from '../api';
import { LIST_ALL_LIMIT, MAX_PAGE_SIZE, type BoundaryQuery } from '../api/entity-api';
import type { GeoFeature } from './geo';
import type { MapViewDef } from './nav';
import {
  absoluteUrl,
  boundaryDetail,
  clearBoundaryCache,
  fetchGeoCollection,
  isSchematicSource,
  loadChains,
  loadCodeIndex,
  resolveTrail,
  type CodeEntry,
} from './sources';
import { lookupCode } from './use-map-level';

afterEach(() => vi.restoreAllMocks());

const feature = (code: string, name: string, parentCode: string, hasChildren = true): GeoFeature => ({
  code,
  name,
  shortName: '',
  level: '',
  parentCode,
  hasChildren,
  bbox: [0, 0, 1, 1],
  center: [0.5, 0.5],
  poleRadius: 0,
  props: {},
});

describe('índice de claves de un nivel', () => {
  // Páginas de `GET /api/geography/boundaries?level=` (el tamaño lo fuerza la API falsa).
  function pagedApi(rows: Partial<Boundary>[], pageSize: number, total = rows.length) {
    const calls: BoundaryQuery[] = [];
    const api = {
      boundaries: vi.fn(async (query: BoundaryQuery = {}) => {
        calls.push(query);
        const page = query.page ?? 1;
        return { items: rows.slice((page - 1) * pageSize, page * pageSize) as Boundary[], total, page, pageSize };
      }),
    } as unknown as Pick<EntityApiExt, 'boundaries'>;
    return { api, calls };
  }

  it('recorre todas las páginas y guarda el padre y el nombre de cada clave activa', async () => {
    const { api, calls } = pagedApi(
      [
        { name: 'Madrid', code: '28', parentCode: 'ES-MD', level: '3' },
        { name: 'Mallorca', code: 'ES532', parentCode: 'ES-IB', level: '3' },
        { name: 'Palma', code: '07040', parentCode: 'ES532', level: 'local' },
        { name: 'Spain', code: 'ES', level: 'country' },
      ],
      2,
    );
    const index = await loadCodeIndex(api, '3');
    expect(calls).toEqual([
      { level: '3', page: 1, size: MAX_PAGE_SIZE },
      { level: '3', page: 2, size: MAX_PAGE_SIZE },
    ]);
    expect(index.get('28')).toEqual({ code: '28', parentCode: 'ES-MD', name: 'Madrid' });
    expect(index.get('ES532')).toEqual({ code: 'ES532', parentCode: 'ES-IB', name: 'Mallorca' });
    expect(index.get('07040')?.parentCode).toBe('ES532');
    expect(index.get('ES')).toEqual({ code: 'ES', parentCode: null, name: 'Spain' });
  });

  it('deja fuera lo que no tiene clave y, ante una clave repetida, se queda con la activa', async () => {
    const { api } = pagedApi(
      [
        { name: 'Este', nutsCode: 'ES5', level: '1' },
        { name: 'Madrid (antigua)', code: '28', parentCode: 'ANTIGUO', active: false },
        { name: 'Madrid', code: ' 28 ', parentCode: 'ES-MD', active: true },
        { name: 'Madrid (otra antigua)', code: '28', parentCode: 'X', active: false },
        { name: '', code: '99' },
      ],
      10,
    );
    const index = await loadCodeIndex(api, '3');
    expect([...index.keys()]).toEqual(['28', '99']);
    expect(index.get('28')).toEqual({ code: '28', parentCode: 'ES-MD', name: 'Madrid' });
    // Sin nombre, la clave hace de nombre.
    expect(index.get('99')).toEqual({ code: '99', parentCode: null, name: '99' });
  });

  it('para si una página viene vacía aunque `total` diga que hay más, o al llegar al límite', async () => {
    const empty = pagedApi([{ name: 'Madrid', code: '28', parentCode: 'ES-MD' }], 1, 5);
    expect([...(await loadCodeIndex(empty.api, '3')).keys()]).toEqual(['28']);
    expect(empty.calls).toHaveLength(2);
    const huge = {
      boundaries: vi.fn(async (query: BoundaryQuery = {}) => ({
        items: Array.from({ length: MAX_PAGE_SIZE }, (_unused, i) => ({ id: `${query.page}-${i}`, name: 'x', code: `${query.page}-${i}` }) as Boundary),
        total: LIST_ALL_LIMIT * 2,
        page: query.page ?? 1,
        pageSize: MAX_PAGE_SIZE,
      })),
    } as unknown as Pick<EntityApiExt, 'boundaries'>;
    const index = await loadCodeIndex(huge, 'local');
    expect(huge.boundaries).toHaveBeenCalledTimes(LIST_ALL_LIMIT / MAX_PAGE_SIZE);
    expect(index.size).toBe(LIST_ALL_LIMIT);
  });
});

describe('migas deducidas de la URL', () => {
  // Geometría por nivel y padre, como los ficheros world / country-ES / region-ES-MD de la demo.
  const data: Record<string, GeoFeature[]> = {
    '0:': [feature('ES', 'Spain', ''), feature('FR', 'France', '')],
    '1:ES': [feature('ES-MD', 'Comunidad de Madrid', 'ES'), feature('ES-CT', 'Cataluña', 'ES'), feature('ES-IB', 'Illes Balears', 'ES')],
    '2:ES-MD': [feature('28', 'Madrid', 'ES-MD')],
    '2:ES-IB': [feature('ES531', 'Eivissa y Formentera', 'ES-IB', false), feature('ES532', 'Mallorca', 'ES-IB', false)],
  };
  // Lo que dice la API de cada clave, por el nivel (`index`) en el que se ve la clave.
  const known: Record<string, CodeEntry> = {
    '0:ES': { code: 'ES', parentCode: null, name: 'España (API)' },
    '1:ES-MD': { code: 'ES-MD', parentCode: 'ES', name: 'Comunidad de Madrid (API)' },
    '1:ES-IB': { code: 'ES-IB', parentCode: 'ES', name: 'Illes Balears (API)' },
    '2:28': { code: '28', parentCode: 'ES-MD', name: 'Madrid (API)' },
    '2:ES532': { code: 'ES532', parentCode: 'ES-IB', name: 'Mallorca (API)' },
  };
  const calls: string[] = [];
  const lookups: string[] = [];
  const load = async (index: number, parent: string | null) => {
    calls.push(`${index}:${parent ?? ''}`);
    return data[`${index}:${parent ?? ''}`] ?? null;
  };
  const lookup = async (index: number, code: string) => {
    lookups.push(`${index}:${code}`);
    return known[`${index}:${code}`] ?? null;
  };
  const tiles = async () => null;
  const reset = () => {
    calls.length = 0;
    lookups.length = 0;
  };

  it('con GeoJSON sube por el padre que da la API y toma nombre y caja de la geometría del padre', async () => {
    reset();
    const crumbs = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load, lookup });
    expect(crumbs).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 1, code: 'ES', name: 'Spain', bbox: [0, 0, 1, 1] },
      { index: 2, code: 'ES-MD', name: 'Comunidad de Madrid', bbox: [0, 0, 1, 1] },
      { index: 3, code: '28', name: 'Madrid', bbox: [0, 0, 1, 1] },
    ]);
    expect(calls).toEqual(['2:ES-MD', '1:ES', '0:']);
    // El país se encuentra en la geometría del mundo: no se pregunta a la API por él.
    expect(lookups).toEqual(['2:28', '1:ES-MD']);
  });

  it('con teselas (sin geometría que leer) los nombres salen de la API y las migas van sin caja', async () => {
    reset();
    const crumbs = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load: tiles, lookup });
    expect(crumbs).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 1, code: 'ES', name: 'España (API)' },
      { index: 2, code: 'ES-MD', name: 'Comunidad de Madrid (API)' },
      { index: 3, code: '28', name: 'Madrid (API)' },
    ]);
    expect(lookups).toEqual(['2:28', '1:ES-MD', '0:ES']);
  });

  it('una isla sube a su comunidad y de ahí al país', async () => {
    reset();
    const crumbs = await resolveTrail({ nav: { index: 3, code: 'ES532' }, rootName: 'Mundo', load, lookup });
    expect(crumbs.map((crumb) => [crumb.code, crumb.name])).toEqual([
      [null, 'Mundo'],
      ['ES', 'Spain'],
      ['ES-IB', 'Illes Balears'],
      ['ES532', 'Mallorca'],
    ]);
    expect(calls).toEqual(['2:ES-IB', '1:ES', '0:']);
  });

  it('con skipSingle marca como saltada la miga cuyo nivel sólo tenía una delimitación con detalle (M-4)', async () => {
    const trail = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load, lookup, skipSingle: true });
    expect(trail.map((crumb) => [crumb.name, crumb.skipped === true])).toEqual([
      ['Mundo', false],
      ['Spain', false],
      ['Comunidad de Madrid', true],
      ['Madrid', false],
    ]);
    // La comunidad tiene varias hermanas en `country-ES` pero el nivel de las provincias de Madrid sólo una.
    const without = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load, lookup });
    expect(without.some((crumb) => crumb.skipped)).toBe(false);
    // Las islas de Baleares son dos (y sin detalle): nada se salta.
    const island = await resolveTrail({ nav: { index: 3, code: 'ES532' }, rootName: 'Mundo', load, lookup, skipSingle: true });
    expect(island.some((crumb) => crumb.skipped)).toBe(false);
    // Con teselas no se sabe cuántas hay: tampoco se salta nada.
    const tiled = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load: tiles, lookup, skipSingle: true });
    expect(tiled.some((crumb) => crumb.skipped)).toBe(false);
  });

  it('un nivel de arriba se resuelve con una sola lectura y el mundo no lee nada', async () => {
    reset();
    expect(await resolveTrail({ nav: { index: 1, code: 'ES' }, rootName: 'Mundo', load, lookup })).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 1, code: 'ES', name: 'Spain', bbox: [0, 0, 1, 1] },
    ]);
    expect(calls).toEqual(['0:']);
    expect(lookups).toEqual([]);
    reset();
    expect(await resolveTrail({ nav: { index: 0, code: null }, rootName: 'Mundo', load, lookup })).toEqual([{ index: 0, code: null, name: 'Mundo' }]);
    expect(calls).toEqual([]);
    expect(lookups).toEqual([]);
  });

  it('un país que no está ni en la geometría ni en la API lleva su código', async () => {
    expect(await resolveTrail({ nav: { index: 1, code: 'XX' }, rootName: 'Mundo', load, lookup })).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 1, code: 'XX', name: 'XX' },
    ]);
  });

  it('si la API no conoce la clave, la miga lleva el código, la ruta termina ahí y no se lee geometría', async () => {
    reset();
    const crumbs = await resolveTrail({ nav: { index: 3, code: '99' }, rootName: 'Mundo', load, lookup });
    expect(crumbs).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 3, code: '99', name: '99' },
    ]);
    expect(calls).toEqual([]);
  });

  it('sin nivel por debajo del mundo o sin código no hay nada que resolver', async () => {
    reset();
    expect(await resolveTrail({ nav: { index: 0, code: 'ES' }, rootName: 'Mundo', load, lookup })).toEqual([{ index: 0, code: null, name: 'Mundo' }]);
    expect(await resolveTrail({ nav: { index: 2, code: null }, rootName: 'Mundo', load, lookup })).toEqual([{ index: 0, code: null, name: 'Mundo' }]);
    expect(calls).toEqual([]);
    expect(lookups).toEqual([]);
  });

  it('con skipSingle sólo se salta el nivel de una delimitación que tiene detalle, y la que se busca', async () => {
    const one = async (index: number, parent: string | null) =>
      index === 2 && parent === 'ES-MD' ? [feature('28', 'Madrid', 'ES-MD', false)] : load(index, parent);
    const childless = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load: one, lookup, skipSingle: true });
    expect(childless.some((crumb) => crumb.skipped)).toBe(false);
    // Una geometría del padre con una sola delimitación que no es la buscada: ni se salta ni se rompe.
    const other = async (index: number, parent: string | null) =>
      index === 2 && parent === 'ES-MD' ? [feature('77', 'Otra', 'ES-MD', true)] : load(index, parent);
    const trail = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load: other, lookup, skipSingle: true });
    expect(trail.some((crumb) => crumb.skipped)).toBe(false);
    expect(trail[3]).toEqual({ index: 3, code: '28', name: 'Madrid (API)' });
  });

  it('si el padre no tiene geometría, el nombre sale de la API y se sigue subiendo', async () => {
    const partial = async (index: number, parent: string | null) => (index === 2 ? null : load(index, parent));
    const crumbs = await resolveTrail({ nav: { index: 3, code: '28' }, rootName: 'Mundo', load: partial, lookup });
    expect(crumbs[3]).toEqual({ index: 3, code: '28', name: 'Madrid (API)' });
    expect(crumbs[2]).toEqual({ index: 2, code: 'ES-MD', name: 'Comunidad de Madrid', bbox: [0, 0, 1, 1] });
  });
});

describe('clave de la API desde las migas (lookupCode)', () => {
  const view = {
    kind: 'map',
    levels: [
      { id: 'world', boundaryLevel: 'country' },
      { id: 'country', boundaryLevel: '2' },
      { id: 'region', boundaryLevel: '3' },
      { id: 'city', boundaryLevel: 'local' },
    ],
  } as unknown as MapViewDef;

  it('lee el índice de un nivel una sola vez por sesión', async () => {
    const client = new QueryClient();
    const boundaries = vi.fn(async (query: BoundaryQuery = {}) => ({
      items: [{ id: 'p', name: 'Madrid', code: '28', parentCode: 'ES-MD' }] as Boundary[],
      total: 1,
      page: query.page ?? 1,
      pageSize: MAX_PAGE_SIZE,
    }));
    const api = { boundaries } as unknown as EntityApiExt;
    expect(await lookupCode(client, api, view, 2, '28')).toEqual({ code: '28', parentCode: 'ES-MD', name: 'Madrid' });
    expect(await lookupCode(client, api, view, 2, '99')).toBeNull();
    expect(boundaries).toHaveBeenCalledTimes(1);
    expect(boundaries.mock.calls[0]![0]).toMatchObject({ level: '3' });
  });

  it('sin permiso (la API falla) devuelve null y las migas se quedan con el código', async () => {
    const client = new QueryClient();
    const api = { boundaries: vi.fn(async () => Promise.reject(new Error('403'))) } as unknown as EntityApiExt;
    expect(await lookupCode(client, api, view, 2, '28')).toBeNull();
    const crumbs = await resolveTrail({
      nav: { index: 3, code: '28' },
      rootName: 'Mundo',
      load: async () => null,
      lookup: (index, code) => lookupCode(client, api, view, index, code),
    });
    expect(crumbs).toEqual([
      { index: 0, code: null, name: 'Mundo' },
      { index: 3, code: '28', name: '28' },
    ]);
  });
});

describe('cadena de antecesores con caché', () => {
  const details: Record<string, Partial<BoundaryDetail>> = {
    muni: { id: 'muni', level: 'local', code: '28079', ancestors: [{ id: 'prov', name: 'Madrid' }, { id: 'ccaa', name: 'CM' }] as never },
    prov: { id: 'prov', level: '3', code: '28', ancestors: [] },
    ccaa: { id: 'ccaa', level: '2', code: 'ES-MD', ancestors: [] },
    other: { id: 'other', level: 'local', code: '08019', ancestors: [{ id: 'ccaa', name: 'CM' }, { id: 'perdido', name: 'x' }] as never },
    island: { id: 'island', level: 'local', code: '07040', ancestors: [{ id: 'mallorca', level: '3', code: 'ES532' }, { id: 'ccaa', name: 'CM' }] as never },
  };
  function fakeApi() {
    const calls: string[] = [];
    const api = {
      boundary: vi.fn(async (id: string) => {
        calls.push(id);
        const found = details[id];
        if (!found) throw new Error('404');
        return found as BoundaryDetail;
      }),
    } as unknown as EntityApiExt;
    return { api, calls };
  }

  it('completa los antecesores sin nivel ni código pidiéndolos, una sola vez cada uno', async () => {
    const { api, calls } = fakeApi();
    const chains = await loadChains(api, ['muni', 'other']);
    expect(chains.get('muni')).toEqual([
      { level: 'local', code: '28079' },
      { level: '3', code: '28' },
      { level: '2', code: 'ES-MD' },
    ]);
    // `other` comparte la comunidad con `muni` (caché) y un antecesor inexistente no rompe la cadena.
    expect(chains.get('other')).toEqual([
      { level: 'local', code: '08019' },
      { level: '2', code: 'ES-MD' },
    ]);
    expect(calls.filter((id) => id === 'ccaa')).toHaveLength(1);
    expect(calls.filter((id) => id === 'muni')).toHaveLength(1);
    // Una segunda carga no vuelve a pedir lo ya conocido.
    const before = calls.length;
    await loadChains(api, ['muni']);
    expect(calls.length).toBe(before);
  });

  it('un antecesor que ya trae nivel y clave no se vuelve a pedir', async () => {
    const { api, calls } = fakeApi();
    const chains = await loadChains(api, ['island']);
    expect(chains.get('island')).toEqual([
      { level: 'local', code: '07040' },
      { level: '3', code: 'ES532' },
      { level: '2', code: 'ES-MD' },
    ]);
    expect(calls).toEqual(['island', 'ccaa']);
  });

  it('una delimitación inexistente no se cuenta y se puede reintentar', async () => {
    const { api, calls } = fakeApi();
    const chains = await loadChains(api, ['no-existe', 'prov']);
    expect(chains.has('no-existe')).toBe(false);
    expect(chains.get('prov')).toEqual([{ level: '3', code: '28' }]);
    await boundaryDetail(api, 'no-existe');
    expect(calls.filter((id) => id === 'no-existe')).toHaveLength(2);
    clearBoundaryCache(api);
    await boundaryDetail(api, 'prov');
    expect(calls.filter((id) => id === 'prov')).toHaveLength(2);
  });
});

describe('lectura de la geometría', () => {
  const ok = (body: unknown) => new Response(JSON.stringify(body), { status: 200, headers: { 'content-type': 'application/json' } });

  it('lee una colección, devuelve null ante un 404 y falla ante otros errores o un JSON que no es una colección', async () => {
    const spy = vi.spyOn(globalThis, 'fetch');
    spy.mockResolvedValueOnce(ok({ type: 'FeatureCollection', features: [] }));
    expect(await fetchGeoCollection('http://x.test/geo/world.geojson')).toEqual({ type: 'FeatureCollection', features: [] });
    spy.mockResolvedValueOnce(new Response('no', { status: 404 }));
    expect(await fetchGeoCollection('http://x.test/geo/city-XX.geojson')).toBeNull();
    spy.mockResolvedValueOnce(new Response('mal', { status: 500 }));
    await expect(fetchGeoCollection('http://x.test/geo/world.geojson')).rejects.toThrow(/HTTP 500/);
    spy.mockResolvedValueOnce(ok({ hola: 1 }));
    await expect(fetchGeoCollection('http://x.test/geo/world.geojson')).rejects.toThrow(/colección/);
  });

  it('las direcciones relativas se hacen absolutas contra el origen', () => {
    expect(absoluteUrl('/geo/world.geojson', 'http://localhost:3000/a/b')).toBe('http://localhost:3000/geo/world.geojson');
    expect(absoluteUrl('https://cdn.propio.test/x.pmtiles', 'http://localhost:3000/')).toBe('https://cdn.propio.test/x.pmtiles');
  });

  it('la fuente de demostración se reconoce por su declaración o por su nombre', () => {
    expect(isSchematicSource('x', { type: 'geojson', url: '/g', schematic: true } as never)).toBe(true);
    expect(isSchematicSource('demo-geojson', { type: 'geojson', url: '/g' })).toBe(true);
    expect(isSchematicSource('produccion', { type: 'pmtiles', url: '/g', layer: 'b' })).toBe(false);
    expect(isSchematicSource('demo', undefined)).toBe(false);
  });
});
