// Configuración de vitest para StrykerJS (stryker.config.mjs): sólo las pruebas unitarias del mapa,
// en Node. Fuera, las que leen ficheros PMTiles (lentas y no prueban los ficheros mutados).
import { defineConfig } from 'vitest/config';

export default defineConfig({
  test: {
    name: 'unit',
    environment: 'node',
    include: ['src/map/**/*.test.ts'],
    exclude: ['**/node_modules/**', 'src/map/pmtiles-real.test.ts', 'src/map/pmtiles-file.test.ts'],
    testTimeout: 20_000,
  },
});
