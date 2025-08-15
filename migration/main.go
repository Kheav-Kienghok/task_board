package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/kheav-kienghok/task_board/internal/database"
)

func main() {
	// CLI flags
	action := flag.String("action", "run", "Migration action: run, rollback, list, force")
	flag.Parse()

	// Load .env file from config folder
	if err := godotenv.Load("config/.env"); err != nil {
		log.Fatalf("❌ Error loading .env file: %v", err)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL not set in config/.env")
	}

	// Initialize database connection
	db := database.NewDatabase()
	if err := db.Connect(dbURL); err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Perform action
	switch *action {
	case "run":
		if db.NeedsMigration() {
			if err := db.RunMigrations(); err != nil {
				log.Fatalf("❌ Migration failed: %v", err)
			}
		} else {
			log.Println("✅ No migrations needed")
		}

	case "rollback":
		if err := db.RollbackLastMigration(); err != nil {
			log.Fatalf("❌ Rollback failed: %v", err)
		}

	case "list":
		migs, err := db.ListMigrations()
		if err != nil {
			log.Fatalf("❌ Failed to list migrations: %v", err)
		}
		for _, m := range migs {
			fmt.Printf("v%d - %s (%s)\n", m.Version, m.Name, m.CreatedAt)
		}

	case "force":
		if err := db.ForceMigration(); err != nil {
			log.Fatalf("❌ Force migration failed: %v", err)
		}

	default:
		panic("Unknown action. Use: run, rollback, list, force")
	}

	// Close DB connection
	if err := db.Close(); err != nil {
		log.Printf("Error closing DB: %v", err)
	}
}
