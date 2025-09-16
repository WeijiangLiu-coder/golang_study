package logger

import (
	"github.com/rs/zerolog"
	"os"
	"time"
)

var log zerolog.Logger

func init() {
	// 配置日志
	log = zerolog.New(os.Stdout).
		Level(zerolog.DebugLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	// 设置时间格式
	zerolog.TimeFieldFormat = time.RFC3339Nano
}

// Debug 调试日志
func Debug(message string, fields ...interface{}) {
	log.Debug().Fields(toMap(fields...)).Msg(message)
}

// Info 信息日志
func Info(message string, fields ...interface{}) {
	log.Info().Fields(toMap(fields...)).Msg(message)
}

// Warn 警告日志
func Warn(message string, fields ...interface{}) {
	log.Warn().Fields(toMap(fields...)).Msg(message)
}

// Error 错误日志
func Error(message string, fields ...interface{}) {
	log.Error().Fields(toMap(fields...)).Msg(message)
}

// Fatal 致命错误日志
func Fatal(message string, fields ...interface{}) {
	log.Fatal().Fields(toMap(fields...)).Msg(message)
}

// 将键值对转换为map
func toMap(fields ...interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	for i := 0; i < len(fields); i += 2 {
		if i+1 >= len(fields) {
			break
		}
		key, ok := fields[i].(string)
		if !ok {
			continue
		}
		m[key] = fields[i+1]
	}
	return m
}
