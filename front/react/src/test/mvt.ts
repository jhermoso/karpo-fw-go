// Lector mínimo de teselas MVT para las pruebas (no cuenta para la cobertura): comprueba lo que escribe
// el codificador de scripts/build-pmtiles.mjs y lo que trae la tesela real (pmtiles-real.test.ts).
// Lee capas, entidades, propiedades (texto, números y booleanos) y geometría. Sólo para pruebas.

export type MvtValue = string | number | boolean;

export interface DecodedFeature {
  /** 1 punto, 2 línea, 3 polígono. */
  type: number;
  properties: Record<string, MvtValue>;
  /** Anillos (polígonos) o, para puntos, un único grupo con los puntos. */
  rings: [number, number][][];
}

export interface DecodedLayer {
  name: string;
  extent: number;
  version: number;
  features: DecodedFeature[];
}

interface Field {
  field: number;
  wire: number;
  value: number | Uint8Array;
}

function readVarint(bytes: Uint8Array, at: { i: number }): number {
  let result = 0;
  let shift = 0;
  for (;;) {
    const byte = bytes[at.i++]!;
    result += (byte & 0x7f) * 2 ** shift;
    if ((byte & 0x80) === 0) return result;
    shift += 7;
  }
}

function fields(bytes: Uint8Array): Field[] {
  const at = { i: 0 };
  const out: Field[] = [];
  while (at.i < bytes.length) {
    const key = readVarint(bytes, at);
    const field = Math.floor(key / 8);
    const wire = key & 7;
    if (wire === 0) out.push({ field, wire, value: readVarint(bytes, at) });
    else if (wire === 2) {
      const length = readVarint(bytes, at);
      out.push({ field, wire, value: bytes.slice(at.i, at.i + length) });
      at.i += length;
    } else if (wire === 1 || wire === 5) {
      const length = wire === 1 ? 8 : 4;
      out.push({ field, wire, value: bytes.slice(at.i, at.i + length) });
      at.i += length;
    } else throw new Error(`tipo de campo ${wire} no esperado`);
  }
  return out;
}

function packed(bytes: Uint8Array): number[] {
  const at = { i: 0 };
  const out: number[] = [];
  while (at.i < bytes.length) out.push(readVarint(bytes, at));
  return out;
}

const unzigzag = (n: number) => (n % 2 === 0 ? n / 2 : -(n + 1) / 2);

const utf8 = (bytes: Uint8Array) => new TextDecoder().decode(bytes);

/** Un `Value` de MVT: 1 string, 2 float, 3 double, 4 int64, 5 uint64, 6 sint64, 7 bool. */
export function decodeValue(bytes: Uint8Array): MvtValue {
  const [first] = fields(bytes);
  if (!first) throw new Error('valor MVT vacío');
  const raw = first.value;
  switch (first.field) {
    case 1:
      return utf8(raw as Uint8Array);
    case 2:
      return new DataView((raw as Uint8Array).buffer, (raw as Uint8Array).byteOffset, 4).getFloat32(0, true);
    case 3:
      return new DataView((raw as Uint8Array).buffer, (raw as Uint8Array).byteOffset, 8).getFloat64(0, true);
    case 4:
    case 5:
      return raw as number;
    case 6:
      return unzigzag(raw as number);
    case 7:
      return (raw as number) !== 0;
    default:
      throw new Error(`campo de valor MVT ${first.field} no esperado`);
  }
}

function decodeGeometry(commands: number[]): [number, number][][] {
  const rings: [number, number][][] = [];
  let x = 0;
  let y = 0;
  let i = 0;
  let ring: [number, number][] = [];
  while (i < commands.length) {
    const command = commands[i++]! & 7;
    const count = commands[i - 1]! >> 3;
    if (command === 7) {
      rings.push(ring);
      ring = [];
      continue;
    }
    for (let k = 0; k < count; k += 1) {
      x += unzigzag(commands[i++]!);
      y += unzigzag(commands[i++]!);
      ring.push([x, y]);
    }
  }
  // Puntos (y líneas): no hay ClosePath que cierre el grupo.
  if (ring.length > 0) rings.push(ring);
  return rings;
}

/** Las capas de una tesela MVT (sin comprimir). */
export function decodeTile(bytes: Uint8Array): DecodedLayer[] {
  return fields(bytes)
    .filter((f) => f.field === 3)
    .map((layerField) => {
      const parts = fields(layerField.value as Uint8Array);
      const keys = parts.filter((p) => p.field === 3).map((p) => utf8(p.value as Uint8Array));
      const values = parts.filter((p) => p.field === 4).map((p) => decodeValue(p.value as Uint8Array));
      const features = parts
        .filter((p) => p.field === 2)
        .map((featureField) => {
          const feature = fields(featureField.value as Uint8Array);
          const tagField = feature.find((f) => f.field === 2);
          const tags = tagField ? packed(tagField.value as Uint8Array) : [];
          const properties: Record<string, MvtValue> = {};
          for (let i = 0; i < tags.length; i += 2) properties[keys[tags[i]!]!] = values[tags[i + 1]!]!;
          const geometry = feature.find((f) => f.field === 4);
          return {
            type: (feature.find((f) => f.field === 3)?.value as number | undefined) ?? 0,
            properties,
            rings: geometry ? decodeGeometry(packed(geometry.value as Uint8Array)) : [],
          };
        });
      return {
        name: utf8(parts.find((p) => p.field === 1)!.value as Uint8Array),
        extent: (parts.find((p) => p.field === 5)?.value as number | undefined) ?? 4096,
        version: (parts.find((p) => p.field === 15)?.value as number | undefined) ?? 1,
        features,
      };
    });
}
