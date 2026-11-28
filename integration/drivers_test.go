package integration

// Los drivers de los motores, importados en blanco en un fichero propio para que vaya a los dos
// lados de la separación: pkg/testing/enginetest no los importa y cada integration/ los registra.
import (
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/sijms/go-ora/v2"
)
