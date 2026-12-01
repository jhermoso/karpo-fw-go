package sqlconformance

import (
	"context"
	"strings"
	"testing"

	"github.com/jhermoso/karpo-fw-go/pkg/persistence/sqlrepo"
)

// RunImmutableColumns comprueba en db el disparador de sqlrepo.ImmutableColumns: cambiar una
// columna protegida falla con un error que nombra tabla y columna (también de NULL a valor y de
// valor a NULL), cambiar otra columna pasa, y una migración con la lista vacía lo elimina.
func RunImmutableColumns(t *testing.T, db *sqlrepo.DB) {
	ctx := context.Background()
	_, _ = db.ExecContext(ctx, "DROP TABLE t_imm")
	ddl := sqlrepo.RenderDDL(db.Dialect().Name(), `CREATE TABLE t_imm (id {int} NOT NULL PRIMARY KEY, code {str:20}, ref {str:20}, note {str:20})`)
	if _, err := db.ExecContext(ctx, ddl); err != nil {
		t.Fatalf("ddl: %v\n%s", err, ddl)
	}
	apply := func(cols ...string) {
		t.Helper()
		run, err := sqlrepo.ImmutableColumns("t_imm", "id", cols...)
		if err != nil {
			t.Fatalf("immutable columns %v: %v", cols, err)
		}
		if err := run(ctx, db); err != nil {
			t.Fatalf("apply immutable columns %v: %v", cols, err)
		}
	}
	apply("code", "ref")
	if err := db.Insert(ctx, "t_imm", sqlrepo.Values{"id": int64(1), "code": "A", "ref": nil, "note": "x"}); err != nil {
		t.Fatalf("insert row 1: %v", err)
	}
	if err := db.Insert(ctx, "t_imm", sqlrepo.Values{"id": int64(2), "code": "B", "ref": "r", "note": "x"}); err != nil {
		t.Fatalf("insert row 2: %v", err)
	}
	mustFail := func(id int64, set sqlrepo.Values, col string) {
		t.Helper()
		_, err := db.Update(ctx, "t_imm", set, sqlrepo.Values{"id": id})
		if err == nil {
			t.Fatalf("update of %v on row %d must fail", set, id)
		}
		if want := "t_imm." + col; !strings.Contains(err.Error(), want) {
			t.Fatalf("error must name %s: %v", want, err)
		}
	}
	mustFail(1, sqlrepo.Values{"code": "Z"}, "code")
	mustFail(1, sqlrepo.Values{"ref": "now"}, "ref")  // NULL -> valor
	mustFail(2, sqlrepo.Values{"ref": nil}, "ref")    // valor -> NULL
	mustFail(1, sqlrepo.Values{"id": int64(9)}, "id") // la clave siempre
	if _, err := db.Update(ctx, "t_imm", sqlrepo.Values{"note": "y", "code": "A"}, sqlrepo.Values{"id": int64(1)}); err != nil {
		t.Fatalf("update of a mutable column (same immutable value) must pass: %v", err)
	}
	rows, err := db.Select(ctx, "t_imm", []string{"id", "code", "note"}, "id")
	if err != nil || len(rows) != 2 || rows[0].String("code") != "A" || rows[0].String("note") != "y" {
		t.Fatalf("rows after updates: %v", err)
	}

	// Varias filas en una sola sentencia: una columna libre pasa; si una fila cambia una protegida,
	// falla la sentencia entera.
	if _, err := db.ExecContext(ctx, "UPDATE t_imm SET note = 'z'"); err != nil {
		t.Fatalf("multi-row update of a mutable column must pass: %v", err)
	}
	_, err = db.ExecContext(ctx, "UPDATE t_imm SET note = 'w', code = CASE WHEN id = 2 THEN 'Q' ELSE code END")
	if err == nil || !strings.Contains(err.Error(), "t_imm.code") {
		t.Fatalf("multi-row update changing an immutable column must fail naming it: %v", err)
	}
	rows, err = db.Select(ctx, "t_imm", []string{"id", "code", "note"}, "id")
	if err != nil || len(rows) != 2 || rows[0].String("note") != "z" || rows[1].String("note") != "z" || rows[1].String("code") != "B" {
		t.Fatalf("the failed statement must change no row: %v", err)
	}

	apply() // lista vacía: se elimina
	if _, err := db.Update(ctx, "t_imm", sqlrepo.Values{"code": "Z"}, sqlrepo.Values{"id": int64(1)}); err != nil {
		t.Fatalf("after dropping the trigger the update must pass: %v", err)
	}
	apply() // eliminarlo dos veces no falla
	_, _ = db.ExecContext(ctx, "DROP TABLE t_imm")
}
