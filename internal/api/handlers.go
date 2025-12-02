package api

import (
    "net/http"
    "time"

    "backend/internal/store"
    "github.com/gin-gonic/gin"
)

type Payload struct {
    IMEI  string  `json:"imei"`
    Lat   float64 `json:"lat"`
    Lon   float64 `json:"lon"`
    Speed float64 `json:"speed"`
}

func HandleIngest(c *gin.Context) {
    var p Payload

    if err := c.ShouldBindJSON(&p); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
        return
    }

    if err := store.SavePosition(
        p.IMEI,
        time.Now().UTC(),
        p.Lat,
        p.Lon,
        p.Speed,
    ); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "save failed"})
        return
    }

    c.JSON(200, gin.H{"status": "ok"})
}

func HandleGetLast(c *gin.Context) {
    c.JSON(200, gin.H{"message": "not implemented"})
}
