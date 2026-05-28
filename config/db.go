package config

import (
	"fmt"
	"log"
	"os"

	"github.com/Alfeus22/Tiket-go/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Variabel DB global agar bisa dipanggil dari Repository manapun
var DB *gorm.DB

func ConnectDB() {
	// 1. Load file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan env system")
	}

	// 2. Ambil data dari .env
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	// 3. Susun Data Source Name (DSN) untuk PostgreSQL
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Jakarta",
		host, user, password, dbName, port)

	// 4. Buka koneksi ke PostgreSQL memakai GORM
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database PostgreSQL:", err)
	}

	log.Println("Berhasil terhubung ke database PostgreSQL!")

	// 5. AUTO MIGRATION
	// GORM otomatis mendeteksi struct-mu dan membuat tabel beserta relasinya di SQL
	err = database.AutoMigrate(&models.User{}, &models.Tiket{}, &models.Booking{}, &models.Events{})
	if err != nil {
		log.Fatal("Gagal melakukan otomatisasi migrasi tabel:", err)
	}
	log.Println("Database Migration Sukses: Tabel otomatis diperbarui!")

	// Masukkan ke variabel global
	DB = database
}
