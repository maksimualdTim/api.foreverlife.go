package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"

	"api.foreverlire.pro/internal/migration/legacy"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	legacyDSN := os.Getenv("DATABASE_DSN_UZ")
	if legacyDSN == "" {
		log.Fatal("DATABASE_DSN_UZ is required")
	}

	postgresDSN := os.Getenv("DATABASE_URL")
	if postgresDSN == "" {
		log.Fatal("DATABASE_URL is required")
	}

	legacyDB, err := sql.Open("mysql", legacyDSN)
	if err != nil {
		log.Fatalf("open legacy mysql: %v", err)
	}
	defer legacyDB.Close()

	if err := legacyDB.PingContext(ctx); err != nil {
		log.Fatalf("ping legacy mysql: %v", err)
	}

	postgresDB, err := sql.Open("pgx", postgresDSN)
	if err != nil {
		log.Fatalf("open postgres: %v", err)
	}
	defer postgresDB.Close()

	if err := postgresDB.PingContext(ctx); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}

	importer := legacy.NewImporter(
		legacyDB,
		postgresDB,
		log.Default(),
	)

	report, err := importer.Run(ctx)
	if err != nil {
		log.Fatalf("legacy import failed: %v", err)
	}

	log.Printf(
		"legacy import completed: users=%d tree_nodes=%d roots=%d upgrade_volume=%s",
		report.UsersUpdated,
		report.TreeNodes,
		report.Roots,
		report.TotalOwnUpgradeVolume.StringFixed(2),
	)
}
