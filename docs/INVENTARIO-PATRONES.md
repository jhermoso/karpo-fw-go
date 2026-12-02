# Inventario de patrones del Fw (Go vs Karpo C#)

Documento vivo: qué patrones tácticos, estratégicos y de aplicación tiene el framework en Go,
a nivel de **contrato** y de **implementación**, y cuáles faltan respecto a `Paranoia.Karpo.Fw.*`.

Leyenda: ✅ hecho · 🟡 parcial · ❌ falta · — no aplica en Go (decisión consciente)

> Nota de clasificación: los patrones **tácticos** de DDD viven en el dominio. Los **estratégicos**
> son de límites e integración (Bounded Context, Context Map, Shared Kernel, ACL, lenguaje
> publicado). CQRS, orquestador, outbox o pipeline son patrones **de la capa de aplicación**.

## 1. Tácticos (dominio) — contratos en `pkg/domain`

| Patrón | Contrato | Implementación | Pendiente |
|---|---|---|---|
| Identificador tipado | ✅ `Identifier`, `UUIDBacked`, `LongBacked` | ✅ `UUID` v7 monótono, `LongID` | ❌ identificador derivado (`IDerivedIdentifier`) |
| Entity | ✅ `Entity[ID]` | ✅ `BaseEntity`, `SameIdentity` | |
| Value Object | 🟡 `Equaler` + guía | — (no hace falta clase base) | |
| Aggregate Root | ✅ `AggregateRoot[ID]` sellada | ✅ versión + eventos | ❌ `IValueObjectRootAggregate` |
| Domain Event | ✅ `Event`, `EventMeta` | ✅ | ❌ `DomainEventLog` |
| Domain Service | — (marcador inútil en Go) | — | |
| Factory | ✅ `Factory[T,P]` | ✅ `FactoryFunc` | |
| Specification | ✅ árbol traducible (`spec`) | ✅ memoria + SQL ×5 | ❌ filtros HTTP → spec, serialización de `Expr` |
| Repository | ✅ `Repository`, `Read/WriteRepository` | ✅ memoria, SQL ×5, hotswap | ❌ repositorio con caché |
| Unit of Work | ✅ | ✅ memoria, SQL, hotswap | |
| Errores / validación | ✅ taxonomía + `Validation` | ✅ | ❌ reglas por configuración (`IEntityConfigRulesProvider`) |
| Clock | ✅ `Clock` | ✅ real / fake | |
| Rasgos transversales | ✅ `pkg/domain/traits` | ✅ | Componibles en lugar de `BusinessEntity`; evaluados en `RASGOS-TRANSVERSALES.md` (autorización, traza y log retirados de la entidad) |
| Extensibilidad (`BusinessEntityExtensible`, `TypeRef`) | — | — | Retirada (0 usos); pendiente: atributos extendidos declarativos |
| Datos por subtipo (subtipos de UDM con atributos propios) | — (patrón de contexto, sin pieza en el Fw) | ✅ detalles por tipo como objetos valor en el agregado, discriminados por el código de una fila de catálogo (`contexts/parties`: `RelationshipDetails`) | Evaluado en `PARTIES-UDM.md`. Los campos personalizados por cliente son otra cosa: atributos extendidos declarativos |
| Lenguaje ubicuo común | ✅ `pkg/domain/vocab` | ✅ | Evaluado término a término en `LENGUAJE-UBICUO.md`; 🟡 `PostalCode` pendiente de `Address` |

## 2. Estratégicos

| Patrón | Contrato | Implementación | Pendiente |
|---|---|---|---|
| Bounded Context | ✅ `application.Module` | ✅ `hosting.Host` | 🟡 identificador, icono, descripción, configuración |
| Shared Kernel | ✅ `pkg/domain` | ✅ | |
| Eventos de integración / lenguaje publicado | ✅ `IntegrationEvent`, `Envelope`, `Translator`, `InboxStore` | ✅ `messaging` (Recorder, Relay, Consumer), inbox memoria/SQL ×5/hotswap | Evaluado en `EVENTOS-INTEGRACION.md` |
| Anti-Corruption Layer | ❌ | ❌ | contrato de traductor entre modelos |
| Open Host Service | 🟡 `distribution.EndpointModule` | 🟡 HTTP | |
| Servidor MCP de herramientas sobre rutas (adaptador de entrada para agentes) | ✅ `mcp.Tool`, `mcp.ToolHandler`, `mcp.Registry` | ✅ `distribution/mcp` (dos eras del protocolo, validador de argumentos, `RouteHandler` sobre el `mux`, metadatos RFC 9728) | Evaluado en `MCP.md`; ❌ recursos, *prompts*, SSE, clientes de navegador |
| Mensajería entre contextos | ✅ `MessageSender`, `MessageHandler` | 🟡 `messaging/inprocess` | ❌ adaptador de broker (NATS/Kafka) |
| Fronteras entre subdominios | — | 🟡 `archtest` | ❌ reglas por contexto |

## 3. Capa de aplicación — contratos en `pkg/application`

| Patrón | Contrato | Implementación | Pendiente |
|---|---|---|---|
| Command / Query handlers | ✅ `Handler[In,Out]` | ✅ | |
| Pipeline / decoradores | ✅ `Middleware`, `Chain` | ✅ `pipeline.*` | |
| Idempotencia | ✅ `IdempotencyStore`, `IdempotencyKeyed` | 🟡 memoria | ❌ almacén SQL |
| Orquestador | 🟡 sin interfaz | ✅ `orchestration` | |
| Outbox | ✅ `OutboxStore`, `EventRecorder`, `EventDecoder` | ✅ `outbox`, memoria, SQL, hotswap | ❌ varias instancias (`SKIP LOCKED`/`READPAST`) |
| Publicación / suscripción | ✅ `Publisher`, `Dispatcher`, `EventHandler` | ✅ `events/inprocess`, `events.Registry` | |
| Base de datos activa (`IActiveDatabaseTargetProvider`) | ✅ | ✅ `persistence/hotswap` | |
| DTOs / mappers | 🟡 `Mapper` | 🟡 | 🟡 `ISearchQuery` |
| Proyecciones / modelos de lectura (`IAggregateProjection`) | ❌ | ❌ | |
| Autorización (`AuthorizationContext`, resolvers, `OrganizationAccessLevel`, `PermissionCodes`, `ICurrentActorResolver`) | ✅ `application/authz` | ✅ `authorization` (resolutor, `Authenticators`), `pipeline.RequirePermission`, `distribution.Authorize`, `jwtauth`, `jwksauth` (verificador JWKS de un emisor externo, RS256); `Directory` real en `contexts/security` | Evaluado en `AUTORIZACION.md` y `SEGURIDAD.md`; ❌ modo `Http`, descubrimiento OIDC, introspección |
| Catálogo de permisos (`WellKnownSecurityCatalog`, siembra al arrancar) | ✅ `Permissions()` por contexto | ✅ `security.Module.SyncCatalog` | Cada contexto declara los suyos; ver `SEGURIDAD.md` |
| Workflow (definiciones, instancias, pasos, motor) | 🟡 sólo aprobaciones: `domain/approval`, `application/approval.Policy` | 🟡 `application/approval.Service`, `persistence/approvals` (SQL ×5), memoria | Evaluado en `APROBACIONES.md` (D-156); ❌ política por empresa (paso 2), ❌ flujos de varios pasos |
| Gestión de esquema / migraciones (`IDatabaseSchemaManager`) | ✅ `application.SchemaMigrator` | ✅ `sqlrepo.Migrator` (5 motores, bloqueo, checksum, dirty) | Evaluado en `ESQUEMA-MIGRACIONES.md`; ❌ comando `karpo migrate` |
| Importación y referencias legadas (`ImportRun`, `LegacyReference`) | ❌ | ❌ | |
| Log de auditoría (`AuditLogEntry`) | ✅ `application.AuditLog` | ✅ memoria, SQL ×5, hotswap; escrito por el orquestador | ❌ almacén a prueba de manipulación |
| Log | ✅ `log.Logger`, `log.Default`, `log.Discard` | ✅ `log/vanilla` (JSON en stdout con `ForService`; cada línea toma del contexto `correlation_id`, `causation_id`, `trace_id`, `span_id` y `actor`) | |
| Caché | ✅ `cache.Cache` | ✅ `cache/memory` | ❌ `CatalogCache`, repositorio con caché |
| Observabilidad (trazas, métricas) | ✅ `trace.Tracer`/`Span` (W3C `traceparent`), `metrics.Meter` | ✅ `trace/vanilla`, `metrics/vanilla` (`/metrics` en formato Prometheus, runtime de Go); `distribution.Observe` (línea, span y métrica por petición; causa de todo 5xx), `pipeline.Observed`, `sqlrepo.WithTelemetry`, `outbox.WithRelayTelemetry`, `messaging.Consumer.WithTelemetry` | Evaluado en `OBSERVABILIDAD.md` (pasos 1 a 7 ✅); ❌ `pipeline.Observed` en la `chain` de cada contexto, ❌ traza a través del outbox (paso 8), ❌ adaptador de OpenTelemetry en módulo aparte (paso 9) |
| Contenedor de dependencias | — (punto de composición) | — | |
| Guardián de arquitectura | ✅ `archtest` | 🟡 capas y contratos | ❌ nombres, screaming architecture, subdominios |

## 4. Prioridad propuesta antes de Parties

1. ~~Lenguaje ubicuo común~~ ✅ (`pkg/domain/vocab`).
2. ~~Rasgos transversales componibles~~ ✅ (`pkg/domain/traits` + `application.AuditLog`).
3. ~~Contratos de autorización y actor en contexto~~ ✅ (`application/authz` + `authorization`).
4. ~~Eventos de integración~~ ✅ (`application/messaging` + inbox).
5. ~~Gestión de esquema / migraciones por dialecto~~ ✅ (`sqlrepo.Migrator`).

Pueden esperar a un segundo contexto que los necesite: Workflow, ACL, adaptador de broker.
