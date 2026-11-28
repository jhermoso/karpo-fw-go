import { describe, expect, it } from 'vitest';
import { sourceAttribution } from './attribution';

describe('atribución de la fuente', () => {
  it('quita las etiquetas HTML, une los espacios y recorta', () => {
    expect(sourceAttribution({ attribution: '<a href="https://www.ign.es">© IGN</a>' })).toBe('© IGN');
    expect(sourceAttribution({ attribution: '  Natural Earth;\n  <b>Obra derivada</b>   de BDDAE  ' })).toBe('Natural Earth; Obra derivada de BDDAE');
    expect(sourceAttribution({ attribution: 'a < b y c > d' })).toBe('a d');
  });

  it('sin una cadena de atribución da una cadena vacía', () => {
    expect(sourceAttribution(undefined)).toBe('');
    expect(sourceAttribution(null)).toBe('');
    expect(sourceAttribution(7)).toBe('');
    expect(sourceAttribution('© IGN')).toBe('');
    expect(sourceAttribution({})).toBe('');
    expect(sourceAttribution({ attribution: 3 })).toBe('');
    expect(sourceAttribution({ attribution: '  <br/> ' })).toBe('');
  });
});
