package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func mustStartPostgresContainer() (func(context.Context, ...testcontainers.TerminateOption) error, error) {
	const (
		dbName = "database"
		dbUser = "user"
		dbPwd  = "password"
	)

	dbContainer, err := postgres.Run(
		context.Background(),
		"postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPwd),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		return nil, err
	}

	dbHost, err := dbContainer.Host(context.Background())
	if err != nil {
		dbContainer.Terminate(context.Background())
		return nil, err
	}

	dbPort, err := dbContainer.MappedPort(context.Background(), "5432/tcp")
	if err != nil {
		dbContainer.Terminate(context.Background())
		return nil, err
	}

	env := map[string]string{
		"BLUEPRINT_DB_DATABASE": dbName,
		"BLUEPRINT_DB_USERNAME": dbUser,
		"BLUEPRINT_DB_PASSWORD": dbPwd,
		"BLUEPRINT_DB_HOST":     dbHost,
		"BLUEPRINT_DB_PORT":     dbPort.Port(),
		"BLUEPRINT_DB_SCHEMA":   "public",
	}

	for key, value := range env {
		if err := os.Setenv(key, value); err != nil {
			dbContainer.Terminate(context.Background())
			return nil, fmt.Errorf("set environment variable %s: %w", key, err)
		}
	}

	return dbContainer.Terminate, nil
}

func TestMain(m *testing.M) {
	teardown, err := mustStartPostgresContainer()
	if err != nil {
		log.Fatalf("could not start postgres container: %v", err)
	}

	code := m.Run()

	if err := teardown(context.Background()); err != nil {
		log.Printf("could not teardown postgres container: %v", err)
		code = 1
	}

	os.Exit(code)
}

func TestNew(t *testing.T) {
	srv := New()

	if srv == nil {
		t.Fatal("New() returned nil")
	}

	if srv.DB() == nil {
		t.Fatal("New() returned a nil database connection")
	}
}

func TestHealth(t *testing.T) {
	srv := New()

	stats := srv.Health()

	if stats["status"] != "up" {
		t.Fatalf("expected status to be up, got %s", stats["status"])
	}

	if _, ok := stats["error"]; ok {
		t.Fatal("expected error not to be present")
	}

	if stats["message"] != "Database connection is healthy" {
		t.Fatalf("unexpected health message: %s", stats["message"])
	}
}

func TestZZClose(t *testing.T) {
	srv := New()

	if err := srv.Close(); err != nil {
		t.Fatalf("expected Close() to return nil, got %v", err)
	}
}
