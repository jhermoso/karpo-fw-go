// España para la demostración: la escalera del mapa con las claves de la API de geografía (B-2): 19
// comunidades (ISO 3166-2, `ES-MD`), 49 provincias (INE de 2 cifras, `28`) y 10 islas (su NUTS 3,
// `ES532`, por excepción provisional), además de las 7 agrupaciones NUTS 1, que no entran en el mapa,
// y una muestra recortada de municipios de Madrid (28) y Barcelona (08) con su código INE y un código
// postal de cada uno (para el sembrador contra Go, que resuelve la delimitación por código postal y
// país). `nuts` guarda el código NUTS de cada comunidad, provincia o isla (dato, como en Go). Datos
// escritos a mano (los códigos, de `go run ./cmd/geokeys`); la muestra de municipios no es completa.
//
// Como en el mapa de Go, las islas cuelgan de su comunidad (no de su provincia, que no tiene clave)
// y Navarra sale `ES-NA` (el defecto conocido del backend; la clave ISO es `ES-NC`).
//
// `cell` es la posición de cada comunidad en el cartograma en rejilla de scripts/gen-geo.mjs
// (columna, fila, ancho y alto en celdas): geometría esquemática, no cartográfica.

/** @type {{ code: string, name: string }[]} */
export const SPAIN_NUTS1 = [
  { code: 'ES1', name: 'Noroeste' },
  { code: 'ES2', name: 'Noreste' },
  { code: 'ES3', name: 'Comunidad de Madrid' },
  { code: 'ES4', name: 'Centro' },
  { code: 'ES5', name: 'Este' },
  { code: 'ES6', name: 'Sur' },
  { code: 'ES7', name: 'Canarias' },
];

/**
 * Comunidades autónomas: `code` ISO 3166-2 (la clave del mapa) y `nuts` su NUTS 2.
 * @type {{ code: string, nuts: string, name: string, nuts1: string, cell: { x: number, y: number, w: number, h: number } }[]}
 */
export const SPAIN_REGIONS = [
  { code: 'ES-GA', nuts: 'ES11', name: 'Galicia', nuts1: 'ES1', cell: { x: 0, y: 0, w: 1, h: 2 } },
  { code: 'ES-AS', nuts: 'ES12', name: 'Principado de Asturias', nuts1: 'ES1', cell: { x: 1, y: 0, w: 1, h: 1 } },
  { code: 'ES-CB', nuts: 'ES13', name: 'Cantabria', nuts1: 'ES1', cell: { x: 2, y: 0, w: 1, h: 1 } },
  { code: 'ES-PV', nuts: 'ES21', name: 'País Vasco', nuts1: 'ES2', cell: { x: 3, y: 0, w: 1, h: 1 } },
  { code: 'ES-NA', nuts: 'ES22', name: 'Comunidad Foral de Navarra', nuts1: 'ES2', cell: { x: 4, y: 0, w: 1, h: 1 } },
  { code: 'ES-RI', nuts: 'ES23', name: 'La Rioja', nuts1: 'ES2', cell: { x: 4, y: 1, w: 1, h: 1 } },
  { code: 'ES-AR', nuts: 'ES24', name: 'Aragón', nuts1: 'ES2', cell: { x: 5, y: 0, w: 1, h: 2 } },
  { code: 'ES-MD', nuts: 'ES30', name: 'Comunidad de Madrid', nuts1: 'ES3', cell: { x: 3, y: 3, w: 1, h: 1 } },
  { code: 'ES-CL', nuts: 'ES41', name: 'Castilla y León', nuts1: 'ES4', cell: { x: 1, y: 1, w: 3, h: 2 } },
  { code: 'ES-CM', nuts: 'ES42', name: 'Castilla-La Mancha', nuts1: 'ES4', cell: { x: 4, y: 2, w: 2, h: 2 } },
  { code: 'ES-EX', nuts: 'ES43', name: 'Extremadura', nuts1: 'ES4', cell: { x: 1, y: 3, w: 2, h: 2 } },
  { code: 'ES-CT', nuts: 'ES51', name: 'Cataluña', nuts1: 'ES5', cell: { x: 6, y: 0, w: 2, h: 2 } },
  { code: 'ES-VC', nuts: 'ES52', name: 'Comunitat Valenciana', nuts1: 'ES5', cell: { x: 6, y: 2, w: 2, h: 2 } },
  { code: 'ES-IB', nuts: 'ES53', name: 'Illes Balears', nuts1: 'ES5', cell: { x: 8, y: 1, w: 1, h: 2 } },
  { code: 'ES-AN', nuts: 'ES61', name: 'Andalucía', nuts1: 'ES6', cell: { x: 1, y: 5, w: 5, h: 1 } },
  { code: 'ES-MC', nuts: 'ES62', name: 'Región de Murcia', nuts1: 'ES6', cell: { x: 6, y: 4, w: 1, h: 1 } },
  { code: 'ES-CE', nuts: 'ES63', name: 'Ciudad de Ceuta', nuts1: 'ES6', cell: { x: 1, y: 6, w: 1, h: 1 } },
  { code: 'ES-ML', nuts: 'ES64', name: 'Ciudad de Melilla', nuts1: 'ES6', cell: { x: 3, y: 6, w: 1, h: 1 } },
  { code: 'ES-CN', nuts: 'ES70', name: 'Canarias', nuts1: 'ES7', cell: { x: 0, y: 7, w: 4, h: 1 } },
];

/**
 * Provincias e islas (el nivel 3 del mapa): la provincia con su INE de 2 cifras como `code`, la isla con su
 * NUTS 3 (excepción provisional, D-c); `region` es la comunidad (ISO) de la que cuelgan en el mapa e `ine`, el
 * código de la provincia a la que pertenece la isla (dato).
 * @type {{ code: string, nuts: string, name: string, region: string, kind: 'province' | 'island', ine?: string }[]}
 */
export const SPAIN_LEVEL3 = [
  { code: '15', nuts: 'ES111', name: 'A Coruña', region: 'ES-GA', kind: 'province' },
  { code: '27', nuts: 'ES112', name: 'Lugo', region: 'ES-GA', kind: 'province' },
  { code: '32', nuts: 'ES113', name: 'Ourense', region: 'ES-GA', kind: 'province' },
  { code: '36', nuts: 'ES114', name: 'Pontevedra', region: 'ES-GA', kind: 'province' },
  { code: '33', nuts: 'ES120', name: 'Asturias', region: 'ES-AS', kind: 'province' },
  { code: '39', nuts: 'ES130', name: 'Cantabria', region: 'ES-CB', kind: 'province' },
  { code: '01', nuts: 'ES211', name: 'Araba/Álava', region: 'ES-PV', kind: 'province' },
  { code: '20', nuts: 'ES212', name: 'Gipuzkoa', region: 'ES-PV', kind: 'province' },
  { code: '48', nuts: 'ES213', name: 'Bizkaia', region: 'ES-PV', kind: 'province' },
  { code: '31', nuts: 'ES220', name: 'Navarra', region: 'ES-NA', kind: 'province' },
  { code: '26', nuts: 'ES230', name: 'La Rioja', region: 'ES-RI', kind: 'province' },
  { code: '22', nuts: 'ES241', name: 'Huesca', region: 'ES-AR', kind: 'province' },
  { code: '44', nuts: 'ES242', name: 'Teruel', region: 'ES-AR', kind: 'province' },
  { code: '50', nuts: 'ES243', name: 'Zaragoza', region: 'ES-AR', kind: 'province' },
  { code: '28', nuts: 'ES300', name: 'Madrid', region: 'ES-MD', kind: 'province' },
  { code: '05', nuts: 'ES411', name: 'Ávila', region: 'ES-CL', kind: 'province' },
  { code: '09', nuts: 'ES412', name: 'Burgos', region: 'ES-CL', kind: 'province' },
  { code: '24', nuts: 'ES413', name: 'León', region: 'ES-CL', kind: 'province' },
  { code: '34', nuts: 'ES414', name: 'Palencia', region: 'ES-CL', kind: 'province' },
  { code: '37', nuts: 'ES415', name: 'Salamanca', region: 'ES-CL', kind: 'province' },
  { code: '40', nuts: 'ES416', name: 'Segovia', region: 'ES-CL', kind: 'province' },
  { code: '42', nuts: 'ES417', name: 'Soria', region: 'ES-CL', kind: 'province' },
  { code: '47', nuts: 'ES418', name: 'Valladolid', region: 'ES-CL', kind: 'province' },
  { code: '49', nuts: 'ES419', name: 'Zamora', region: 'ES-CL', kind: 'province' },
  { code: '02', nuts: 'ES421', name: 'Albacete', region: 'ES-CM', kind: 'province' },
  { code: '13', nuts: 'ES422', name: 'Ciudad Real', region: 'ES-CM', kind: 'province' },
  { code: '16', nuts: 'ES423', name: 'Cuenca', region: 'ES-CM', kind: 'province' },
  { code: '19', nuts: 'ES424', name: 'Guadalajara', region: 'ES-CM', kind: 'province' },
  { code: '45', nuts: 'ES425', name: 'Toledo', region: 'ES-CM', kind: 'province' },
  { code: '06', nuts: 'ES431', name: 'Badajoz', region: 'ES-EX', kind: 'province' },
  { code: '10', nuts: 'ES432', name: 'Cáceres', region: 'ES-EX', kind: 'province' },
  { code: '08', nuts: 'ES511', name: 'Barcelona', region: 'ES-CT', kind: 'province' },
  { code: '17', nuts: 'ES512', name: 'Girona', region: 'ES-CT', kind: 'province' },
  { code: '25', nuts: 'ES513', name: 'Lleida', region: 'ES-CT', kind: 'province' },
  { code: '43', nuts: 'ES514', name: 'Tarragona', region: 'ES-CT', kind: 'province' },
  { code: '03', nuts: 'ES521', name: 'Alicante/Alacant', region: 'ES-VC', kind: 'province' },
  { code: '12', nuts: 'ES522', name: 'Castellón/Castelló', region: 'ES-VC', kind: 'province' },
  { code: '46', nuts: 'ES523', name: 'Valencia/València', region: 'ES-VC', kind: 'province' },
  { code: 'ES531', nuts: 'ES531', name: 'Eivissa y Formentera', region: 'ES-IB', kind: 'island', ine: '07' },
  { code: 'ES532', nuts: 'ES532', name: 'Mallorca', region: 'ES-IB', kind: 'island', ine: '07' },
  { code: 'ES533', nuts: 'ES533', name: 'Menorca', region: 'ES-IB', kind: 'island', ine: '07' },
  { code: '04', nuts: 'ES611', name: 'Almería', region: 'ES-AN', kind: 'province' },
  { code: '11', nuts: 'ES612', name: 'Cádiz', region: 'ES-AN', kind: 'province' },
  { code: '14', nuts: 'ES613', name: 'Córdoba', region: 'ES-AN', kind: 'province' },
  { code: '18', nuts: 'ES614', name: 'Granada', region: 'ES-AN', kind: 'province' },
  { code: '21', nuts: 'ES615', name: 'Huelva', region: 'ES-AN', kind: 'province' },
  { code: '23', nuts: 'ES616', name: 'Jaén', region: 'ES-AN', kind: 'province' },
  { code: '29', nuts: 'ES617', name: 'Málaga', region: 'ES-AN', kind: 'province' },
  { code: '41', nuts: 'ES618', name: 'Sevilla', region: 'ES-AN', kind: 'province' },
  { code: '30', nuts: 'ES620', name: 'Murcia', region: 'ES-MC', kind: 'province' },
  { code: '51', nuts: 'ES630', name: 'Ceuta', region: 'ES-CE', kind: 'province' },
  { code: '52', nuts: 'ES640', name: 'Melilla', region: 'ES-ML', kind: 'province' },
  { code: 'ES703', nuts: 'ES703', name: 'El Hierro', region: 'ES-CN', kind: 'island', ine: '38' },
  { code: 'ES704', nuts: 'ES704', name: 'Fuerteventura', region: 'ES-CN', kind: 'island', ine: '35' },
  { code: 'ES705', nuts: 'ES705', name: 'Gran Canaria', region: 'ES-CN', kind: 'island', ine: '35' },
  { code: 'ES706', nuts: 'ES706', name: 'La Gomera', region: 'ES-CN', kind: 'island', ine: '38' },
  { code: 'ES707', nuts: 'ES707', name: 'La Palma', region: 'ES-CN', kind: 'island', ine: '38' },
  { code: 'ES708', nuts: 'ES708', name: 'Lanzarote', region: 'ES-CN', kind: 'island', ine: '35' },
  { code: 'ES709', nuts: 'ES709', name: 'Tenerife', region: 'ES-CN', kind: 'island', ine: '38' },
];

/**
 * Muestra de municipios por provincia (su código INE de 2 cifras): código INE (5 cifras, igual al
 * `lauCode` y a la clave del mapa), nombre y un código postal del municipio.
 * @type {Record<string, { ine: string, name: string, postalCode: string }[]>}
 */
export const MUNICIPALITIES = {
  '28': [
    { ine: '28079', name: 'Madrid', postalCode: '28001' },
    { ine: '28005', name: 'Alcalá de Henares', postalCode: '28801' },
    { ine: '28006', name: 'Alcobendas', postalCode: '28100' },
    { ine: '28007', name: 'Alcorcón', postalCode: '28920' },
    { ine: '28058', name: 'Fuenlabrada', postalCode: '28940' },
    { ine: '28065', name: 'Getafe', postalCode: '28901' },
    { ine: '28074', name: 'Leganés', postalCode: '28910' },
    { ine: '28080', name: 'Majadahonda', postalCode: '28220' },
    { ine: '28092', name: 'Móstoles', postalCode: '28930' },
    { ine: '28106', name: 'Parla', postalCode: '28980' },
    { ine: '28115', name: 'Pozuelo de Alarcón', postalCode: '28223' },
    { ine: '28123', name: 'Rivas-Vaciamadrid', postalCode: '28521' },
    { ine: '28127', name: 'Las Rozas de Madrid', postalCode: '28230' },
    { ine: '28148', name: 'Torrejón de Ardoz', postalCode: '28850' },
  ],
  '08': [
    { ine: '08019', name: 'Barcelona', postalCode: '08001' },
    { ine: '08015', name: 'Badalona', postalCode: '08911' },
    { ine: '08066', name: 'Castelldefels', postalCode: '08860' },
    { ine: '08073', name: 'Cornellà de Llobregat', postalCode: '08940' },
    { ine: '08096', name: 'Granollers', postalCode: '08400' },
    { ine: '08101', name: "L'Hospitalet de Llobregat", postalCode: '08901' },
    { ine: '08113', name: 'Manresa', postalCode: '08240' },
    { ine: '08121', name: 'Mataró', postalCode: '08301' },
    { ine: '08169', name: 'El Prat de Llobregat', postalCode: '08820' },
    { ine: '08184', name: 'Rubí', postalCode: '08191' },
    { ine: '08187', name: 'Sabadell', postalCode: '08201' },
    { ine: '08205', name: 'Sant Cugat del Vallès', postalCode: '08172' },
    { ine: '08245', name: 'Santa Coloma de Gramenet', postalCode: '08921' },
    { ine: '08279', name: 'Terrassa', postalCode: '08221' },
  ],
};

/**
 * Nombres cortos para los rótulos del mapa (M-3), por código de delimitación: cuando el nombre completo no
 * cabe en su tesela se escribe éste (y el completo queda en `title` y en la tabla). Las que no figuran aquí
 * usan su código si tampoco cabe el nombre. Datos escritos a mano, como el resto de la demo.
 * @type {Record<string, string>}
 */
export const SHORT_NAMES = {
  // Comunidades (ISO 3166-2).
  'ES-AS': 'Asturias',
  'ES-NA': 'Navarra',
  'ES-MD': 'Madrid',
  'ES-CL': 'Cast. y León',
  'ES-CM': 'C.-La Mancha',
  'ES-VC': 'C. Valenciana',
  'ES-IB': 'Baleares',
  'ES-MC': 'Murcia',
  'ES-CE': 'Ceuta',
  'ES-ML': 'Melilla',
  // Provincias (INE) e islas (NUTS 3).
  '01': 'Álava',
  '03': 'Alicante',
  '12': 'Castellón',
  '46': 'Valencia',
  ES531: 'Eivissa',
  // Municipios de la muestra (código INE).
  '28005': 'Alcalá',
  '28115': 'Pozuelo',
  '28123': 'Rivas',
  '28127': 'Las Rozas',
  '28148': 'Torrejón',
  '08073': 'Cornellà',
  '08101': "L'Hospitalet",
  '08169': 'El Prat',
  '08205': 'Sant Cugat',
  '08245': 'Santa Coloma',
};
