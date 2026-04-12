package main

import (
	"fmt"
	"log"

	db "github.com/jamesfulreader/bloggo"
	"github.com/jamesfulreader/bloggo/internal/config"
	sqlc "github.com/jamesfulreader/bloggo/internal/db/sqlc"
	"github.com/jamesfulreader/bloggo/internal/handler"
	"github.com/jamesfulreader/bloggo/internal/router"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect to Database
	conn, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer conn.Close()
	fmt.Println("✅ Connected to PostgreSQL!")

	// 3. Initialize Handlers
	queries := sqlc.New(conn)
	postHandler := handler.NewPostHandler(queries)
	userHandler := handler.NewUserHandler(queries, "")

	// 4. Setup Router & Routes
	r := router.Setup(postHandler, userHandler)
	r.Run(cfg.Port)
}
