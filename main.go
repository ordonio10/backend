package main

import (
    "log"
    "os"

    "backend/internal"
    "github.com/gin-gonic/gin"
)

func main() {

    if err := internal.InitDB(os.Getenv("DATABASE_URL")); err != nil {
        log.Fatal(err)
    }

    if err := internal.InitRedis(os.Getenv("REDIS_URL")); err != nil {
        log.Fatal(err)
    }

    go internal.StartGT06Server()

    r := gin.Default()

    r.POST("/ingest", internal.HandleIngest)
    r.GET("/devices/:imei/last", internal.HandleGetLast)

    log.Println("API rodando na porta :8080")
    r.Run(":8080")
}
