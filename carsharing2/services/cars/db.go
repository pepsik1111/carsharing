package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

func dbConnect() *sql.DB {
	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", "host=postgres port=5432 user=postgres password=277353 dbname=Go sslmode=disable")
		if err != nil {
			fmt.Printf("❌ Attempt %d: Failed to connect to database: %v\n", i+1, err)
			time.Sleep(5 * time.Second)
			continue
		}

		err = db.Ping()
		if err != nil {
			fmt.Printf("❌ Attempt %d: Failed to ping database: %v\n", i+1, err)
			db.Close()
			time.Sleep(5 * time.Second)
			continue
		}

		fmt.Println("✅ Connected to database successfully! After: ", i, "trying")
		break
	}

	if err != nil {
		panic("❌ Could not connect to database after 10 attempts")
	}

	return db
}
