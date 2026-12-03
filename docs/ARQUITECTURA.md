# Arquitectura de Karpo.Fw.Go

Este documento explica cómo se han traducido a Go los patrones tácticos y estratégicos de DDD del
framework C# (`Paranoia.Karpo.Fw.*`), y cómo se consigue una persistencia **agnóstica de la
tecnología**, con **especificaciones ejecutadas en la base de datos** y **cambio de base de datos
en caliente**.

---

## 1. Principios de traducción C# → Go

Go no tiene clases abstractas, herencia ni métodos virtuales. La regla aplicada en todo el
framework es:

| En C# | En Go | Ejemplo |
|---|---|---|
| `interface IX` (contrato) | interfaz pequeña | `domain.Repository`, `spec.Specification` |
| `abstract class` con estado | struct **embebible** | `domain.BaseAggregateRoot` |
| `abstract` + métodos `*Internal` (template method) | **composición**: tipo genérico + estrategia inyectada | `sqlrepo.Repository` + `Mapping` + `Dialect` |
| `virtual` / hooks | funciones o interfaces inyectadas | `Mapping.Hydrate`, `CustomSQL` |
| restricciones `where T : ...` | restricciones de tipos genéricos | `ID domain.Identifier`, `T domain.AggregateRoot[ID]` |
| algoritmos genéricos | **funciones libres genéricas** | `spec.And`, `orchestration.Execute`, `domain.SameIdentity` |
| excepciones | errores tipados que envuelven centinelas | `domain.NotFound`, `errors.Is(err, domain.ErrConflict)` |
| `Expression<Func<T,bool>>` | **árbol de expresión** propio (datos) | `spec.Expr` |
| MediatR / decoradores de handlers | handlers tipados + middleware genérico | `application.Chain`, `pipeline.Transactional`, `pipeline.Idempotent` |

> **Trampa del embebido**: una struct embebida nunca ve los métodos de la struct que la contiene
> (no hay despacho dinámico). Por eso ninguna "clase base" del framework llama a hooks
> sobrescribibles: el comportamiento variable se inyecta.

### Correspondencia de piezas

| C# (`Fw.Domain.Contracts` / `Fw.Application*`) | Go |
|---|---|
| `IBaseIdentifier<T>`, `ILongIdentifier<T>`, `ICommonBackedIdentifier` | `domain.Identifier`, `domain.UUID`, `domain.LongID`, `domain.UUIDBacked`, `domain.LongBacked` |
| `Entity<TEntity,TId>` | `domain.BaseEntity[ID]` + `domain.SameIdentity` |
| `BusinessEntity` y sus «adjetivos» | composición de `pkg/domain/traits` (ver `RASGOS-TRANSVERSALES.md`) |
| `AuthorizationContext`, `IAuthorizationContextResolver`, `RequirePermission`, `IOrganizationScopeProvider` | `authz.Context`, `authz.Resolver`, `pipeline.RequirePermission`, `authz.ScopeSpec`/`RequireWrite` (ver `AUTORIZACION.md`) |
| `OutboxEvent` + `OutboxBackgroundService` (eventos de dominio relanzados en proceso) | `outbox` para dominio; `messaging` + `InboxStore` para eventos de integración (ver `EVENTOS-INTEGRACION.md`) |
| `IDatabaseSchemaManager` + migraciones EF | `application.SchemaMigrator` + `sqlrepo.Migrator` (ver `ESQUEMA-MIGRACIONES.md`) |
| `AuditLogEntry` + auditoría de `EfUnitOfWork` | `application.AuditLog`, escrito por `orchestration.WithAuditLog` |
| `EntityRootAggregate`, `IHasDomainEvents` | `domain.AggregateRoot[ID]` (sellada) + `domain.BaseAggregateRoot[ID]` |
| `ValueObject<T>` | structs comparables con constructor validador (`value_object.go`) |
| `IDomainEvent`, `DomainEvent<,>` | `domain.Event` + `domain.EventMeta` embebible |
| `IFactory<...>` | `domain.Factory[T,P]` / `FactoryFunc` |
| `ISpecification<T>`, `IPagedSpecification`, `IOrderBySpecification` | `spec.Specification[T]`, `domain.PageRequest[T]`, `spec.Order[T]` |
| `IRepository`, `IReadRepository`, `IWriteRepository` | `domain.Repository`, `ReadRepository`, `WriteRepository` |
| `IUnitOfWork` + `ITransactionScope` | `domain.UnitOfWork` (`Do(ctx, fn)`) |
| `IValidationResult`, `IError`, excepciones de dominio | `domain.Validation`, `ValidationError`, `RuleViolationError`, centinelas |
| `IClock` | `domain.Clock` + `domain.SetClock` |
| `ICommandHandler`, `IQueryHandler` | `application.Handler[In,Out]` (`CommandHandler`, `QueryHandler`) |
| `IdempotencyCommandHandlerDecorator`, `IIdempotencyStore` | `pipeline.Idempotent`, `application.IdempotencyStore` |
| `OrchestratorService` | `orchestration.Orchestrator` + `orchestration.Execute` |
| `OutboxEvent` | `application.OutboxStore` (contrato), `outbox.Recorder`, `outbox.Relay` |
| `IBoundedContext` | `application.Module` (contrato) + `hosting.Host` |
| `IDtoMapper` | `application.Mapper`, `domain.MapPage` |

---

## 2. Patrones tácticos

### Identidad tipada
```go
type PartyID struct{ domain.UUID }   // no se puede pasar un OrderID donde se espera un PartyID
```
`domain.NewUUID()` genera UUID v7 **monótonos** dentro del proceso: índices B-tree compactos y
orden de creación estable (el outbox lo aprovecha).

### Agregados
`domain.AggregateRoot[ID]` está **sellada**: solo la cumplen los tipos que embeben
`BaseAggregateRoot`. Así todo agregado tiene:
- versión persistida (`Version()`, 0 = nuevo) para **concurrencia optimista**;
- buffer de eventos (`Raise`, `PendingEvents`, `ClearEvents`), con metadatos que ya incluyen
  el agregado y la versión (`NewEventMeta`).

Los agregados exponen un constructor de creación (valida, emite eventos) y uno de
**reconstitución** (`Reconstitute`, valida, sin eventos) que usa la infraestructura. No hace
falta ningún setter público.

### Errores
Los errores se clasifican con centinelas (`ErrNotFound`, `ErrConflict`, `ErrValidation`,
`ErrRuleViolation`, `ErrUnsupported`...). La capa de distribución los traduce a HTTP con
`errors.Is/As` (404, 409, 400 con errores por campo, 422...), **nunca leyendo el texto del mensaje**.

---

## 3. Especificaciones ejecutadas en la base de datos

### El problema
Un predicado `func(T) bool` solo se puede evaluar en memoria: para obtener 50 registros habría
que traer el millón. El C# lo resolvía con `Expression<Func<T,bool>>`, que EF traduce a SQL.

### La solución: un árbol de expresión propio
Cada especificación tiene **dos caras que se construyen juntas y nunca divergen**:

```go
var (
	PartyName   = spec.Text[*Party]("legal_name", (*Party).LegalName)
	PartyActive = spec.Comparable[*Party, bool]("active", (*Party).Active)
	Contacts    = spec.Collection[*Party, Contact]("contacts", (*Party).Contacts)
)

s := PartyActive.Eq(true).And(
	PartyName.ContainsFold("acme"),
	Contacts.Any(ContactKind.Eq(Email)),
)
s.IsSatisfiedBy(p) // evaluación en memoria (reglas de dominio, adaptador memory)
s.Expr()           // árbol traducible: AND(active = true, LOWER(name) LIKE ..., EXISTS(...))
```

- Los campos son **tipados** (`Text`, `Ordered`, `Comparable`, `Time`, `Optional`,
  `Collection`): no se puede comparar un `int64` con un `string` ni ordenar por un campo que no
  es ordenable. Los valores con orden propio usan `OrderedBy` con su función de comparación: un
  decimal es `spec.OrderedBy[T, vocab.Decimal](nombre, accesor, vocab.CompareDecimal)`, y en SQL
  se compara y se ordena por valor si su columna es `{dec:p,s}` y está en `Mapping.Decimals`
  (ver §4, «Decimales»).
- Los nombres de campo son **lógicos**; cada adaptador los mapea a columnas.
- Los nodos son un conjunto cerrado: `Compare`, `AndExpr`, `OrExpr`, `NotExpr`, `Const`,
  `AnyExpr` (colecciones hijas → `EXISTS`) y `CustomExpr`.

### Especificaciones de negocio a medida (`spec.Custom`)
Una regla que no se puede expresar con los nodos estándar se declara con nombre, su semántica en
memoria y sus argumentos, y **cada base de datos implementa su traducción**:

```go
// dominio
func MinContacts(n int) spec.Spec[*Party] {
	return spec.Custom("parties.min_contacts", func(p *Party) bool { return len(p.contacts) >= n }, int64(n))
}

// infraestructura (una vez, válida para todos los dialectos SQL)
Custom: map[string]sqlrepo.CustomSQL{
	"parties.min_contacts": func(b *sqlrepo.Builder, args []any) (string, error) {
		id, _ := b.Column("id"); n, _ := b.Arg(args[0])
		return fmt.Sprintf("(SELECT COUNT(*) FROM party_contacts pc WHERE pc.party_id = %s) >= %s", id, n), nil
	},
},
```

**Garantía**: si un adaptador no sabe traducir una expresión (un campo sin mapear o una custom
sin traducción), devuelve `domain.ErrUnsupported`. **Nunca** recurre a cargar datos y filtrar
en memoria.

### Cómo se comprueba
`pkg/testing/repotest` es la batería de conformidad del contrato. Su test central ejecuta 47
especificaciones (todos los operadores, colecciones, custom, combinaciones, negaciones,
escapes de `%` y `_`...) y exige que el resultado de la base de datos sea **idéntico** al de
`IsSatisfiedBy` en memoria. Además, `explain_test.go` fija el SQL generado para cada dialecto
(`Repository.Explain` permite ver el SQL de cualquier consulta).

---

## 4. Persistencia agnóstica

```
                 domain.Repository[ID,T]  (contrato, capa de dominio)
                          ▲
        ┌─────────────────┼──────────────────────┐
  memory.Repository   sqlrepo.Repository     (futuros: documentos, APIs...)
                          │  Mapping (1 por agregado, sirve para todos los motores)
                          │  Dialect
      ┌────────┬──────────┼───────────┬─────────┐
    sqlite  postgres  sqlserver    oracle     mysql      (un paquete por motor)
```

- **Contrato en el dominio** (`domain.Repository`): `Get`, `Find`, `FindPage`, `Count`,
  `Exists`, `Save` (inserta si versión 0, actualiza con concurrencia optimista), `Delete`.
- **`sqlrepo`** implementa el contrato una sola vez sobre `database/sql`. Todo lo específico de
  cada motor está en `Dialect`: marcadores (`?`, `$1`, `@p1`, `:1`), comillas, paginación
  (`LIMIT/OFFSET` u `OFFSET/FETCH`), booleanos (`BOOLEAN`, `BIT`, `NUMBER(1)`), UUID (`UUID`,
  `UNIQUEIDENTIFIER` con su orden de bytes mixto, `RAW(16)` con orden RFC u orden .NET para
  compartir tablas con los servicios C#, `CHAR(36)`), escape de `LIKE`, límite de listas `IN`
  (Oracle: 1000) y detección de claves duplicadas.
- **Los dialectos no importan drivers**: el driver lo elige el punto de composición. `archtest`
  lo verifica.
- **`Mapping`** vive en la infraestructura de cada contexto delimitado: columnas, campos lógicos,
  tablas hijas (guardadas con estrategia *replace* y cargadas por lotes, sin N+1),
  `Dehydrate`/`Hydrate` y traducciones custom.
- **Unidad de trabajo**: `db.Do(ctx, fn)` abre una transacción ligada al `ctx`; repositorios y
  outbox la comparten. Si falla, también se deshace la versión en memoria del agregado.

### Diferencias semánticas entre motores (a tener en cuenta)
| Aspecto | Comportamiento |
|---|---|
| `Contains/StartsWith/EndsWith/Eq` sobre texto | siguen la **collation** del motor (SQL Server y MySQL no distinguen mayúsculas por defecto; SQLite tampoco en `LIKE`). Para no distinguir mayúsculas en todos los motores usa `EqualFold`/`ContainsFold` |
| Espacios finales | SQL Server y MySQL los ignoran en `=` |
| Cadena vacía | Oracle la trata como `NULL` |
| Orden de `UNIQUEIDENTIFIER` | SQL Server ordena los GUID por grupos de bytes (los 6 últimos primero): `ORDER BY id` no es cronológico con UUID v7. Los mapeos que necesitan un orden estable lo imponen en Go (Parties ordena sus hijos al hidratar) |
| Orden de textos | depende de la collation; el desempate siempre es por identidad |

### Decimales (D-94)
Un `vocab.Decimal` se guarda en una columna `{dec:p,s}` del DDL portable (1 ≤ p ≤ 28, lo que
cabe en el `decimal` de C#; 0 ≤ s ≤ p) y nunca pasa por `float64`:

| Motor | Columna | Escritura y comparación | Lectura (lo que entrega el driver) |
|---|---|---|---|
| PostgreSQL | `NUMERIC(p,s)` | texto; PostgreSQL deduce `NUMERIC` por la columna | `string` (pgx) |
| SQL Server | `DECIMAL(p,s)` | `CAST(@p AS DECIMAL(p',s'))`, a la medida del valor | `[]byte` (go-mssqldb) |
| MySQL | `DECIMAL(p,s)` | `CAST(? AS DECIMAL(p',s'))`: sin él, MySQL compara texto y decimal como `double` | `[]byte` |
| Oracle | `NUMBER(p,s)` | `TO_NUMBER(:n, '99D9', 'NLS_NUMERIC_CHARACTERS=''.,''')`: no depende de la coma decimal de la sesión | `string` con punto (go-ora decodifica el NUMBER binario) |
| SQLite | `TEXT` | texto; se compara y ordena por una clave de orden numérico | `string` |

- **Declaración**: las columnas decimales se declaran con su precisión y su escala en
  `Mapping.Decimals` (y `Child.Decimals`): `Decimals: map[string]sqlrepo.DecimalColumn{"amount":
  sqlrepo.Dec(18, 2)}`.
- **Escritura** (`Repository.Save`): una columna declarada sólo admite `vocab.Decimal`,
  `*vocab.Decimal` o nil; un texto o un `float64` es `domain.ErrUnsupported` (un texto llegaría a
  Oracle con una conversión implícita que depende de `NLS_NUMERIC_CHARACTERS`). Un valor con más
  decimales que s o más cifras enteras que p-s es `sqlrepo.ErrDecimalDoesNotFit` en los cinco
  motores: nunca se redondea (PostgreSQL, SQL Server, Oracle y MySQL redondearían en silencio y
  SQLite lo guardaría tal cual). No es `domain.ErrValidation`: cada dominio valida la escala de sus
  valores, así que un valor que no cabe es un fallo del programa y sale como error interno (500,
  sin detalle), no como un 400 que enseñaría la tabla y la columna. Un `vocab.Decimal` en una columna no declarada es `domain.ErrUnsupported`:
  a una columna de texto se le pasa su texto. El valor se enlaza como texto con punto
  (`Decimal.String()`) y se convierte en SQL como dice la tabla.
- **Lectura**: `Row.Decimal` / `Row.NullDecimal` aceptan texto, bytes y enteros, y rechazan
  `float64`, que ya habría perdido cifras.
- **Consulta**: sobre una columna declarada, `Eq`, `Ne`, `Gt`, `Ge`, `Lt`, `Le`, `In`, `NotIn` y
  la ordenación son numéricos en los cinco motores. Un valor con más decimales que la columna se
  reescribe, de forma exacta, sobre su escala: con f el valor redondeado hacia abajo a s
  decimales, `> x` y `>= x` son `> f`, `< x` y `<= x` son `<= f`, `= x` no coincide con nada y
  `<> x` es `IS NOT NULL`; así ningún motor redondea ni desborda (SQL Server, más allá de 38
  cifras). Un `*vocab.Decimal` nil en `Eq`/`Ne` es `IS NULL`/`IS NOT NULL`. Son
  `domain.ErrUnsupported`: comparar un decimal con una columna no declarada, una columna decimal
  con algo que no es un decimal, un nil en un operador de orden o en `In`, un operador de texto,
  y un valor con más de 38 cifras (tras la reescritura) o más de 30 decimales.
- **Lo que no conoce el tipo de la columna**: `DB.Insert`, `DB.Update`, `DB.Delete`,
  `DB.InsertMany` y `Builder.Arg` (y por tanto `CustomSQL`) convierten un `vocab.Decimal` con la
  expresión del motor (son para columnas `{dec}`), pero no comprueban que quepa ni reescriben la
  comparación; en SQLite, el `where` de `DB.Update`/`DB.Delete`, el `orderBy` de `DB.Select` y el
  SQL de `CustomSQL` comparan y ordenan el texto, no el número.
- **SQLite**: su `NUMERIC` convierte a coma flotante, así que `{dec}` es `TEXT`, y el orden del
  texto no es el numérico (`"10" < "9"`). La columna y el valor se convierten en una clave de texto
  cuyo orden sí lo es, exacta con cualquier número de cifras (`pkg/persistence/sqlrepo/sqlite/decimal.go`):
  la de la columna la calcula SQLite y la del valor, Go. No usa extensiones ni funciones
  registradas en el driver; a cambio, la comparación no aprovecha índices sobre la columna.
- **Pruebas**: `sqlconformance.RunDecimals` (ida y vuelta con 28 cifras, negativos, escala
  completa, cero y NULL; comparaciones y orden iguales a los del repositorio en memoria en los
  casos en que el texto o el `double` fallan, también con 30 decimales frente a una columna de 20
  cifras enteras; rechazo de lo que no cabe; Oracle con coma decimal en la sesión; paso de texto a
  decimal, con sus fallos).

### Añadir otra tecnología
1. Si es SQL: implementar `sqlrepo.Dialect` en un paquete nuevo y pasar
   `sqlconformance.Run(t, db)`.
2. Si no lo es (p. ej. documentos): implementar `domain.Repository` traduciendo `spec.Expr` a su
   lenguaje de consulta y pasar `repotest.Run`. El árbol es un conjunto cerrado de nodos, así que
   el traductor es un `switch` finito.

---

## 5. Cambio de base de datos en caliente (`pkg/persistence/hotswap`)

```go
sw := hotswap.New(sqlserverDB)                                   // backend inicial
parties := hotswap.Repository(sw, infrastructure.RepositoryFactory) // domain.Repository estable
outbox  := hotswap.Outbox(sw, infrastructure.OutboxFactory)
svc     := application.NewService(parties, sw /* UnitOfWork */, ...)

// ... en caliente:
err := sw.Swap(ctx, postgresDB)
```

Garantías (cubiertas por tests):
- cada operación **arrienda** el backend actual mientras dura;
- una unidad de trabajo **fija** su backend en el `ctx`: todas sus operaciones van a la misma
  base de datos aunque entre medias se haga un `Swap`;
- `Swap` redirige inmediatamente las operaciones nuevas, **espera** a que terminen las que usan
  el backend anterior y después lo **cierra**. Si vence el `ctx`, el redireccionamiento se
  mantiene y el cierre se hace al drenar;
- los adaptadores se construyen perezosamente por backend (`Bind`), así que se puede cambiar
  **de tecnología** (memoria → SQLite → SQL Server → PostgreSQL...), no solo de servidor;
- tráfico concurrente con 20 cambios seguidos: cero fallos.

**Fuera de alcance**: mover los datos. `Swap` cambia conexiones de forma atómica y segura; la
replicación, la doble escritura o la carga previa del destino son operativas (herramientas del
motor, CDC, o un proceso de backfill antes del `Swap`).

---

## 6. Capa de aplicación

El contrato de mantenimiento que leen los motores de rejilla (`/api/v1/<entidad>`) tiene una
parte común, el filtro `ids`: [CONTRATO-MANTENIMIENTO.md](CONTRATO-MANTENIMIENTO.md).

### Contratos e implementaciones separados
Igual que en Karpo C# (`Fw.Domain.Contracts`, `Fw.Application.Contracts`), los contratos viven
separados de las implementaciones, pero en Go la unidad de dependencia es el **paquete**
(importar un paquete no arrastra nada más), así que la separación se hace por paquetes y la
garantiza `archtest`:

| Contratos (solo stdlib + otros contratos) | Implementaciones |
|---|---|
| `pkg/domain`, `pkg/domain/spec` — tácticos + bloques puros | adaptadores en `pkg/persistence/...` |
| `pkg/application` — handlers, middleware, puertos, módulos | `pipeline`, `orchestration`, `outbox`, `hosting` |
| `pkg/log`, `pkg/cache`, `pkg/time` | `log/vanilla`, `cache/memory`, `time/real`, `time/fake` |

"Contrato" no significa "solo interfaces": igual que `Fw.Domain.Contracts` contiene `Entity`,
`ValueObject` o `Specification`, los paquetes de contratos incluyen los bloques puros que las
interfaces necesitan (la interfaz sellada `AggregateRoot` exige a `BaseAggregateRoot` en su
mismo paquete). Lo que nunca contienen es E/S, dependencias de terceros ni implementaciones con
comportamiento propio.

Si más adelante hace falta versionar los contratos a otro ritmo (p. ej. ErpKernel o el generador
en otros repositorios), estos paquetes se pueden promover a un módulo Go `contracts` sin cambiar
su código.

- **Handlers tipados** (`Handler[In,Out]`) y **middleware genérico** (`Chain`): `Validating`,
  `Transactional`, `RetryOnConflict`, `Idempotent`, `Logging`. Sin mediador por reflexión: el
  compilador comprueba cada par comando → resultado.
- **Orchestrator**: carga el agregado **dentro** de la transacción, ejecuta el comportamiento,
  guarda con concurrencia optimista y registra los eventos **en la misma transacción**
  (outbox). `orchestration.Execute` devuelve un resultado tipado.
- **Outbox + Relay**: entrega *at-least-once* con reintentos, `correlation_id` y `causation_id`.
  Los eventos se deserializan con `events.Registry` y se suscriben con tipo
  (`events.Subscribe[E]`).
- **Módulos** (`Module`, `Host`): equivalen a `IBoundedContext`; declaran dependencias
  (`Fw ← ErpKernel ← ErpDetail ← ...`), se ordenan y detectan ciclos.
- **Servidor MCP de herramientas** (`pkg/distribution/mcp`, `pkg/distribution/jwksauth`): un adaptador
  de entrada más, que ejecuta en memoria las rutas REST; ver [MCP.md](MCP.md).

### Hoy es el de la empresa
Una fecha de negocio que no llega en la petición es la de hoy **en la zona horaria de la
empresa**, no en UTC: a las 22:30 UTC del 14 de octubre ya es día 15 en Madrid, y un pedido sin
fecha de una empresa de Madrid es del 15. La zona es, en este orden (D-133): la que la empresa
guarda en su perfil de Parties (`internal_organization_profile.time_zone`, docs/PARTIES.md §25);
si no, la principal del país de su identidad fiscal en Geography; si no, UTC.

- **Un solo puerto**, `application.CompanyToday` (`DateOf(ctx, empresa, instante) (vocab.Date,
  error)`, en `pkg/application/today.go`): la fecha de un instante en la zona de la empresa. «Hoy»
  es la del reloj del dominio (`application.TodayOf`, `OrToday`); la de un instante cualquiera,
  `application.DateOf`. Cada contexto lo recibe con su opción `WithToday(...)`; sin ella (pruebas,
  un contexto compuesto suelto, nil) es UTC.
- **En el anfitrión**, `host.CompanyZones` lo implementa una vez para todos (el mismo objeto que
  da la zona a Facturación): lee la zona guardada en cada llamada, sin caché, y sólo si no hay
  pregunta a Parties por el país de la empresa; ese país y la zona de cada país se recuerdan 5
  minutos.
- **Un fallo de Parties o de Geography hace fallar la operación** que necesitaba la fecha (un
  pedido, un cobro, un asiento…), como ya pasaba al emitir en Facturación: no se cae a UTC en
  silencio. Con la fecha en la petición no se pregunta nada.
- **Dentro del reintento:** «hoy» se pide dentro del cierre que se reintenta (la carga del
  agregado), no antes: un reintento después de medianoche toma el día nuevo.
- **Qué fechas:** pedido, entrega, presupuesto (fecha, envío, aceptación y caducidad), aplicación
  de cobros y pagos, compensación de abonos, riesgo del cliente sin fecha, reversión de asientos,
  movimientos de inventario, baja de productos, cambio de divisa, envíos, trabajos, cuentas,
  productos y contratos del sectorial financiero (también si un producto se ofrece hoy, al leerlo o
  al listar los de una empresa), alta en RRHH, ocupación de un puesto sin fecha y perfil de
  nómina. Facturación ya lo hacía con `Zones` (docs/FACTURACION.md).
- **Fechas que salen de un instante**, en la zona de la empresa que manda en cada caso:
  - Tesorería: una orden de transferencias no se ejecuta antes del día en que se generó
    (`GeneratedAt`), el de la empresa que paga. El dominio no conoce zonas:
    `TransferOrder.Settle(on, generated)` recibe ese día de la aplicación.
  - Cambio de divisa: `pickup_on` y `created_on` de una reserva (y su resumen diario y el año de
    su referencia) son los días de la recogida y del registro en la zona de la empresa de la
    reserva. La aplicación los calcula al reservar y se guardan en el estado; una fila anterior
    conserva los que tenía (UTC).
  - Contabilidad: la anulación por un evento (cobro o pago deshecho, factura recibida anulada,
    nómina anulada) es del día de `OccurredAt` en la zona de la empresa del asiento.
  - Documentos: un pedido confirmado y una declaración presentada son del día de `OccurredAt` en la
    zona de la empresa (la del pedido, la declarante).
  - Pagos: un modelo presentado se emite el día de `OccurredAt` en la zona de la declarante.
  - RRHH: ocupar un puesto desde un instante mira el empleo el día de ese instante en la zona de la
    organización del puesto.
- **Qué sigue en UTC, y por qué:** las validaciones del dominio de Parties (fecha de nacimiento,
  alta en una actividad), porque el dominio es puro y una persona no es de ninguna empresa; si un
  producto del sectorial financiero se ofrece hoy en un listado sin empresa, que mezcla empresas;
  en Documentos, un evento cuya empresa no es un identificador válido (lo rechaza la validación
  del documento).

---

## 7. Guardián de arquitectura

`pkg/testing/archtest` verifica en cada `go test` (listas blancas con patrones al estilo Go:
`std`, `ruta/...`, `ruta`):
1. **Contratos de dominio puros**: solo biblioteca estándar y el propio árbol `pkg/domain`, con
   una única excepción aprobada: `github.com/shopspring/decimal` (Go no tiene tipo decimal). El
   núcleo (`pkg/domain`, `pkg/domain/spec`) sigue siendo solo biblioteca estándar.
2. **Contratos de aplicación** (`pkg/application`, `log`, `cache`, `time`): solo contratos; nunca
   sus propias implementaciones ni adaptadores.
3. **Implementaciones de aplicación** (`pipeline`, `orchestration`, `outbox`, `hosting`): solo
   dependen de contratos.
4. **Distribución**: no alcanza la persistencia.
5. **Persistencia**: agnóstica de drivers, sin terceros, sin distribución ni implementaciones de
   aplicación.
6. **Eventos**: implementan contratos de aplicación y no dependen de nada más.

Los contextos delimitados pueden reutilizarlo (ver `examples/parties/parties_test.go`).

---

## 8. Ejemplo completo

`examples/parties` es un contexto delimitado completo (dominio, aplicación, infraestructura,
HTTP) cuyo test de extremo a extremo arranca sobre memoria, **cambia en caliente a SQLite** con
el servicio en marcha, repite el escenario (validaciones 400, reglas 422, idempotencia, búsquedas
con especificaciones de colección y custom, paginación) y entrega los eventos del outbox a
suscriptores tipados.

## 9. Pruebas contra servidores reales

`integration/` es un módulo aparte (los drivers no entran en el framework). Con Docker:

```powershell
./integration/run.ps1 -Slot 4 -Down   # un slot propio: ver integration/CLAUDE.md
```

levanta PostgreSQL 17, SQL Server 2022, Oracle 23 Free, MySQL 8.4 y Supabase (su imagen de
Postgres 17, con el mismo driver y dialecto que PostgreSQL) y ejecuta en todos ellos:

- la batería de conformidad completa (las 47 especificaciones dan en SQL exactamente lo mismo que
  en memoria), también en Oracle con GUIDs en orden .NET (`oracle.WithDotNetGUIDs`);
- el contexto Parties (tabla hija, especificación custom con `COUNT`, NIF único en la base de datos);
- `TestHotSwapAcrossEngines`: un único repositorio de dominio que cambia en caliente
  PostgreSQL → Supabase → SQL Server → Oracle → MySQL con una unidad de trabajo abierta en cada
  cambio (la prueba espera al backend, no al nombre del dialecto, porque Supabase también es `postgres`).

Todo ello pasa en verde contra los cinco motores; la batería completa tarda unos 40 minutos.
