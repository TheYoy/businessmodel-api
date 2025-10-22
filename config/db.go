package config

import (
    "database/sql"
    "fmt"
    "os"

    _ "github.com/denisenkom/go-mssqldb"
)

var DB *sql.DB

func ConnectDB() error {
    connString := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
        os.Getenv("DB_USER"),
        os.Getenv("DB_PASS"),
        os.Getenv("DB_HOST"),
        os.Getenv("DB_PORT"),
        os.Getenv("DB_NAME"),
    )

    db, err := sql.Open("sqlserver", connString)
    if err != nil {
        return err
    }

    if err = db.Ping(); err != nil {
        return err
    }

    DB = db
    fmt.Println("✅ Connected to MSSQL successfully")
    return nil
}