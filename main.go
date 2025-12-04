package main

import (
    "fmt"
    "log"

    "github.com/Subomi7/chat-server/pkg/config"
    "github.com/Subomi7/chat-server/pkg/db"
    "github.com/Subomi7/chat-server/internal/server"


)

func main() {
    cfg := config.LoadConfig()

    client, err := db.Connect(cfg.MongoURI)
    if err != nil {
        log.Fatal("Failed to connect to MongoDB:", err)
    }
    fmt.Println("Connected to MongoDB Atlas!", cfg.DBName, client.Database(cfg.DBName).Name())

    app := server.NewServer()
    server.Start(app, cfg.Port)

    // Later: pass `client` into repositories or websocket hub
}
