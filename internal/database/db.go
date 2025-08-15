package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// GlobalDB is the global database instance
var GlobalDB *Database

type Database struct {
	DB *gorm.DB
}

// InitDB initializes the global database connection
func InitDB(databaseURL string) error {
	GlobalDB = NewDatabase()
	return GlobalDB.Connect(databaseURL)
}

func NewDatabase() *Database {
	return &Database{}
}

func (d *Database) Connect(databaseURL string) error {

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Printf("❌ Failed to connect to database: %v", err)
		return err
	}

	d.DB = db
	log.Println("Successfully connected to the database")

	// // Run version-controlled migrations instead of AutoMigrate
	// if err := d.RunMigrations(); err != nil {
	// 	log.Printf("❌ Migration failed: %v", err)
	// 	return err
	// }

	return nil
}

func (d *Database) GetDB() *gorm.DB {
	return d.DB
}

func (d *Database) Close() error {
	if d.DB == nil {
		return nil
	}

	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// CloseDB closes the global database connection
func CloseDB() error {
	if GlobalDB == nil {
		return nil
	}
	if err := GlobalDB.Close(); err != nil {
		log.Printf("Error closing database: %v", err)
		return err
	}
	log.Println("Database connection closed successfully")
	return nil
}
