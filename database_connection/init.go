package database_connection

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/AR-Proactive/workflows-api/config"
)

var (
	once sync.Once
)

func InitDB(cfg config.Config, DB *sql.DB) *sql.DB {
	once.Do(func() {
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
		var err error
		DB, err = sql.Open("mysql", dsn)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}

		err = DB.Ping()
		if err != nil {
			log.Fatalf("Failed to ping database: %v", err)
		}
		log.Println("Database connection established")

		_, err = DB.Exec("SET SESSION group_concat_max_len = 1000000;")
		if err != nil {
			log.Fatalf("Failed to set group_concat_max_len: %v", err)
		}
		log.Println("Session group_concat_max_len set to 1000000")

		_, err = DB.Exec("SET SESSION sql_mode=(SELECT REPLACE(@@sql_mode, 'ONLY_FULL_GROUP_BY', ''));")
		if err != nil {
			log.Fatalf("Failed to disable ONLY_FULL_GROUP_BY: %v", err)
		}
		log.Println("Session sql_mode updated to disable ONLY_FULL_GROUP_BY")
	})

	DB.SetConnMaxLifetime(5 * time.Minute)
	DB.SetMaxIdleConns(3)
	DB.SetMaxOpenConns(10)

	return DB
}
