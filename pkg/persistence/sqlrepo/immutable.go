package sqlrepo

import (
	"context"
	"fmt"
	"strings"
)

// ImmutableTriggerName es el nombre determinista del disparador (y, en PostgreSQL, de su función)
// que protege las columnas inmutables de table: «trg_<tabla>_immutable». Hay uno por tabla.
func ImmutableTriggerName(table string) string { return "trg_" + table + "_immutable" }

// maxTriggerName es la longitud máxima del nombre del disparador: la de un identificador de
// PostgreSQL (63); Oracle 12.2 o posterior admite 128.
const maxTriggerName = 63

// ImmutableColumnsSQL devuelve, para el dialecto d, las sentencias que crean (o recrean) el
// disparador que rechaza con error todo UPDATE de table que cambie la clave key o alguna de las
// columnas cols. La comparación es segura frente a NULL: pasar de NULL a un valor o de un valor a
// NULL también cuenta como cambio. El mensaje del error es «sqlrepo: immutable column
// <tabla>.<columna>».
//
// key es la clave primaria de la tabla, de una columna. Siempre queda protegida: SQL Server no
// tiene disparadores por fila y empareja las filas de inserted y deleted por ella.
//
// Las sentencias primero eliminan el disparador si existe y luego lo crean, así que cambiar la
// lista de columnas es escribir otra migración con la lista nueva. Con cols vacía sólo se elimina
// el disparador (la clave deja de estar protegida). Cada sentencia se ejecuta por separado, sin
// DELIMITER; las de Oracle y MySQL son bloques compuestos (BEGIN ... END). En MySQL con registro
// binario (el valor por defecto), crear un disparador exige SUPER al usuario o
// log_bin_trust_function_creators=1 en el servidor; si no, falla con el error 1419.
//
// Columnas que no se pueden comparar con «<>» (LOB de Oracle, text/ntext/image de SQL Server) no
// se admiten. En SQL Server y MySQL la comparación de texto sigue la intercalación de la columna:
// con una intercalación insensible a mayúsculas, cambiar «a» por «A» no se detecta. En SQL Server
// una permuta de claves en una sola sentencia (la fila 1 pasa a 2 y la 2 a 1) no se detecta. El
// nombre del disparador no puede pasar de 63 caracteres.
func ImmutableColumnsSQL(d Dialect, table, key string, cols []string) ([]string, error) {
	if err := checkIdent("table", table); err != nil {
		return nil, err
	}
	if err := checkIdent("column", key); err != nil {
		return nil, err
	}
	if n := len(ImmutableTriggerName(table)); n > maxTriggerName {
		return nil, fmt.Errorf("sqlrepo: trigger name %q has %d characters (max %d)", ImmutableTriggerName(table), n, maxTriggerName)
	}
	all := []string{key}
	for _, c := range cols {
		if err := checkIdent("column", c); err != nil {
			return nil, err
		}
		if !containsFold(all, c) {
			all = append(all, c)
		}
	}
	trg, t := d.Quote(ImmutableTriggerName(table)), d.Quote(table)
	msg := func(c string) string { return "sqlrepo: immutable column " + table + "." + c }
	drop := len(cols) == 0

	switch d.Name() {
	case "postgres":
		stmts := []string{fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON %s", trg, t)}
		if drop {
			return append(stmts, fmt.Sprintf("DROP FUNCTION IF EXISTS %s()", trg)), nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "CREATE OR REPLACE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$\nBEGIN\n", trg)
		for _, c := range all {
			q := d.Quote(c)
			fmt.Fprintf(&b, "  IF NEW.%s IS DISTINCT FROM OLD.%s THEN RAISE EXCEPTION '%s'; END IF;\n", q, q, msg(c))
		}
		b.WriteString("  RETURN NEW;\nEND\n$$")
		return append(stmts, b.String(),
			fmt.Sprintf("CREATE TRIGGER %s BEFORE UPDATE ON %s FOR EACH ROW EXECUTE FUNCTION %s()", trg, t, trg)), nil

	case "sqlserver":
		stmts := []string{fmt.Sprintf("DROP TRIGGER IF EXISTS %s", trg)}
		if drop {
			return stmts, nil
		}
		k := d.Quote(key)
		var b strings.Builder
		fmt.Fprintf(&b, "CREATE TRIGGER %s ON %s AFTER UPDATE AS\nBEGIN\n  SET NOCOUNT ON;\n", trg, t)
		// Una clave cambiada deja filas de deleted sin pareja en inserted.
		fmt.Fprintf(&b, "  IF EXISTS (SELECT 1 FROM deleted o WHERE NOT EXISTS (SELECT 1 FROM inserted n WHERE n.%s = o.%s)) THROW 51000, N'%s', 1;\n", k, k, msg(key))
		for _, c := range all[1:] {
			q := d.Quote(c)
			fmt.Fprintf(&b, "  IF EXISTS (SELECT 1 FROM inserted n JOIN deleted o ON n.%s = o.%s WHERE %s) THROW 51000, N'%s', 1;\n",
				k, k, changed("n."+q, "o."+q), msg(c))
		}
		b.WriteString("END")
		return append(stmts, b.String()), nil

	case "oracle":
		if drop {
			return []string{fmt.Sprintf("BEGIN EXECUTE IMMEDIATE 'DROP TRIGGER %s'; EXCEPTION WHEN OTHERS THEN IF SQLCODE != -4080 THEN RAISE; END IF; END;", trg)}, nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "CREATE OR REPLACE TRIGGER %s BEFORE UPDATE ON %s FOR EACH ROW\nBEGIN\n", trg, t)
		for _, c := range all {
			q := d.Quote(c)
			fmt.Fprintf(&b, "  IF %s THEN RAISE_APPLICATION_ERROR(-20001, '%s'); END IF;\n", changed(":NEW."+q, ":OLD."+q), msg(c))
		}
		b.WriteString("END;")
		return []string{b.String()}, nil

	case "mysql":
		stmts := []string{fmt.Sprintf("DROP TRIGGER IF EXISTS %s", trg)}
		if drop {
			return stmts, nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "CREATE TRIGGER %s BEFORE UPDATE ON %s FOR EACH ROW\nBEGIN\n", trg, t)
		for _, c := range all {
			q := d.Quote(c)
			fmt.Fprintf(&b, "  IF NOT (NEW.%s <=> OLD.%s) THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = '%s'; END IF;\n", q, q, msg(c))
		}
		b.WriteString("END")
		return append(stmts, b.String()), nil

	case "sqlite":
		stmts := []string{fmt.Sprintf("DROP TRIGGER IF EXISTS %s", trg)}
		if drop {
			return stmts, nil
		}
		var b strings.Builder
		fmt.Fprintf(&b, "CREATE TRIGGER %s BEFORE UPDATE ON %s FOR EACH ROW\nBEGIN\n  SELECT CASE\n", trg, t)
		for _, c := range all {
			q := d.Quote(c)
			fmt.Fprintf(&b, "    WHEN NEW.%s IS NOT OLD.%s THEN RAISE(ABORT, '%s')\n", q, q, msg(c))
		}
		b.WriteString("  END;\nEND")
		return append(stmts, b.String()), nil
	}
	return nil, fmt.Errorf("sqlrepo: immutable columns not supported for dialect %q", d.Name())
}

// ImmutableColumns devuelve el Run de una migración que aplica ImmutableColumnsSQL con el
// dialecto de la base de datos. Como todo Run, su código no forma parte del checksum: cambiar la
// lista de columnas es añadir otra migración con la lista nueva.
func ImmutableColumns(table, key string, cols ...string) (func(ctx context.Context, db *DB) error, error) {
	for _, c := range append([]string{table, key}, cols...) {
		if err := checkIdent("identifier", c); err != nil {
			return nil, err
		}
	}
	return func(ctx context.Context, db *DB) error {
		stmts, err := ImmutableColumnsSQL(db.Dialect(), table, key, cols)
		if err != nil {
			return err
		}
		for _, s := range stmts {
			if _, err := db.ExecContext(ctx, s); err != nil {
				return fmt.Errorf("sqlrepo: immutable columns of %s: %w; statement: %s", table, err, s)
			}
		}
		return nil
	}, nil
}

// changed es la comparación segura frente a NULL de los motores sin IS DISTINCT FROM.
func changed(n, o string) string {
	return fmt.Sprintf("(%s <> %s OR (%s IS NULL AND %s IS NOT NULL) OR (%s IS NOT NULL AND %s IS NULL))", n, o, n, o, n, o)
}

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
