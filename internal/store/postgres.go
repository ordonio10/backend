
package store


import (
    "context"
    "time"
    "github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func InitDB(dsn string) error {
    ctx := context.Background()
    pool, err := pgxpool.New(ctx, dsn)
    if err != nil { return err }
    db = pool
    return db.Ping(ctx)
}

func SavePosition(imei string, ts time.Time, lat, lon, speed float64) error {
    _, err := db.Exec(context.Background(),
        `INSERT INTO devices (imei) VALUES ($1) ON CONFLICT DO NOTHING`,
        imei,
    )
    if err != nil { return err }

    _, err = db.Exec(context.Background(),
        `INSERT INTO positions (device_id, ts, latitude, longitude, speed)
         VALUES ((SELECT id FROM devices WHERE imei=$1), $2, $3, $4, $5)`,
        imei, ts, lat, lon, speed,
    )
    return err
}
