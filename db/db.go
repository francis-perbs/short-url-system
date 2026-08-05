package db

import (
	"context"
	"crypto/tls"
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

// Connect establishes a connection to the postgres database
func Connect(connectionString string) (*sql.DB, error) {
	db, err := sql.Open("pgx", connectionString)

	if err != nil {
		return nil, err
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Println("Connected to the database successfully.")

	return db, nil
}

// RedisConnect establishes a connection to the redis server
func RedisConnect(redisAddr, redisPassword string) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       1,
		// Protocol: 3,
		TLSConfig: &tls.Config{},
	})

	// Verify the connection
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	log.Println("Connected to redis")

	return rdb, nil
}
