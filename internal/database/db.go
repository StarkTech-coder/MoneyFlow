package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time" // time paketini ekledik

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func ConnectDB() {
	_ = godotenv.Load()

	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, pass, host, port, name)

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		log.Fatal("Unable to parse config:", err)
	}

	DB, err = pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}

	log.Println("Database connection established")
}

func InitSchema() {
	var err error
	// 5 defa deneme yapacak
	for i := 0; i < 5; i++ {
		_, err = DB.Exec(context.Background(), `
			CREATE TABLE IF NOT EXISTS users (
				id SERIAL PRIMARY KEY,
				name TEXT NOT NULL,
				email TEXT UNIQUE NOT NULL,
				password TEXT NOT NULL,
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			);

			CREATE TABLE IF NOT EXISTS income (
				id SERIAL PRIMARY KEY,
				user_id INT REFERENCES users(id) ON DELETE CASCADE,
				amount NUMERIC NOT NULL,
				source TEXT NOT NULL
			);

			CREATE TABLE IF NOT EXISTS expense (
				id SERIAL PRIMARY KEY,
				user_id INT REFERENCES users(id) ON DELETE CASCADE,
				amount NUMERIC NOT NULL,
				category TEXT NOT NULL
			);
		`)

		if err == nil {
			log.Println("Tables created / verified")
			return // Başarılı oldu, fonksiyondan çık
		}

		log.Printf("Schema creation failed, retrying (%d/5)... error: %v", i+1, err)
		time.Sleep(2 * time.Second) // 2 saniye bekle ve tekrar dene
	}

	// Eğer 5 denemede de başarılı olamadıysa uygulamayı durdur
	log.Fatal("Could not create schema after 5 attempts:", err)
}
