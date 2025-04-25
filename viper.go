package main

import (
	"fmt"
	"os"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// InitViper initializes Viper configuration
func InitViper() error {
	// 1. Set default values (optional)
	// viper.SetDefault("key", "defaultValue")

	// 2. Read environment variable to determine config file name
	env := os.Getenv("LEA_ENV")
	if env == "" {
		env = "dev" // Default to development environment
	}
	configFileName := env
	viper.SetConfigName(configFileName) // Extension not needed

	// 3. Set configuration file type
	viper.SetConfigType("yaml") // Can be "json", "toml", etc.

	// 4. Add configuration file search path
	viper.AddConfigPath("./config") // Look for config in the config folder of current directory

	// 5. Read configuration file
	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found, can be ignored or handled as needed
			fmt.Println("Warning: Config file not found, using defaults or environment variables.")
		} else {
			// Other errors while reading config file
			return fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// 6. Watch for config file changes (optional)
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("Config file changed:", e.Name)
		// Add logic here to reload configuration or notify relevant modules
	})

	fmt.Printf("Successfully loaded configuration for environment: %s\n", env)
	return nil
}
