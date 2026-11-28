// Pruebas de mutación del front (StrykerJS, FORMA-DE-TRABAJO §8): `npm run mutacion`.
// Muta la lógica pura del mapa y la prueba con el proyecto `unit` reducido de vitest.stryker.config.ts.
// El informe HTML queda en reports/mutation/index.html (no se versiona).
/** @type {import('@stryker-mutator/api/core').PartialStrykerOptions} */
export default {
  testRunner: 'vitest',
  vitest: { configFile: 'vitest.stryker.config.ts' },
  mutate: ['src/map/aggregate.ts', 'src/map/nav.ts', 'src/map/sources.ts', 'src/map/attribution.ts'],
  coverageAnalysis: 'perTest',
  reporters: ['clear-text', 'progress', 'html'],
  htmlReporter: { fileName: 'reports/mutation/index.html' },
  tempDirName: '.stryker-tmp',
  concurrency: 4,
  timeoutFactor: 3,
};
