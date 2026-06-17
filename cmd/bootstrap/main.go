package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/abdulanzil/clickhouse-order-analytics/internal/config"
)

const schemaPath = "migrations/schema.sql"

func main() {
	cfg := config.Load()

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr:        []string{cfg.ClickHouseAddr},
		Auth:        clickhouse.Auth{Username: cfg.Username, Password: cfg.Password},
		DialTimeout: 30 * time.Second,
	})
	if err != nil {
		log.Fatalf("connect to clickhouse: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	for _, statement := range readSchemaStatements() {
		if err := conn.Exec(ctx, statement); err != nil {
			log.Fatalf("apply schema statement: %v", err)
		}
	}
	log.Println("schema applied")
}

func readSchemaStatements() []string {
	contents, err := os.ReadFile(schemaPath)
	if err != nil {
		log.Fatalf("read schema file: %v", err)
	}

	var statements []string
	for _, part := range strings.Split(string(contents), ";") {
		statement := strings.TrimSpace(part)
		if statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}
