package main

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func initLogger() *zap.Logger {
	// 1. 获取环境变量，设置默认级别为 info
	lvlStr := os.Getenv("LOG_LEVEL")
	if lvlStr == "" {
		lvlStr = "info"
	}

	// 2. 解析字符串级别 (如 "debug", "info", "error")
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(lvlStr)); err != nil {
		level = zap.InfoLevel // 如果解析失败，回退到 info
	}

	// 3. 根据环境选择基础配置
	var config zap.Config
	if os.Getenv("LOG_FORMAT") == "console" {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		config = zap.NewProductionConfig()
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// 4. 将解析出的级别注入配置
	config.Level = zap.NewAtomicLevelAt(level)

	logger, _ := config.Build()
	return logger
}

func main() {
	logger := initLogger()
	defer logger.Sync() // 确保日志刷盘

	// 模拟应用运行并不断产生日志
	for {
		logger.Info("User action processed",
			zap.String("user_id", "u_10086"),
			zap.String("action", "checkout"),
			// 最佳实践：这里应该从 context 中提取 OTEL 的 TraceID 和 SpanID 注入日志
			// 以实现日志与分布式链路追踪的打通
			zap.String("trace_id", "4bf92f3577b34da6a3ce929d0e0e4736"),
		)

		logger.Warn("Database query latency high",
			zap.Int("latency_ms", 520),
		)

		time.Sleep(3 * time.Second)
	}
}
