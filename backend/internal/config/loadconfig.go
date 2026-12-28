package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ==================== 第一部分：造“收纳盒”（结构体定义） ====================
type Config struct {
	Server              ServerConfig        `yaml:"server"`
	Database            DatabaseConfig      `yaml:"database"`
	Redis               RedisConfig         `yaml:"redis"`
	RabbitMQ            RabbitMQConfig      `yaml:"rabbitmq"`
	ObservabilityConfig ObservabilityConfig `yaml:"observability"`
}

// ServerConfig 装 HTTP 服务自己的配置
type ServerConfig struct {
	Port int `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// RabbitMQConfig 装消息队列连接信息
type RabbitMQConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	VHost    string `yaml:"vhost"`
}

// ObservabilityConfig 装性能监控配置（里面又套了一层 pprof）
type ObservabilityConfig struct {
	Pprof PprofConfig `yaml:"pprof"`
}

type PprofConfig struct {
	Enabled    bool   `yaml:"enabled"`
	ApiAddr    string `yaml:"api_addr"`
	WorkerAddr string `yaml:"worker_addr"`
}

// ==================== 第二部分：读 yaml 文件填进盒子 ====================
func Load(filename string) (Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		// %w 的意思是把底层原始错误 err 包装进去，方便外层判断是不是“文件不存在”
		return Config{}, fmt.Errorf("failed to read config: %w", err)
	}
	// 2. 准备一个空的 Config 盒子，让 yaml.Unmarshal 把数据填进去
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", filename, err)
	}

	ApplyEnvOverrides(&cfg)
	return cfg, nil
}

// ==================== 第三部分：用环境变量覆盖配置 ====================
func overrideStr(dst *string, envKey string) {
	if v := os.Getenv(envKey); v != "" {
		*dst = v
	}
}

func overrideInt(dst *int, envKey string) {
	if v := os.Getenv(envKey); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*dst = n
		}
	}
}

// ApplyEnvOverrides 集中处理所有支持的环境变量
func ApplyEnvOverrides(cfg *Config) {
	if cfg == nil {
		return
	}
	overrideInt(&cfg.Server.Port, "SERVER_PORT")

	overrideStr(&cfg.Database.Host, "MYSQL_HOST")
	overrideInt(&cfg.Database.Port, "MYSQL_PORT")
	overrideStr(&cfg.Database.User, "MYSQL_USER")
	overrideStr(&cfg.Database.Password, "MYSQL_ROOT_PASSWORD")
	overrideStr(&cfg.Database.Password, "MYSQL_PASSWORD") // 如果同时设了两个，MYSQL_PASSWORD 优先级更高
	overrideStr(&cfg.Database.DBName, "MYSQL_DATABASE")

	overrideStr(&cfg.Redis.Host, "REDIS_HOST")
	overrideInt(&cfg.Redis.Port, "REDIS_PORT")
	overrideStr(&cfg.Redis.Password, "REDIS_PASSWORD")
	overrideInt(&cfg.Redis.DB, "REDIS_DB")

	overrideStr(&cfg.RabbitMQ.Host, "RABBITMQ_HOST")
	overrideInt(&cfg.RabbitMQ.Port, "RABBITMQ_PORT")
	overrideStr(&cfg.RabbitMQ.Username, "RABBITMQ_USER")
	overrideStr(&cfg.RabbitMQ.Password, "RABBITMQ_PASS")
	overrideStr(&cfg.RabbitMQ.VHost, "RABBITMQ_VHOST")
}

// ==================== 第四部分：本地开发兜底逻辑 ====================
func LoadLocalDev(filename string) (Config, bool, error) {
	cfg, err := Load(filename)
	if err == nil {
		return cfg, false, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return DefaultLocalConfig(), true, nil
	}
	return Config{}, false, err
}

// DefaultLocalConfig 给出一套代码写死的保底本地配置，同样允许被环境变量覆盖
func DefaultLocalConfig() Config {
	cfg := Config{
		Server: ServerConfig{Port: 8081},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     3307,
			User:     "root",
			Password: "123456",
			DBName:   "feed_video",
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     6379,
			Password: "123456",
			DB:       1,
		},
		RabbitMQ: RabbitMQConfig{
			Host:     "localhost",
			Port:     5672,
			Username: "admin",
			Password: "password123",
			VHost:    "/feed_video",
		},
		ObservabilityConfig: ObservabilityConfig{
			Pprof: PprofConfig{
				Enabled:    true,
				ApiAddr:    "localhost:16060",
				WorkerAddr: "localhost:16061",
			},
		},
	}
	ApplyEnvOverrides(&cfg)
	return cfg
}
