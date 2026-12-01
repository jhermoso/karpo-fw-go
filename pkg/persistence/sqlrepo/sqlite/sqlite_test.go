package sqlite_test

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/sqlconformance"
	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/sqlite"
)

// openTemp abre una base de datos SQLite respaldada por fichero en un directorio temporal.
func openTemp(t *testing.T) *sqlrepo.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "karpo.db")
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	raw.SetMaxOpenConns(1) // SQLite tiene un solo escritor; una sola conexión evita la contención de bloqueos
	db := sqlite.Open(raw)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestRepositoryConformance(t *testing.T) {
	sqlconformance.Run(t, openTemp(t))
}

func TestAuditLogConformance(t *testing.T) {
	sqlconformance.RunAuditLog(t, openTemp(t))
}

func TestInboxConformance(t *testing.T) {
	sqlconformance.RunInbox(t, openTemp(t))
}

func TestStringsConformance(t *testing.T) {
	sqlconformance.RunStrings(t, openTemp(t))
}

func TestMigratorConformance(t *testing.T) {
	sqlconformance.RunMigrations(t, openTemp(t))
}

func TestUniqueIndexesConformance(t *testing.T) {
	sqlconformance.RunUniqueIndexes(t, openTemp(t))
}

func TestDecimalsConformance(t *testing.T) {
	sqlconformance.RunDecimals(t, openTemp(t))
}

func TestImmutableColumnsConformance(t *testing.T) {
	sqlconformance.RunImmutableColumns(t, openTemp(t))
}
