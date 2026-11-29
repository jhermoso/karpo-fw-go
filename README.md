# Karpo.Fw.Go

[![License: GPL v2 or later](https://img.shields.io/badge/License-GPL%20v2%2B-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/jhermoso/karpo-fw-go)](https://goreportcard.com/report/github.com/jhermoso/karpo-fw-go)

Framework base en Go para la plataforma **Karpo**: traducción idiomática del framework C#
(`Paranoia.Karpo.Fw.*`) basada en **Domain-Driven Design**, **Clean Architecture**, **CQRS**,
**inversión de dependencias** y **bajo consumo de recursos**.

Este repositorio contiene **sólo el framework**. Las aplicaciones (un ERP, por ejemplo) lo importan
como cualquier otra biblioteca: `go get github.com/jhermoso/karpo-fw-go@v0.1.0`.

Puntos clave:
- **Contratos DDD en el dominio**, con implementaciones genéricas por composición (Go no tiene
  clases abstractas): identidad tipada, agregados con concurrencia optimista y eventos,
  errores tipados.
- **Especificaciones como árbol de expresión**: la misma especificación se evalúa en memoria y
  se **traduce a SQL** (filtros, `EXISTS` sobre colecciones hijas, paginación y orden en la
  base de datos). Las reglas a medida se traducen por motor.
- **Persistencia agnóstica**: un contrato de repositorio en el dominio y una implementación SQL
  genérica con **un paquete por motor** (SQLite, PostgreSQL, SQL Server, Oracle, MySQL), sin
  importar drivers.
- **Cambio de base de datos en caliente** sin cortar transacciones en curso.
- **Batería de conformidad**: toda implementación del repositorio debe demostrar que cada
  especificación devuelve en la base de datos exactamente lo mismo que en memoria.

📖 Diseño completo: [docs/ARQUITECTURA.md](docs/ARQUITECTURA.md) · Inventario de patrones: [docs/INVENTARIO-PATRONES.md](docs/INVENTARIO-PATRONES.md) · Lenguaje ubicuo: [docs/LENGUAJE-UBICUO.md](docs/LENGUAJE-UBICUO.md) · Rasgos: [docs/RASGOS-TRANSVERSALES.md](docs/RASGOS-TRANSVERSALES.md) · Eventos de integración: [docs/EVENTOS-INTEGRACION.md](docs/EVENTOS-INTEGRACION.md) · Esquema y migraciones: [docs/ESQUEMA-MIGRACIONES.md](docs/ESQUEMA-MIGRACIONES.md) · Observabilidad: [docs/OBSERVABILIDAD.md](docs/OBSERVABILIDAD.md)

---

## 🏛️ Capas

$$\text{Distribution} \longrightarrow \text{Application} \longrightarrow \text{Domain} \longleftarrow \text{Persistence (adaptadores)}$$

```
pkg/
├── domain/               # CONTRATOS DE DOMINIO (= Fw.Domain.Contracts; puro: solo biblioteca estándar)
│   ├── identifier.go     # Identifier, UUID v7 monótono, LongID, UUIDBacked/LongBacked
│   ├── entity.go         # Entity[ID], BaseEntity, SameIdentity
│   ├── aggregate.go      # AggregateRoot[ID] (sellada), BaseAggregateRoot: versión + eventos
│   ├── event.go          # Event, EventMeta
│   ├── errors.go         # Taxonomía de errores + Validation (notificación)
│   ├── value_object.go   # Guía de value objects idiomáticos
│   ├── factory.go        # Factory[T,P]
│   ├── repository.go     # ReadRepository / WriteRepository / Repository / UnitOfWork
│   ├── page.go           # PageRequest[T], Page[T]
│   ├── spec/             # Especificaciones: árbol de expresión + campos tipados
│   ├── vocab/            # Lenguaje ubicuo común: Name, Email, Phone, URL, Date, ValidPeriod,
│   │                     # Decimal, Money, Percentage, CountryCode, CurrencyCode, Tag, Actor...
│   └── traits/           # Rasgos componibles: Activation, Validity, Audited, TestFlag, Snapshotter...
│
├── application/          # CONTRATOS DE APLICACIÓN (= Fw.Application.Contracts)
│   ├── cqrs.go           # Handler[In,Out], Middleware, Chain
│   ├── ports.go          # Publisher, Dispatcher, EventHandler, EventRecorder, EventDecoder,
│   │                     # OutboxStore/OutboxMessage, IdempotencyStore, Validatable...
│   ├── module.go         # Module, Starter, Stopper (bounded contexts)
│   ├── integration.go    # IntegrationEvent, Envelope, Translator, MessageSender/Handler, InboxStore
│   ├── schema.go         # SchemaMigrator (Status, Migrate, Verify)
│   ├── context.go, dto.go
│   ├── authz/            # Contrato de autorización v1: Context, Grant, Permission, Resolver...
│   │   ── implementaciones ──
│   ├── pipeline/         # Validating, Transactional, RetryOnConflict, Idempotent, Observed (span + duración por caso de uso)
│   ├── orchestration/    # Orchestrator + Execute (carga→comportamiento→guardado→eventos)
│   ├── outbox/           # Recorder (outbox transaccional) + Relay
│   ├── hosting/          # Host (ciclo de vida de módulos por dependencias)
│   ├── authorization/    # Resolver genérico sobre authz.Directory, Authenticators (varias formas de
│   │                     # autenticarse) y directorio en memoria para pruebas; el directorio real lo aporta la aplicación
│   └── messaging/        # Eventos de integración: Recorder (traducción), Relay, Consumer (inbox)
│
├── log/, cache/, time/   # contratos transversales (implementaciones en subpaquetes)
├── trace/, metrics/      # OBSERVABILIDAD: contratos (Tracer, Span, traceparent; Meter, Counter, Histogram)
│   └── vanilla/          # implementaciones sin dependencias: spans a log o a memoria; registro + /metrics (Prometheus)
├── distribution/         # DISTRIBUCIÓN (HTTP, RFC 9457, correlación validada, health, Authorize,
│                         # Observe: una línea JSON, un span y una métrica por petición; causa de todo 5xx)
│   └── jwtauth/          # Autenticación JWT HS256 (solo biblioteca estándar)
├── events/               # Registry + suscripción tipada; inprocess/ (Dispatcher en memoria)
├── messaging/inprocess/  # Transporte de eventos de integración en memoria (monolito modular)
│
├── persistence/          # ADAPTADORES
│   ├── memory/           # Repositorio, UoW con rollback, outbox, idempotencia en memoria
│   ├── sqlrepo/          # Repositorio SQL genérico + traductor de especificaciones + Migrator
│   │   ├── sqlite/ postgres/ sqlserver/ oracle/ mysql/   # un dialecto por motor
│   │   └── sqlconformance/                                # conformidad para dialectos
│   └── hotswap/          # Cambio de backend en caliente
│
└── testing/
    ├── archtest/         # Guardián de arquitectura (contratos solo importan contratos)
    ├── repotest/         # Batería de conformidad del contrato de repositorio
    └── testkit/          # Arnés: reloj falso, bus, store y outbox en memoria

examples/parties/         # Ejemplo del framework: contexto completo (dominio→HTTP) con cambio en caliente y telemetría
integration/              # Módulo aparte: pruebas contra PostgreSQL, SQL Server, Oracle, MySQL
```

---

## 🚀 Uso rápido

```go
// Dominio
type PartyID struct{ domain.UUID }

var (
	LegalName = spec.Text[*Party]("legal_name", (*Party).LegalName)
	Active    = spec.Comparable[*Party, bool]("active", (*Party).Active)
)

// Aplicación: la especificación se ejecuta en la base de datos
page, err := parties.FindPage(ctx,
	Active.Eq(true).And(LegalName.ContainsFold("acme")),
	domain.NewPageRequest(1, 50, LegalName.Asc()))

// Composición: cualquier motor, intercambiable en caliente
sw := hotswap.New(sqlserver.Open(sqlDB))
parties := hotswap.Repository(sw, infrastructure.RepositoryFactory)
// ...
sw.Swap(ctx, postgres.Open(pgDB))
```

### Observabilidad

Registro, métricas y trazas son opcionales: sin configurarlos, el framework no emite nada (salvo
los fallos del relay, que van al logger del proceso). Detalle, nombres y decisiones en
[docs/OBSERVABILIDAD.md](docs/OBSERVABILIDAD.md).

```go
logger := logvanilla.ForService("parties", version, env) // JSON en stdout
reg := metricsvanilla.NewRegistry()
tracer := tracevanilla.New(tracevanilla.WithExporter(tracevanilla.LogExporter(logger)))

db := postgres.Open(pgDB, sqlrepo.WithTelemetry(tracer, reg)) // span y duración por transacción y sentencia
public := distribution.Chain(api,
	distribution.Recovery(logger),
	distribution.Correlation(),                                 // X-Correlation-ID validada
	distribution.Observe(logger, tracer, reg, distribution.ObserveRoutes(api)),
)
internal.Handle("GET /metrics", reg.Handler())                // en un puerto interno
```

Cada petición deja una línea JSON (`method`, `route`, `status`, `duration_ms`, `correlation_id`,
`trace_id`), una observación de `http.server.request.duration` y un span; un 5xx deja además su
causa (`error`) y devuelve al cliente el `correlationId` con el que buscarla.

---

## 🧪 Compilar y probar

Requisitos: **Go 1.27+**.

```powershell
go test ./...                      # unitarias, arquitectura, conformidad en memoria y SQLite
go test ./... -cover
./integration/run.ps1 -Slot 4 -Down   # (Docker) la suite en PostgreSQL, Supabase, SQL Server, Oracle y MySQL, en un slot propio (integration/CLAUDE.md)
```

---

## 🧩 Aplicaciones que lo usan

El ERP de Karpo es un repositorio privado aparte que importa este framework por `go.mod`. El
framework no conoce a ninguna aplicación: ninguna ruta de `pkg/` ni de `examples/` importa código
ajeno, y `pkg/testing/archtest` lo vigila.

## 📄 Licencia

**GNU General Public License v2.0 o posterior** (`SPDX-License-Identifier: GPL-2.0-or-later`). Puedes redistribuirlo y modificarlo bajo los términos de la versión 2 de la licencia o, a tu elección, de cualquier versión posterior publicada por la Free Software Foundation. El texto de la versión 2 está en [LICENSE](LICENSE); se elige «o posterior» para admitir dependencias con licencia Apache-2.0, como en Karpo C#.
