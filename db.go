package main

import (
    "log"
    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
)

var DB *gorm.DB

// initDB opens (or creates) the SQLite database file and runs migrations.
func initDB() {
    var err error
    DB, err = gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect database: %v", err)
    }
    // Auto-migrate the AlarmTask model (defined in task.go)
    if err = DB.AutoMigrate(&AlarmTask{}); err != nil {
        log.Fatalf("failed to migrate database: %v", err)
    }
    log.Println("database initialized")
}
