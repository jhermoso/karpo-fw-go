# Karpo.Erp.Go

ERP de **Karpo** en Go. Repositorio **privado**: los contextos de negocio (`contexts/`), el
anfitrión que los monta en un proceso (`host/`) y sus programas (`cmd/`). **Importa el framework
por `go.mod`** (`github.com/jhermoso/karpo-fw-go`, público, GPL v2) como cualquier otra
aplicación; el framework no sabe que este ERP existe.

- Módulo: `github.com/jhermoso/karpo-erp-go`.
- Sobre DDD, arquitectura limpia y CQRS; los contextos se hablan a través de contratos, y eso lo
  vigilan las reglas de arquitectura de `contexts/archrules` y `host/archtest_erp_test.go`.
- Persistencia agnóstica: seis motores (SQLite, PostgreSQL, Supabase, SQL Server, Oracle, MySQL).
  En producción, PostgreSQL o Supabase.

## Historia

La historia de este repositorio sale de la del repositorio único anterior (`karpo-fw-go`, que
tenía el framework y el ERP juntos), filtrada por rutas: conserva los commits del ERP. En el
repositorio público se **reescribió la historia** para quitar de ella el ERP, y su copia completa
anterior está en el respaldo privado **`karpo-fw-go-archivo`** (una copia local más en
`karpo-fw-go-antiguo`). Quien tenga un clon viejo de `karpo-fw-go` debe volver a clonar.

## Capas y carpetas

`Front → Distribution → Application → Domain ← Infrastructure`, más `Testing`. El dominio no
importa nada de las otras capas.

```
contexts/security/        # Contexto Security (usuarios, roles, catálogo de permisos, acceso por organización, sesiones, identidades externas; authz.Directory real): ver docs/SEGURIDAD.md
contexts/parties/         # Contexto Parties real (port de ErpKernel.Parties): ver docs/PARTIES.md
contexts/geography/       # Contexto Geografía y referencia (semilla de Karpo embebida): ver docs/GEOGRAFIA.md
contexts/facilities/      # Contexto Instalaciones (ubicación propia, jerarquía, ámbito): ver docs/INSTALACIONES.md
contexts/hr/              # Contexto RRHH (puestos, relaciones laborales, contratos, centros de trabajo): ver docs/RRHH.md
contexts/payroll/         # Contexto Nóminas (nóminas con totales derivados, conceptos, perfil y reparto del neto, CCC): ver docs/NOMINAS.md
contexts/fiscal/          # Contexto Fiscal (tipos por territorio, contribuyente, modelos 111 y 190 alimentados por Nóminas): ver docs/FISCAL.md
contexts/billing/         # Contexto Facturación (facturas con desglose de Fiscal, series sin huecos, rectificativas, borradores desde los albaranes de Pedidos): ver docs/FACTURACION.md
contexts/receivables/     # Contexto Cobros (condiciones y vencimientos, cartera por factura, cobros y compensaciones, riesgo): ver docs/COBROS.md
contexts/treasury/        # Contexto Tesorería (cuentas, mandatos SEPA, remesas con pain.008, órdenes de transferencia con pain.001, cobros y devoluciones hacia Cobros, extractos Norma 43 y conciliación): ver docs/TESORERIA.md
contexts/accounting/      # Contexto Contabilidad (plan por empresa, libro con perfil y cierre de periodos, asientos cuadrados y contraasientos, contabilización de facturas, cobros, adeudos y nóminas): ver docs/CONTABILIDAD.md
contexts/payments/        # Contexto Pagos (obligaciones de facturas recibidas, nóminas e impuestos; pagos y sus aplicaciones; pagos de las transferencias de Tesorería): ver docs/PAGOS.md
contexts/purchases/       # Contexto Compras (facturas recibidas con IVA soportado y retención, registro numerado, perfil de proveedor): ver docs/COMPRAS.md
contexts/products/        # Contexto Productos (catálogo por empresa, códigos de barras, kits, categorías, unidades, tarifas y cotización): ver docs/PRODUCTOS.md
contexts/inventory/       # Contexto Inventario (almacenes, existencias a coste medio, libro de movimientos, reservas, recuentos y traspasos; reserva y salida del stock de los pedidos): ver docs/INVENTARIO.md
contexts/orders/          # Contexto Pedidos (pedidos de venta valorados, condiciones del cliente, control de crédito, reserva de stock por eventos, albaranes; presupuestos con validez que se convierten en pedido): ver docs/PEDIDOS.md
contexts/assets/          # Contexto Activos (registro de inmovilizado, amortización lineal mensual, bajas y ventas; asientos por eventos en Contabilidad): ver docs/ACTIVOS.md
contexts/work/            # Contexto Trabajos (proyectos, tareas y órdenes con estado por reglas, personas asignadas con tarifa, partes de horas con aprobación): ver docs/TRABAJOS.md
contexts/documents/       # Contexto Documentos (registro de lo que emiten los demás contextos, alimentado por eventos; búsqueda única y rastro pedido → albarán → factura → rectificativa): ver docs/DOCUMENTOS.md
contexts/shipments/       # Contexto Envíos (expedición de los albaranes: transportista, bultos, seguimiento, salida, entrega y devolución): ver docs/ENVIOS.md
contexts/modules/         # Contexto Módulos (catálogo de módulos, capacidades y sectores; qué tiene activado cada empresa): ver docs/MODULOS.md
contexts/audit/           # Contexto Historial (quién cambió qué y cuándo en cualquier agregado, leyendo el registro de auditoría de cada contexto; sin almacenamiento propio): ver docs/HISTORIAL.md
contexts/exchange/        # Contexto Cambio de divisas (tipo de referencia, márgenes por segmento, cotización redondeada a billetes, reservas con caducidad y cuadro de mando; vertical FinancialDetail): ver docs/CAMBIO.md
contexts/exports/         # Contexto Exportación de listados (trabajos persistentes que escriben un listado en CSV o XLSX con la vista de quien lo pidió; listados que ofrece el anfitrión, ficheros en un almacén compartido, caducidad): ver docs/EXPORTACION.md
contexts/financial/       # Sectorial financiero, solo para empresas que son entidad financiera: productos que ofrece, acuerdos con sus clientes y las cuentas que les lleva (IBAN o identificador propio, titulares con su papel, usos, bloqueo, abandono y cierre): ver docs/CUENTAS-CLIENTES.md
host/                     # Punto de composición: monta todos los contextos, los cablea, lleva sus mensajes, declara permisos, sirve las rutas y hace las tareas programadas: ver docs/ANFITRION.md
cmd/karpo-postgres/       # El anfitrión como programa de producción, sobre PostgreSQL o Supabase (migrate | serve); módulo aparte
cmd/karpo/                # El mismo programa sobre SQLite, para desarrollar
host/                     # Punto de composición: monta todos los contextos, los cablea, lleva sus mensajes, declara permisos, sirve las rutas y hace las tareas programadas: ver docs/ANFITRION.md
cmd/karpo/                # El anfitrión sobre SQLite, para desarrollar
cmd/karpo-postgres/       # El anfitrión como programa de producción, sobre PostgreSQL o Supabase (migrate | serve); módulo aparte
cmd/karpo-smoke*/         # Publicadoras de humo (sólo desarrollo, etiqueta smoke)
contracts/                # Casos de cálculo compartidos con Karpo C#
e2e/                      # Pruebas de extremo a extremo sobre contextos reales
front/                    # Front: configuración del motor de Angular de Karpo C# y front React
integration/              # Módulo aparte: pruebas de los contextos contra PostgreSQL, SQL Server, Oracle, MySQL
docs/                     # Un documento por contexto y por tema
```

---

## Compilar y probar

Requisitos: **Go 1.27+**. El framework se baja del proxy de módulos de Go; mientras desarrollas
los dos a la vez, un `replace` local en tu `go.mod` (sin commitearlo) apunta a tu copia del
framework.

```powershell
go build ./... ; go vet ./... ; go test -count=1 ./...
./integration/run.ps1 -Slot 4 -Down   # (Docker) la suite en PostgreSQL, Supabase, SQL Server, Oracle y MySQL, en un slot propio (integration/CLAUDE.md)
```

## Roadmap

Consulta [BACKLOG.md](BACKLOG.md).

## Licencia

Repositorio privado. El framework que importa es **GPL v2** (consulta su `LICENSE`).
