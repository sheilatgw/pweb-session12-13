package main

import (
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

func connectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=true"

	var err error

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Database configuration failed:", err)
	}

	// Connection pool configuration.
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	// Verify database connection.
	if err := db.Ping(); err != nil {
		log.Fatal("Database connection failed:", err)
	}

	log.Println("Database connected successfully.")
}

// mysqlErrNo returns the MySQL error number inside err.
// Returns 0 if the error is not a MySQL error.
//
// 1062 = Duplicate entry (UNIQUE constraint)
// 1452 = Foreign key constraint failure
func mysqlErrNo(err error) uint16 {
	var me *mysql.MySQLError

	if errors.As(err, &me) {
		return me.Number
	}

	return 0
}
