package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Config struct {
	Port          string
	Username      string
	Password      string
	MaxLoginTries int
	JWTSecret     string
	DocsDir       string
	ScanInterval  int
	LogDir        string
}

var appConfig Config

func loadConfig() {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatalf("failed to get executable path: %v", err)
	}
	exeDir := filepath.Dir(exePath)
	envFile := filepath.Join(exeDir, ".env")

	if err := godotenv.Load(envFile); err != nil {
		if os.IsNotExist(err) {
			log.Println(".env file not found, creating a default one...")
			createDefaultEnvFile(envFile)
			if err := godotenv.Load(envFile); err != nil {
				log.Fatalf("failed to load newly created .env file: %v", err)
			}
		} else {
			log.Fatalf("error loading .env file: %v", err)
		}
	}

	appConfig = Config{
		Port:          getEnvOrDefault("PORT", "8080"),
		Username:      getEnvOrDefault("USERNAME", "admin"),
		Password:      getEnvOrDefault("PASSWORD", "admin"),
		MaxLoginTries: getEnvAsIntOrDefault("MAX_LOGIN_TRIES", 10),
		JWTSecret:     getEnvOrDefault("JWT_SECRET", "default-secret-change-me"),
		DocsDir:       filepath.Join(exeDir, getEnvOrDefault("DOCS_DIR", "docs")),
		ScanInterval:  getEnvAsIntOrDefault("SCAN_INTERVAL", 3),
		LogDir:        filepath.Join(exeDir, getEnvOrDefault("LOG_DIR", "logs")),
	}

	setupLogging()
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsIntOrDefault(key string, defaultValue int) int {
	if valueStr, exists := os.LookupEnv(key); exists {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

func createDefaultEnvFile(path string) {
	content := `# 服务监听端口，默认 8080
PORT=8080

# 登录鉴权用户名
USERNAME=admin

# 登录鉴权密码
PASSWORD=admin

# 单 IP 每天允许最大错误登录次数
MAX_LOGIN_TRIES=10

# JWT 密钥，请修改为随机字符串
JWT_SECRET=default-secret-change-me

# 本地扫描文件目录
DOCS_DIR=docs

# 扫描间隔（秒），默认 3 秒
SCAN_INTERVAL=3

# 日志输出目录
LOG_DIR=logs
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		log.Fatalf("failed to create default .env file: %v", err)
	}
}

func setupLogging() {
	if err := os.MkdirAll(appConfig.LogDir, 0o755); err != nil {
		log.Fatalf("failed to create log directory: %v", err)
	}

	logFile := filepath.Join(appConfig.LogDir, "app.log")
	log.SetOutput(&lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    10, // megabytes
		MaxBackups: 3,
		MaxAge:     28,   // days
		Compress:   true, // disabled by default
	})

	log.Println("Logging configured to write to", logFile)
}
