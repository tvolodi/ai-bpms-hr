package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config represents the HR service configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logging  LoggingConfig
	Cache    CacheConfig
	NATS     NATSConfig
	HR       HRConfig
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Host    string
	Port    int
	Timeout time.Duration
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host              string
	Port              int
	User              string
	Password          string
	DBName            string
	SSLMode           string
	MaxConnections    int
	ConnectionTimeout time.Duration
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string // debug, info, warn, error
	Format string // json, text
}

// CacheConfig represents cache (Redis) configuration
type CacheConfig struct {
	Enabled bool
	Host    string
	Port    int
	DB      int
	TTL     int // seconds
}

// NATSConfig represents NATS message queue configuration
type NATSConfig struct {
	URL           string
	SubjectPrefix string
}

// HRConfig represents HR-specific configuration
type HRConfig struct {
	Leave LeaveConfig
}

// LeaveConfig represents leave management configuration
type LeaveConfig struct {
	DefaultAnnualVacationDays int
	DefaultSickDays           int
	DefaultPersonalDays       int
}

// Load loads configuration from environment or config file
func Load(configPath string) (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	if configPath != "" {
		viper.AddConfigPath(configPath)
	}
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// Read environment variables
	viper.AutomaticEnv()
	viper.SetEnvPrefix("HR")

	// Set defaults
	setDefaults()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found; using defaults and environment variables
	}

	config := &Config{
		Server: ServerConfig{
			Host:    viper.GetString("server.host"),
			Port:    viper.GetInt("server.port"),
			Timeout: viper.GetDuration("server.timeout"),
		},
		Database: DatabaseConfig{
			Host:              viper.GetString("database.host"),
			Port:              viper.GetInt("database.port"),
			User:              viper.GetString("database.user"),
			Password:          viper.GetString("database.password"),
			DBName:            viper.GetString("database.dbname"),
			SSLMode:           viper.GetString("database.sslmode"),
			MaxConnections:    viper.GetInt("database.max_connections"),
			ConnectionTimeout: viper.GetDuration("database.connection_timeout"),
		},
		Logging: LoggingConfig{
			Level:  viper.GetString("logging.level"),
			Format: viper.GetString("logging.format"),
		},
		Cache: CacheConfig{
			Enabled: viper.GetBool("cache.enabled"),
			Host:    viper.GetString("cache.host"),
			Port:    viper.GetInt("cache.port"),
			DB:      viper.GetInt("cache.db"),
			TTL:     viper.GetInt("cache.ttl"),
		},
		NATS: NATSConfig{
			URL:           viper.GetString("nats.url"),
			SubjectPrefix: viper.GetString("nats.subject_prefix"),
		},
		HR: HRConfig{
			Leave: LeaveConfig{
				DefaultAnnualVacationDays: viper.GetInt("hr.leave.default_annual_vacation_days"),
				DefaultSickDays:           viper.GetInt("hr.leave.default_sick_days"),
				DefaultPersonalDays:       viper.GetInt("hr.leave.default_personal_days"),
			},
		},
	}

	return config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8081)
	viper.SetDefault("server.timeout", "30s")

	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "bpms_user")
	viper.SetDefault("database.password", "bpms_pass")
	viper.SetDefault("database.dbname", "ai_bpms_hr")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_connections", 25)
	viper.SetDefault("database.connection_timeout", "5s")

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")

	// Cache defaults
	viper.SetDefault("cache.enabled", true)
	viper.SetDefault("cache.host", "localhost")
	viper.SetDefault("cache.port", 6379)
	viper.SetDefault("cache.db", 1)
	viper.SetDefault("cache.ttl", 3600)

	// NATS defaults
	viper.SetDefault("nats.url", "nats://localhost:4222")
	viper.SetDefault("nats.subject_prefix", "hr.service")

	// HR defaults
	viper.SetDefault("hr.leave.default_annual_vacation_days", 20)
	viper.SetDefault("hr.leave.default_sick_days", 10)
	viper.SetDefault("hr.leave.default_personal_days", 3)
}

// GetDSN returns the database connection string
func (dc DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		dc.Host, dc.Port, dc.User, dc.Password, dc.DBName, dc.SSLMode,
	)
}
