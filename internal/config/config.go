package app

import (
	"flag"
	"os"
)


type Config struct {
	RunAddress           string 
	DatabaseURI          string 
	AccrualSystemAddress string 
}

//подаем конфиг несколькими способами: через флаги и через переменные окружения
func LoadConfig() *Config {
	config := &Config{}

	flag.StringVar(&config.RunAddress, "a", ":8080", "address and port to run server")
	flag.StringVar(&config.DatabaseURI, "d", "host=localhost port=5432 user=postgres password=postgres dbname=gophermart sslmode=disable", "database connection URI")
	flag.StringVar(&config.AccrualSystemAddress, "r", "", "accrual system address")
	flag.Parse()

	if envRunAddress := os.Getenv("RUN_ADDRESS"); envRunAddress != "" {
		config.RunAddress = envRunAddress
	}
	if envDatabaseURI := os.Getenv("DATABASE_URI"); envDatabaseURI != "" {
		config.DatabaseURI = envDatabaseURI
	}
	if envAccrualAddress := os.Getenv("ACCRUAL_SYSTEM_ADDRESS"); envAccrualAddress != "" {
		config.AccrualSystemAddress = envAccrualAddress
	}

	return config
}
