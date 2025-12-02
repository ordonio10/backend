package internal

import (
    "backend/internal/api"
    "backend/internal/store"
    "backend/internal/ingest"
)

var (
    InitDB          = store.InitDB
    InitRedis       = store.InitRedis
    SavePosition    = store.SavePosition
    HandleIngest    = api.HandleIngest
    HandleGetLast   = api.HandleGetLast
    StartGT06Server = ingest.StartGT06Server
)
