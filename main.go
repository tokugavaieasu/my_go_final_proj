package main

import (
	"log"
	"os"
	"github.com/tokugavaieasu/my_go_final_proj/pkg/db"
	"github.com/tokugavaieasu/my_go_final_proj/pkg/server"
)


func main() {
	dbFile := "scheduler.db"
	if envFile := os.Getenv("TODO_DBFILE"); envFile != "" {
		dbFile = envFile
	}
	if err := db.Init(dbFile); err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer db.DB.Close()
	if err := server.Run("./web"); err != nil {
		log.Fatal(err)
	}
}