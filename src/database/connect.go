package database

import (
	"database/sql"
	"fmt"
	"verkaeuferportal-backend/src/generic"

	_ "github.com/microsoft/go-mssqldb"
)

func Connect() (*sql.DB, error) {

	connString := fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s;encrypt=true", generic.DBserver, generic.DBport, generic.DBdatabase, generic.DBIdUser, generic.DBpassword)

	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		return nil, fmt.Errorf("Could not open database connection: %v", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Could not ping database: %v", err)
	}

	return db, nil
}
