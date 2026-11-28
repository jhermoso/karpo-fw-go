// Pruebas de mutación de la tarea front-humo-config (docs/trabajo/front-humo-config/03-construccion.md):
// sólo el código nuevo con decisiones. `npx stryker run stryker.front-humo.config.mjs`.
/** @type {import('@stryker-mutator/api/core').PartialStrykerOptions} */
export default {
  testRunner: 'vitest',
  vitest: { configFile: 'vitest.stryker-humo.config.ts' },
  coverageAnalysis: 'perTest',
  mutate: [
    'src/config/inherit-options.ts',
    'src/fields/record-label.ts',
    // Captura de la reserva de displayField y bucle de avisos de herencia.
    'src/config/normalize.ts:1344-1345',
    // Cuerpo de useRecordLabel.
    'src/fields/hooks.ts:89-92',
  ],
  reporters: ['clear-text', 'progress', 'html'],
  htmlReporter: { fileName: 'reports/mutation/front-humo.html' },
  tempDirName: '.stryker-tmp',
  // En el sitio: las pruebas leen ../angular/config y contexts/hr/domain/wellknown.go por ruta relativa, que
  // desde la copia de .stryker-tmp no existen. Stryker restaura los ficheros al acabar.
  inPlace: true,
  concurrency: 4,
  timeoutFactor: 3,
};
