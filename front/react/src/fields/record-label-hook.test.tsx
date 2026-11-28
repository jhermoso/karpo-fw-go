// useRecordLabel: la etiqueta del registro con el lookup del displayField resuelto por la caché.
import { renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiContext, ManifestContext, type EntityApi, type EntityConfig, type Row } from '../contracts';
import { useRecordLabel } from './hooks';
import { clearLookupCache } from './lookup-cache';

const UUID = '0192a000-0000-7000-9000-0000000000bb';

function config(displayField: string, lookup: boolean): EntityConfig {
  const column = lookup
    ? { field: displayField, label: { literal: 'P' }, kind: 'lookup' as const, required: false, editable: true, sortable: false, lookup: { entity: 'party', valueField: 'id', displayField: 'name' } }
    : { field: displayField, label: { literal: 'N' }, kind: 'text' as const, required: false, editable: true, sortable: false };
  return {
    id: 'e',
    name: { literal: 'E' },
    namePlural: { literal: 'Es' },
    endpoint: '/e',
    apiVersioned: true,
    primaryKey: 'id',
    displayField,
    editable: true,
    saveMode: 'form',
    presentation: 'panel',
    dataSource: { pagination: 'server', listStyle: 'maintenance', baseFilter: {} },
    columns: [column],
    filters: [],
    form: null,
    detail: { sections: [], childGrids: [] },
    views: [{ kind: 'grid' }],
    defaultView: 'grid',
    commands: [],
    help: [],
    warnings: [],
  };
}

function wrapperFor(api: EntityApi) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <ApiContext.Provider value={api}>
        <ManifestContext.Provider value={null}>{children}</ManifestContext.Provider>
      </ApiContext.Provider>
    );
  };
}

beforeEach(() => clearLookupCache());

describe('useRecordLabel', () => {
  it('sin lookup y con valor: no carga nunca, da el valor y no llama a la API', () => {
    const api = { get: vi.fn() } as unknown as EntityApi;
    const row = { id: 'r', name: 'Sede' } as Row;
    const { result, rerender } = renderHook(() => useRecordLabel(row, config('name', false)), { wrapper: wrapperFor(api) });
    expect(result.current).toEqual({ label: 'Sede', loading: false });
    rerender();
    expect(result.current).toEqual({ label: 'Sede', loading: false });
    expect(api.get).not.toHaveBeenCalled();
  });

  it('con lookup y caché vacía: primero carga; después la etiqueta, con un solo GET aunque se monte dos veces', async () => {
    const api = { get: vi.fn().mockResolvedValue({ id: UUID, name: 'Acme' }) } as unknown as EntityApi;
    const row = { id: 'r', supplier: UUID } as Row;
    const cfg = config('supplier', true);
    const first = renderHook(() => useRecordLabel(row, cfg), { wrapper: wrapperFor(api) });
    expect(first.result.current).toEqual({ label: undefined, loading: true });
    await waitFor(() => expect(first.result.current).toEqual({ label: 'Acme', loading: false }));
    const second = renderHook(() => useRecordLabel(row, cfg), { wrapper: wrapperFor(api) });
    expect(second.result.current).toEqual({ label: 'Acme', loading: false });
    expect(api.get).toHaveBeenCalledTimes(1);
  });

  it('con lookup y un GET que falla, acaba sin etiqueta y sin cargar', async () => {
    const api = { get: vi.fn().mockRejectedValue(new Error('x')) } as unknown as EntityApi;
    const row = { id: 'r', supplier: UUID } as Row;
    const { result } = renderHook(() => useRecordLabel(row, config('supplier', true)), { wrapper: wrapperFor(api) });
    await waitFor(() => expect(result.current).toEqual({ label: undefined, loading: false }));
  });

  it('sin fila: sin etiqueta y sin cargar', () => {
    const api = { get: vi.fn() } as unknown as EntityApi;
    const { result } = renderHook(() => useRecordLabel(undefined, config('supplier', true)), { wrapper: wrapperFor(api) });
    expect(result.current).toEqual({ label: undefined, loading: false });
    expect(api.get).not.toHaveBeenCalled();
  });
});
