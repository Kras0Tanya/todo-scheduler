package main

import (
	"log"

	"github.com/Kras0Tanya/todo-scheduler/pkg/db"
	"github.com/Kras0Tanya/todo-scheduler/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := server.Run(db.GetDB()); err != nil {
		log.Fatal(err)
	}
}
