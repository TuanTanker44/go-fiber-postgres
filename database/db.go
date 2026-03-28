package database

import (
	"log"
)

func ConnectDB() {
	db, err := storage.NewConnection(config)
	if err != nil {
		log.Fatal("Failed to connect to database")
	}
	return db
}