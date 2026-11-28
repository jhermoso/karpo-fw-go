package enginetest_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo/postgres"
	"github.com/jhermoso/karpo-fw-go/pkg/testing/enginetest"
)

// fakeDriver es un driver de database/sql sin base de datos: recuerda el DSN con el que se abrió
// y responde al ping según el DSN.
type fakeDriver struct {
	mu   sync.Mutex
	dsns []string
}

func (d *fakeDriver) Open(dsn string) (driver.Conn, error) {
	d.mu.Lock()
	d.dsns = append(d.dsns, dsn)
	d.mu.Unlock()
	if strings.Contains(dsn, "down") {
		return nil, errors.New("connection refused")
	}
	return fakeConn{}, nil
}

func (d *fakeDriver) last() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.dsns) == 0 {
		return ""
	}
	return d.dsns[len(d.dsns)-1]
}

type fakeConn struct{}

func (fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (fakeConn) Close() error                        { return nil }
func (fakeConn) Begin() (driver.Tx, error)           { return nil, errors.New("not supported") }
func (fakeConn) Ping(context.Context) error          { return nil }

var fake = &fakeDriver{}

func init() { sql.Register("enginetest-fake", fake) }

// recorder es un testing.TB que anota en lugar de parar la prueba.
type recorder struct {
	testing.TB
	skipped, failed string
	cleanups        []func()
}

type stop struct{}

func (r *recorder) Helper()          {}
func (r *recorder) Cleanup(f func()) { r.cleanups = append(r.cleanups, f) }
func (r *recorder) Skipf(f string, a ...any) {
	r.skipped = f
	panic(stop{})
}
func (r *recorder) Fatalf(f string, a ...any) {
	r.failed = f
	panic(stop{})
}
func (r *recorder) Fatal(a ...any) {
	r.failed = "fatal"
	panic(stop{})
}

func run(r *recorder, f func()) {
	defer func() {
		if v := recover(); v != nil {
			if _, ok := v.(stop); !ok {
				panic(v)
			}
		}
		for _, c := range r.cleanups {
			c()
		}
	}()
	f()
}

func engine(env string) enginetest.Engine {
	return enginetest.Engine{Name: "fake", Env: env, Driver: "enginetest-fake", Dialect: postgres.New()}
}

func TestEngines_AreTheMatrix(t *testing.T) {
	got := enginetest.Engines()
	want := map[string]string{
		"postgres": "KARPO_PG_DSN", "supabase": "KARPO_SUPABASE_DSN", "sqlserver": "KARPO_MSSQL_DSN",
		"oracle": "KARPO_ORACLE_DSN", enginetest.DotNetGUIDs: "KARPO_ORACLE_DSN", "mysql": "KARPO_MYSQL_DSN",
	}
	if len(got) != len(want) {
		t.Fatalf("%d engines, want %d", len(got), len(want))
	}
	for _, e := range got {
		if want[e.Name] != e.Env || e.Driver == "" || e.Dialect == nil {
			t.Errorf("engine %+v", e)
		}
	}
	// Cada llamada da una copia: quien la cambia no cambia la de los demás.
	got[0].Name = "changed"
	if enginetest.Engines()[0].Name != "postgres" {
		t.Fatal("Engines must return a fresh copy")
	}
}

func TestOpen_SkipsWithoutDSN(t *testing.T) {
	t.Setenv("ENGINETEST_DSN", "")
	r := &recorder{TB: t}
	run(r, func() { enginetest.Open(r, engine("ENGINETEST_DSN")) })
	if r.skipped == "" || r.failed != "" {
		t.Fatalf("skipped %q, failed %q", r.skipped, r.failed)
	}
}

func TestOpen_OpensTheEngine(t *testing.T) {
	t.Setenv("ENGINETEST_DSN", "fake://up")
	r := &recorder{TB: t}
	var opened bool
	run(r, func() {
		db := enginetest.Open(r, engine("ENGINETEST_DSN"))
		opened = db != nil && db.Dialect().Name() == "postgres"
	})
	if !opened || r.skipped != "" || r.failed != "" || fake.last() != "fake://up" {
		t.Fatalf("opened %v, skipped %q, failed %q, dsn %q", opened, r.skipped, r.failed, fake.last())
	}
	if len(r.cleanups) != 1 {
		t.Fatalf("the connection must close with the test: %d cleanups", len(r.cleanups))
	}
}

func TestOpenWith_AdjustsTheDSN(t *testing.T) {
	t.Setenv("ENGINETEST_DSN", "fake://up")
	r := &recorder{TB: t}
	run(r, func() {
		enginetest.OpenWith(r, engine("ENGINETEST_DSN"), func(s string) string { return s + "?adjusted" })
	})
	if r.failed != "" || fake.last() != "fake://up?adjusted" {
		t.Fatalf("failed %q, dsn %q", r.failed, fake.last())
	}
}

func TestOpen_FailsWhenTheEngineIsDown(t *testing.T) {
	t.Setenv("ENGINETEST_DSN", "fake://down")
	r := &recorder{TB: t}
	run(r, func() { enginetest.Open(r, engine("ENGINETEST_DSN")) })
	if !strings.Contains(r.failed, "unreachable") {
		t.Fatalf("failed %q", r.failed)
	}
}

func TestOpen_FailsWithAnUnknownDriver(t *testing.T) {
	t.Setenv("ENGINETEST_DSN", "x")
	r := &recorder{TB: t}
	e := engine("ENGINETEST_DSN")
	e.Driver = "no-such-driver"
	run(r, func() { enginetest.Open(r, e) })
	if r.failed == "" {
		t.Fatal("an unknown driver must fail the test")
	}
}
