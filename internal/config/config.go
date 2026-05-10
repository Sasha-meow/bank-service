package config

import (
	"fmt"
	"os"
	"strconv"
)

type SMTPConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
}

type Config struct {
	ServerPort        string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPass            string
	DBName            string
	JWTSecret         string
	HMACSecret        string
	PGPPublicKeyPath  string
	PGPPrivateKeyPath string
	LogLevel          string
	BankMargin        float64
	SMTPConfig        *SMTPConfig
}

// Load загружает переменные окружения
func Load() *Config {
	return &Config{
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBPort:            getEnv("DB_PORT", "5432"),
		DBUser:            getEnv("DB_USER", "postgres"),
		DBPass:            getEnv("DB_PASS", "postgres"),
		DBName:            getEnv("DB_NAME", "bank_service"),
		JWTSecret:         getEnv("JWT_SECRET", "super-secret-key"),
		PGPPublicKeyPath:  getEnv("PGP_PUBLIC_KEY_PATH", "keys/public.asc"),
		PGPPrivateKeyPath: getEnv("PGP_PRIVATE_KEY_PATH", "keys/private.asc"),
		HMACSecret:        getEnv("HMAC_SECRET", "hmac-secret-key"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		BankMargin:        getEnvFloat("BANK_MARGIN", 5.0),
		SMTPConfig: &SMTPConfig{
			SMTPHost:     getEnv("SMTP_HOST", "smtp.gmail.com"),
			SMTPPort:     getEnvInt("SMTP_PORT", 587),
			SMTPUser:     getEnv("SMTP_USER", ""),
			SMTPPassword: getEnv("SMTP_PASSWORD", ""),
			SMTPFrom:     getEnv("SMTP_FROM", "noreply@bank.com"),
		},
	}
}

// getEnv считывает переменную окружения в строковом формате
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// getEnvInt считывает переменную окружения в формате числа
func getEnvInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}

// getEnvFloat считывает переменную окружения в формате float64
func getEnvFloat(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return fallback
}

// DBConnectionString возвращает ссылку для подключения к БД
func (config *Config) DBConnectionString() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPass, config.DBName)
}

// LoadPGPPublicKey читает публичный ключ из файла
func (config *Config) LoadPGPPublicKey() (string, error) {
	data, err := os.ReadFile(config.PGPPublicKeyPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// LoadPGPPrivateKey читает приватный ключ из файла
func (config *Config) LoadPGPPrivateKey() (string, error) {
	data, err := os.ReadFile(config.PGPPrivateKeyPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
