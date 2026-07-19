package database

import (
	"database/sql"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Conn   *sql.DB
	Client *gorm.DB
}

func Open(dsn string) (*Database, error) {
	client, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction:   true,
		DisableNestedTransaction: true,
		PrepareStmt:              true,
	})
	if err != nil {
		return nil, err
	}

	conn, err := client.DB()
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(100)
	conn.SetMaxIdleConns(10)
	conn.SetConnMaxLifetime(time.Hour)

	return &Database{
		Conn:   conn,
		Client: client,
	}, nil
}
