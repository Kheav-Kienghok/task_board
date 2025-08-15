package database

import (
	"fmt"
	"log"
	"reflect"
	"time"

	"github.com/kheav-kienghok/task_board/internal/models"
)

type Migration struct {
	ID        uint `gorm:"primaryKey"`
	Version   int  `gorm:"unique"`
	Name      string
	CreatedAt time.Time
}

type MigrationRegistry struct {
	Models []interface{}
	Names  []string
}

// GetMigrationRegistry returns all models to be migrated
func GetMigrationRegistry() *MigrationRegistry {
	return &MigrationRegistry{
		Models: []interface{}{
			&models.User{},
			&models.Task{},
		},
		Names: []string{
			"users",
			"tasks",
		},
	}
}

func (d *Database) RunMigrations() error {
	// Create migrations table if it doesn't exist
	if err := d.DB.AutoMigrate(&Migration{}); err != nil {
		log.Printf("Failed to create migrations table: %v", err)
		return err
	}

	// Create PostgreSQL enum for task_status before migrating Task model
	if err := d.createTaskStatusEnum(); err != nil {
		return fmt.Errorf("failed to ensure task_status enum: %w", err)
	}

	registry := GetMigrationRegistry()

	// Get current migration version
	currentVersion := d.GetCurrentMigrationVersion()
	requiredVersion := len(registry.Models)

	if currentVersion < requiredVersion {
		log.Printf("Upgrading database from version %d to %d", currentVersion, requiredVersion)

		// Run migrations for new models only
		for i := currentVersion; i < requiredVersion; i++ {
			version := i + 1
			model := registry.Models[i]
			tableName := registry.Names[i]

			if err := d.runAutoMigration(version, model, tableName); err != nil {
				log.Printf("❌ Migration v%d failed: %v", version, err)
				return err
			}
		}

		log.Println("✅ All migrations completed successfully")
	} else {
		log.Println("Database is up to date (no migration needed)")
	}

	return nil
}

// createTaskStatusEnum ensures the task_status ENUM exists in PostgreSQL
func (d *Database) createTaskStatusEnum() error {
	sql := `
	DO $$ BEGIN
		IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_status') THEN
			CREATE TYPE task_status AS ENUM ('todo', 'in_progress', 'done', 'overdue');
		END IF;
	END $$;
	`
	return d.DB.Exec(sql).Error
}

// runAutoMigration automatically migrates a model and records it
func (d *Database) runAutoMigration(version int, model interface{}, tableName string) error {
	modelName := getModelName(model)
	migrationName := fmt.Sprintf("create_%s_table", tableName)

	log.Printf("📝 Running migration v%d: Create %s table", version, modelName)

	// Run the actual migration
	if err := d.DB.AutoMigrate(model); err != nil {
		return fmt.Errorf("failed to migrate %s: %w", modelName, err)
	}

	// Record the migration
	migration := Migration{
		Version:   version,
		Name:      migrationName,
		CreatedAt: time.Now(),
	}

	if err := d.DB.Create(&migration).Error; err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	log.Printf("✅ Migration v%d completed: %s", version, migrationName)
	return nil
}

// getModelName extracts the model name from interface{}
func getModelName(model interface{}) string {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	return modelType.Name()
}

// GetCurrentMigrationVersion returns the current migration version
func (d *Database) GetCurrentMigrationVersion() int {
	var lastMigration Migration
	result := d.DB.Order("version desc").First(&lastMigration)

	if result.Error != nil {
		return 0
	}

	return lastMigration.Version
}

// NeedsMigration checks if migrations are needed
func (d *Database) NeedsMigration() bool {
	registry := GetMigrationRegistry()
	currentVersion := d.GetCurrentMigrationVersion()
	return currentVersion < len(registry.Models)
}

// ListMigrations shows all applied migrations
func (d *Database) ListMigrations() ([]Migration, error) {
	var migrations []Migration
	err := d.DB.Order("version asc").Find(&migrations).Error
	return migrations, err
}

// RollbackLastMigration rolls back the last migration (use with caution)
func (d *Database) RollbackLastMigration() error {
	var lastMigration Migration
	if err := d.DB.Order("version desc").First(&lastMigration).Error; err != nil {
		return fmt.Errorf("no migrations to rollback: %w", err)
	}

	log.Printf("Rolling back migration v%d: %s", lastMigration.Version, lastMigration.Name)

	// Delete the migration record
	if err := d.DB.Delete(&lastMigration).Error; err != nil {
		return fmt.Errorf("failed to delete migration record: %w", err)
	}

	log.Printf("Rolled back migration v%d", lastMigration.Version)
	return nil
}

func (d *Database) ForceMigration() error {
	log.Println("🔄 Force running all migrations...")

	// Drop migrations table to start fresh
	d.DB.Migrator().DropTable(&Migration{})

	return d.RunMigrations()
}
