package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/joho/godotenv/autoload"
)

type Service interface {
	Health() map[string]string
	Close() error
	DB() *sql.DB
}

type service struct {
	db *sql.DB
}

var (
	dbInstance *service
	dbOnce     sync.Once
	dbErr      error
)

func New() Service {
	dbOnce.Do(func() {
		database := os.Getenv("BLUEPRINT_DB_DATABASE")
		username := os.Getenv("BLUEPRINT_DB_USERNAME")
		password := os.Getenv("BLUEPRINT_DB_PASSWORD")
		host := os.Getenv("BLUEPRINT_DB_HOST")
		port := os.Getenv("BLUEPRINT_DB_PORT")
		schema := os.Getenv("BLUEPRINT_DB_SCHEMA")

		if database == "" || username == "" || password == "" ||
			host == "" || port == "" || schema == "" {
			dbErr = fmt.Errorf("database configuration is incomplete")
			return
		}

		params := url.Values{}
		params.Set("sslmode", "require")
		params.Set("search_path", schema)

		connStr := url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(username, password),
			Host:     net.JoinHostPort(host, port),
			Path:     database,
			RawQuery: params.Encode(),
		}

		db, err := sql.Open("pgx", connStr.String())
		if err != nil {
			dbErr = fmt.Errorf("open database connection: %w", err)
			return
		}

		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(30 * time.Minute)
		db.SetConnMaxIdleTime(5 * time.Minute)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			db.Close()
			dbErr = fmt.Errorf("ping database: %w", err)
			return
		}

		dbInstance = &service{db: db}
	})

	if dbErr != nil {
		log.Fatalf("database initialization failed: %v", dbErr)
	}

	return dbInstance
}

func (s *service) DB() *sql.DB {
	return s.db
}

func (s *service) Health() map[string]string {
	stats := make(map[string]string)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := s.db.PingContext(ctx); err != nil {
		stats["status"] = "down"
		stats["error"] = "database connection unavailable"
		log.Printf("Database health check failed: %v", err)
		return stats
	}

	stats["status"] = "up"
	stats["message"] = "Database connection is healthy"

	dbStats := s.db.Stats()
	stats["open_connections"] = strconv.Itoa(dbStats.OpenConnections)
	stats["in_use"] = strconv.Itoa(dbStats.InUse)
	stats["idle"] = strconv.Itoa(dbStats.Idle)
	stats["wait_count"] = strconv.FormatInt(dbStats.WaitCount, 10)
	stats["wait_duration"] = dbStats.WaitDuration.String()
	stats["max_idle_closed"] = strconv.FormatInt(dbStats.MaxIdleClosed, 10)
	stats["max_lifetime_closed"] = strconv.FormatInt(dbStats.MaxLifetimeClosed, 10)

	if dbStats.OpenConnections > 8 {
		stats["message"] = "The database connection pool is under heavy load."
	}

	return stats
}

func (s *service) Close() error {
	log.Println("Closing database connection")
	return s.db.Close()
}
