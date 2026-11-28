// Package enginetest es el arnés de las pruebas contra motores reales: la matriz de motores con
// su variable de entorno, su driver y su dialecto, y cómo abrir cada uno. No importa ningún driver:
// quien lo usa los importa en blanco (pgx, go-mssqldb, go-ora, mysql) en su propio módulo, para
// que el framework nunca dependa de drivers de bases de datos.
//
// Los motores sin DSN se saltan (t.Skip).
package enginetest

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/mysql"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/oracle"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/postgres"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/sqlserver"
)

// Engine es un motor de la matriz.
type Engine struct {
	Name    string          // nombre de la subprueba
	Env     string          // variable de entorno con el DSN
	Driver  string          // nombre del driver de database/sql
	Dialect sqlrepo.Dialect // dialecto del framework
}

// DotNetGUIDs es el motor Oracle con los identificadores en RAW(16) en el orden de bytes del Guid
// de .NET; muchas pruebas lo saltan porque sólo cambia cómo se guardan los identificadores.
const DotNetGUIDs = "oracle-dotnet-guids"

// Engines devuelve la matriz de motores, una copia nueva en cada llamada.
func Engines() []Engine {
	return []Engine{
		{"postgres", "KARPO_PG_DSN", "pgx", postgres.New()},
		// Supabase es PostgreSQL con sus extensiones, roles y esquemas propios: el destino de
		// producción posible. Mismo dialecto, otra imagen.
		{"supabase", "KARPO_SUPABASE_DSN", "pgx", postgres.New()},
		{"sqlserver", "KARPO_MSSQL_DSN", "sqlserver", sqlserver.New()},
		{"oracle", "KARPO_ORACLE_DSN", "oracle", oracle.New()},
		// RAW(16) en el orden de bytes del Guid de .NET, para compartir tablas con los servicios de Karpo C#.
		{DotNetGUIDs, "KARPO_ORACLE_DSN", "oracle", oracle.New(oracle.WithDotNetGUIDs())},
		{"mysql", "KARPO_MYSQL_DSN", "mysql", mysql.New()},
	}
}

// Open abre el motor e con el DSN de su variable de entorno, o salta la prueba si no está.
func Open(t testing.TB, e Engine) *sqlrepo.DB {
	t.Helper()
	return OpenWith(t, e, nil)
}

// OpenWith abre el motor con la cadena de conexión ajustada por adjust (si no es nil). La conexión
// se cierra al acabar la prueba; si el motor no responde en 30 s, la prueba falla.
func OpenWith(t testing.TB, e Engine, adjust func(string) string) *sqlrepo.DB {
	t.Helper()
	dsn := os.Getenv(e.Env)
	if dsn == "" {
		t.Skipf("%s not set", e.Env)
	}
	if adjust != nil {
		dsn = adjust(dsn)
	}
	raw, err := sql.Open(e.Driver, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := raw.PingContext(ctx); err != nil {
		t.Fatalf("%s unreachable: %v", e.Name, err)
	}
	return sqlrepo.New(raw, e.Dialect)
}
