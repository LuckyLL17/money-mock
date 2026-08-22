package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 全局配置聚合体，包含应用、数据库、日志与生成器子配置
type Config struct {
	App       AppConfig   `mapstructure:"app"`
	Database  DBConfig    `mapstructure:"database"`
	Log       LogConfig   `mapstructure:"log"`
	Generator GenConfig   `mapstructure:"generator"`
}

// AppConfig 应用层配置
type AppConfig struct {
	Name      string `mapstructure:"name"`
	Port      int    `mapstructure:"port"`
	Env       string `mapstructure:"env"`
	JWTSecret string `mapstructure:"jwt_secret"`
	JWTExpire int    `mapstructure:"jwt_expire"`
}

// DBConfig 数据库层配置
type DBConfig struct {
	Driver     string `mapstructure:"driver"`
	Host       string `mapstructure:"host"`
	Port       int    `mapstructure:"port"`
	User       string `mapstructure:"user"`
	Password   string `mapstructure:"password"`
	DBName     string `mapstructure:"dbname"`
	SQLitePath string `mapstructure:"sqlite_path"`
}

// LogConfig 日志层配置
type LogConfig struct {
	Level    string `mapstructure:"level"`
	Encoding string `mapstructure:"encoding"`
	Output   string `mapstructure:"output"`
}

// GenConfig 生成器层配置
type GenConfig struct {
	DefaultCivilization string `mapstructure:"default_civilization"`
	RandomSeed          int64  `mapstructure:"random_seed"`
}

// Load 从指定路径加载配置文件并解析到 Config 结构
func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置失败: %w", err)
	}
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate 校验关键字段，避免空值导致运行时崩溃
func (c *Config) Validate() error {
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("应用端口非法: %d", c.App.Port)
	}
	if c.App.JWTSecret == "" {
		return fmt.Errorf("JWT secret 不能为空")
	}
	if c.Database.Driver != "sqlite" && c.Database.Driver != "postgres" {
		return fmt.Errorf("数据库驱动不支持: %s", c.Database.Driver)
	}
	if c.Database.Driver == "sqlite" && c.Database.SQLitePath == "" {
		return fmt.Errorf("SQLite 路径不能为空")
	}
	return nil
}

// DSN 返回数据库连接串，根据驱动类型构造不同格式
func (c *Config) DSN() string {
	switch c.Database.Driver {
	case "sqlite":
		return c.Database.SQLitePath
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			c.Database.Host, c.Database.Port, c.Database.User, c.Database.Password, c.Database.DBName)
	default:
		return ""
	}
}
