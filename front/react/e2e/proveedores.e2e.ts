// Proveedores y Activos tras el humo contra Go del 2026-11-28: las listas cerradas que Go declara sólo en
// `form` se ven con su etiqueta (cuadrícula y ficha), la ficha de un proveedor se titula con el nombre del
// party y no con su UUID, y la retención sale con el formato local.
import type { Page } from 'playwright-core';
import { expect, it } from 'vitest';
import { attr, poll } from './lib/esperar';
import { e2eSuite } from './lib/suite';

const CATEGORIES = ['goods', 'rent', 'repairs', 'professional-services', 'transport', 'insurance', 'advertising', 'supplies', 'other-services', 'fixed-asset'];
const ASSET_CLASSES = ['land', 'buildings', 'machinery', 'tooling', 'furniture', 'computers', 'vehicles', 'software', 'other'];
const UUID = /^[0-9a-f-]{36}$/i;

const cells = (page: Page, column: string) => page.locator(`[role="row"][data-th="record"] [data-kx-col="${column}"]`);
const sheetOf = (page: Page) => page.locator('section[data-th="sheet"]');

async function texts(page: Page, column: string): Promise<string[]> {
  await poll(() => cells(page, column).count()).toBeGreaterThan(0);
  return (await cells(page, column).allInnerTexts()).map((t) => t.trim()).filter(Boolean);
}

e2eSuite('proveedores', ({ open }) => {
  it('la categoría se ve con su etiqueta en español y nunca con el valor crudo', async () => {
    const { page } = await open({ path: '/supplier' });
    const values = await texts(page, 'category');
    expect(values.length).toBeGreaterThan(0);
    expect(values.filter((v) => CATEGORIES.includes(v))).toEqual([]);
    expect(values.some((v) => /\(\d+x?\)$/.test(v))).toBe(true);
  });

  it('la retención sale con coma decimal y nunca con punto', async () => {
    const { page } = await open({ path: '/supplier' });
    const values = await texts(page, 'withholdingRate');
    expect(values.filter((v) => /^\d+\.\d{2}$/.test(v))).toEqual([]);
    expect(values.some((v) => /^\d+,\d{2}$/.test(v))).toBe(true);
  });

  it('la ficha en edición se titula con el nombre del proveedor y la categoría es un selector', async () => {
    const { page } = await open({ path: '/supplier' });
    await cells(page, 'paymentDays').first().dblclick();
    await page.waitForURL(/\/supplier\/[\w-]+\?mode=edit/);
    await attr(sheetOf(page), 'data-kx-mode').toBe('edit');
    const heading = sheetOf(page).getByRole('heading', { level: 2 });
    await poll(async () => (await heading.innerText()).trim()).not.toBe('Proveedor');
    const title = (await heading.innerText()).trim();
    expect(title).not.toMatch(UUID);
    expect(title.length).toBeGreaterThan(0);
    const category = sheetOf(page).getByRole('combobox', { name: /Categoría de gasto/ });
    expect(await category.count()).toBe(1);
    expect(await category.evaluate((el) => (el as HTMLSelectElement).selectedOptions[0]?.textContent ?? '')).not.toMatch(/^[a-z-]+$/);
  });

  it('en Activos la clase se ve en español', async () => {
    const { page } = await open({ path: '/asset' });
    const values = await texts(page, 'class');
    expect(values.length).toBeGreaterThan(0);
    expect(values.filter((v) => ASSET_CLASSES.includes(v))).toEqual([]);
  });
});
