package config

import (
	"fmt"
	"os"

	"github.com/manattan/schemamcp/internal/schema"
	"gopkg.in/yaml.v3"
)

// DatabaseConfig はYAMLファイルの各データベース設定を表す
type DatabaseConfig struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	SchemaFile  string `yaml:"schema_file"`
	Description string `yaml:"description"`
}

// Config はYAMLファイル全体の設定を表す
type Config struct {
	Databases []DatabaseConfig `yaml:"databases"`
}

// Load は設定ファイルを読み込む
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// バリデーション
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Validate は設定のバリデーションを行う
func (c *Config) Validate() error {
	if len(c.Databases) == 0 {
		return fmt.Errorf("no databases defined in config")
	}

	names := make(map[string]bool)
	for i, db := range c.Databases {
		if db.Name == "" {
			return fmt.Errorf("database[%d]: name is required", i)
		}
		if names[db.Name] {
			return fmt.Errorf("database[%d]: duplicate database name: %s", i, db.Name)
		}
		names[db.Name] = true

		if db.Type == "" {
			return fmt.Errorf("database[%d] (%s): type is required", i, db.Name)
		}
		dbType := schema.DBType(db.Type)
		if dbType != schema.DBTypePostgreSQL && dbType != schema.DBTypeMySQL {
			return fmt.Errorf("database[%d] (%s): unsupported database type: %s (supported: postgresql, mysql)", i, db.Name, db.Type)
		}

		if db.SchemaFile == "" {
			return fmt.Errorf("database[%d] (%s): schema_file is required", i, db.Name)
		}
	}

	return nil
}
