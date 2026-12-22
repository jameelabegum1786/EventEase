package config

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"eventease/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var validDBNamePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// Config holds database and server configuration values.
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	ServerPort string
}

// LoadEnvFile reads key=value pairs from a .env file into process environment variables.
// Existing environment variables are preserved. Missing .env files are ignored safely.
func LoadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to open env file %q: %w", filename, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNum := 1; scanner.Scan(); lineNum++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Strip optional "export " prefix.
		line = strings.TrimPrefix(line, "export ")

		sepIdx := strings.Index(line, "=")
		if sepIdx <= 0 {
			return fmt.Errorf("invalid line %d in %s: missing '=' separator", lineNum, filename)
		}

		key := strings.TrimSpace(line[:sepIdx])
		val := strings.TrimSpace(line[sepIdx+1:])

		if len(val) >= 2 {
			if (strings.HasPrefix(val, `"`) && strings.HasSuffix(val, `"`)) ||
				(strings.HasPrefix(val, `'`) && strings.HasSuffix(val, `'`)) {
				val = val[1 : len(val)-1]
			}
		}

		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				if err := os.Setenv(key, val); err != nil {
					return fmt.Errorf("failed to set env var %q: %w", key, err)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read env file %q: %w", filename, err)
	}
	return nil
}

// LoadConfig loads configuration from .env (if present) and environment variables.
func LoadConfig() (Config, error) {
	if err := LoadEnvFile(".env"); err != nil {
		return Config{}, err
	}

	cfg := Config{
		DBHost:     getEnvOrDefault("DB_HOST", "localhost"),
		DBPort:     getEnvOrDefault("DB_PORT", "5432"),
		DBUser:     getEnvOrDefault("DB_USER", "postgres"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     getEnvOrDefault("DB_NAME", "eventease_db"),
		DBSSLMode:  getEnvOrDefault("DB_SSLMODE", "disable"),
		ServerPort: getEnvOrDefault("SERVER_PORT", "8080"),
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

// escapeDSNValue escapes backslashes and single quotes for libpq key=value DSN strings.
func escapeDSNValue(val string) string {
	val = strings.ReplaceAll(val, `\`, `\\`)
	val = strings.ReplaceAll(val, `'`, `\'`)
	return "'" + val + "'"
}

// DSN builds a PostgreSQL connection string for the requested database name.
func (c Config) DSN(dbName string) string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		escapeDSNValue(c.DBHost),
		escapeDSNValue(c.DBUser),
		escapeDSNValue(c.DBPassword),
		escapeDSNValue(dbName),
		escapeDSNValue(c.DBPort),
		escapeDSNValue(c.DBSSLMode),
	)
}

func isValidDBIdentifier(name string) bool {
	return validDBNamePattern.MatchString(name)
}

// ConnectDatabase ensures the target database exists, connects via GORM, and runs AutoMigrate.
func ConnectDatabase(cfg Config) (*gorm.DB, error) {
	if !isValidDBIdentifier(cfg.DBName) {
		return nil, fmt.Errorf("invalid DB_NAME %q: use only letters, numbers, and underscores starting with a letter or underscore", cfg.DBName)
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	// Step 1: Connect to the default PostgreSQL database ("postgres").
	adminDB, err := gorm.Open(postgres.Open(cfg.DSN("postgres")), gormConfig)
	if err != nil {
		return nil, formatDBError("connect to default PostgreSQL database 'postgres'", err)
	}

	adminSQLDB, err := adminDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to access underlying sql.DB for postgres: %w", err)
	}
	if err := adminSQLDB.Ping(); err != nil {
		_ = adminSQLDB.Close()
		return nil, formatDBError("ping PostgreSQL server on database 'postgres'", err)
	}
	log.Printf("[DB] Connected to PostgreSQL server (%s:%s) using default database 'postgres'.", cfg.DBHost, cfg.DBPort)

	// Step 2: Check whether target database already exists.
	var exists bool
	checkQuery := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)"
	if err := adminSQLDB.QueryRow(checkQuery, cfg.DBName).Scan(&exists); err != nil {
		_ = adminSQLDB.Close()
		return nil, fmt.Errorf("failed to check if database %q exists: %w", cfg.DBName, err)
	}

	// Step 3: Create the database automatically if missing; otherwise reuse it.
	if !exists {
		createQuery := fmt.Sprintf(`CREATE DATABASE "%s"`, cfg.DBName)
		if _, err := adminSQLDB.Exec(createQuery); err != nil {
			_ = adminSQLDB.Close()
			return nil, fmt.Errorf("failed to create database %q: %w", cfg.DBName, err)
		}
		log.Printf("[DB] Database %q did not exist and was created automatically.", cfg.DBName)
	} else {
		log.Printf("[DB] Database %q already exists. Reusing existing database.", cfg.DBName)
	}

	// Close the temporary connection to the default "postgres" database.
	if err := adminSQLDB.Close(); err != nil {
		log.Printf("[DB] Warning: failed to close temporary postgres connection: %v", err)
	}

	// Step 4: Connect to the target application database.
	appDB, err := gorm.Open(postgres.Open(cfg.DSN(cfg.DBName)), gormConfig)
	if err != nil {
		return nil, formatDBError(fmt.Sprintf("connect to database %q", cfg.DBName), err)
	}

	appSQLDB, err := appDB.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to access underlying sql.DB for %q: %w", cfg.DBName, err)
	}
	if err := appSQLDB.Ping(); err != nil {
		return nil, formatDBError(fmt.Sprintf("ping database %q", cfg.DBName), err)
	}

	// Configure reasonable connection pool settings.
	appSQLDB.SetMaxIdleConns(10)
	appSQLDB.SetMaxOpenConns(50)
	appSQLDB.SetConnMaxLifetime(time.Hour)

	log.Printf("[DB] Successfully connected to database %q.", cfg.DBName)

	// Step 5: Automatically migrate the Event schema without dropping existing data.
	if err := appDB.AutoMigrate(&models.Event{}); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate events table: %w", err)
	}
	log.Println("[DB] AutoMigrate completed successfully for table 'events'.")

	return appDB, nil
}

// SeedSampleEvents inserts 3 sample events only when the events table is empty.
func SeedSampleEvents(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Event{}).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to count existing events: %w", err)
	}

	if count > 0 {
		log.Printf("[DB] Table 'events' already contains %d event(s). Skipping sample data seeding.", count)
		return nil
	}

	sampleEvents := []models.Event{
		{
			Title:       "AI Technology Conference",
			Description: "A conference about Artificial Intelligence, generative models, and emerging technologies.",
			Location:    "Hyderabad",
			EventDate:   time.Date(2027, 1, 15, 10, 0, 0, 0, time.UTC),
			Category:    "Technology",
			Capacity:    200,
			Price:       499.00,
		},
		{
			Title:       "Web Development Workshop",
			Description: "Hands-on workshop covering modern Go REST APIs, PostgreSQL, and frontend integration.",
			Location:    "Vijayawada",
			EventDate:   time.Date(2027, 2, 10, 9, 30, 0, 0, time.UTC),
			Category:    "Workshop",
			Capacity:    80,
			Price:       299.00,
		},
		{
			Title:       "Startup Innovation Summit",
			Description: "Connect with founders, engineers, and investors exploring scalable product innovation.",
			Location:    "Bengaluru",
			EventDate:   time.Date(2027, 3, 22, 11, 0, 0, 0, time.UTC),
			Category:    "Business",
			Capacity:    350,
			Price:       999.00,
		},
	}

	if err := db.Create(&sampleEvents).Error; err != nil {
		return fmt.Errorf("failed to seed sample events: %w", err)
	}

	log.Printf("[DB] Inserted %d sample events into empty 'events' table.", len(sampleEvents))
	return nil
}

func formatDBError(action string, err error) error {
	msg := err.Error()
	if strings.Contains(msg, "28P01") || strings.Contains(strings.ToLower(msg), "password authentication failed") {
		return fmt.Errorf("failed to %s: authentication failed (check DB_USER and DB_PASSWORD in .env): %w", action, err)
	}
	return fmt.Errorf("failed to %s: %w", action, err)
}

