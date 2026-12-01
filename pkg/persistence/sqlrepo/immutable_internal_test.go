package sqlrepo

import (
	"strings"
	"testing"
)

func TestImmutableColumnsSQL(t *testing.T) {
	want := map[string][]string{
		"postgres":  {`DROP TRIGGER IF EXISTS "trg_t_immutable" ON "t"`, `IS DISTINCT FROM OLD."c"`, `RAISE EXCEPTION 'sqlrepo: immutable column t.c'`, `EXECUTE FUNCTION "trg_t_immutable"()`},
		"sqlserver": {`DROP TRIGGER IF EXISTS "trg_t_immutable"`, `AFTER UPDATE`, `THROW 51000, N'sqlrepo: immutable column t.c', 1`, `n."c" IS NULL AND o."c" IS NOT NULL`},
		"oracle":    {`BEFORE UPDATE ON "t" FOR EACH ROW`, `RAISE_APPLICATION_ERROR(-20001, 'sqlrepo: immutable column t.id')`, `:NEW."c" IS NOT NULL AND :OLD."c" IS NULL`},
		"mysql":     {`DROP TRIGGER IF EXISTS "trg_t_immutable"`, `IF NOT (NEW."c" <=> OLD."c")`, `SIGNAL SQLSTATE '45000'`},
		"sqlite":    {`DROP TRIGGER IF EXISTS "trg_t_immutable"`, `WHEN NEW."c" IS NOT OLD."c" THEN RAISE(ABORT, 'sqlrepo: immutable column t.c')`},
	}
	for name, parts := range want {
		stmts, err := ImmutableColumnsSQL(fakeDialect{name}, "t", "id", []string{"c", "ID"})
		if err != nil {
			t.Fatal(err)
		}
		all := strings.Join(stmts, "\n")
		for _, p := range parts {
			if !strings.Contains(all, p) {
				t.Errorf("%s: missing %q in\n%s", name, p, all)
			}
		}
		if strings.Contains(all, `"ID"`) {
			t.Errorf("%s: the key must not be repeated:\n%s", name, all)
		}
	}
	if _, err := ImmutableColumnsSQL(fakeDialect{"sqlite"}, "t", "id", []string{"bad name"}); err == nil {
		t.Error("an invalid column must fail")
	}
	if _, err := ImmutableColumnsSQL(fakeDialect{"db2"}, "t", "id", []string{"c"}); err == nil {
		t.Error("an unknown dialect must fail")
	}
	if _, err := ImmutableColumnsSQL(fakeDialect{"postgres"}, strings.Repeat("t", 49), "id", []string{"c"}); err != nil {
		t.Errorf("a 63-character trigger name must pass: %v", err)
	}
	if _, err := ImmutableColumnsSQL(fakeDialect{"postgres"}, strings.Repeat("t", 50), "id", []string{"c"}); err == nil {
		t.Error("a 64-character trigger name must fail")
	}
	stmts, _ := ImmutableColumnsSQL(fakeDialect{"postgres"}, "t", "id", nil)
	if len(stmts) != 2 || !strings.HasPrefix(stmts[1], "DROP FUNCTION") {
		t.Errorf("empty list must only drop: %v", stmts)
	}
}
