package log

import (
	"fmt"
	"io"
	"strings"

	"os"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	zlog "github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	instance zerolog.Logger
	initOnce sync.Once
	appName  = "app"

	initialized bool
	mu          sync.Mutex
)

func initLogger() {
	mu.Lock()
	defer mu.Unlock()
	initLoggerLocked()
}

// EnvOr returns the value of the environment variable or a fallback if it is empty.
func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func IsProd() bool {
	return strings.HasPrefix(strings.TrimSpace(strings.ToLower(
		EnvOr("ENVIRONMENT", EnvOr("ENV", EnvOr("APP_ENV", ""))),
	)), "prod")
}

func initLoggerLocked() {
	isProd := IsProd() //strings.HasPrefix(strings.ToLower(os.Getenv("APP_ENV")), "prod")

	log.Info().Bool("isProd", isProd).Msg("Initializing logger")

	var out io.Writer = os.Stderr

	if isProd {
		zerolog.SetGlobalLevel(zerolog.InfoLevel)

		fileLogger := &lumberjack.Logger{
			Filename:   fmt.Sprintf("logs/%s.log", appName),
			MaxSize:    10,
			MaxBackups: 3,
			MaxAge:     7,
			Compress:   true,
		}

		out = io.MultiWriter(os.Stderr, fileLogger)
	} else {
		// run in debug mode
		out = zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
			FormatLevel: func(l interface{}) string {
				return fmt.Sprintf("[%s]", l)
			},
		}
	}

	// 2. Configure Log Level (with optional LOG_LEVEL override)
	level := zerolog.DebugLevel
	if isProd {
		level = zerolog.InfoLevel
	}

	if envLvl, err := zerolog.ParseLevel(os.Getenv("LOG_LEVEL")); err == nil && envLvl != zerolog.NoLevel {
		level = envLvl
	}
	zerolog.SetGlobalLevel(level)

	// 3. Build Logger & Sync Global Default so we can use
	// zerolog and not call this if we desire to use the global logger directly.
	instance = zerolog.New(out).With().Timestamp().Logger()
	zlog.Logger = instance
	initialized = true
}

// Instance ensures initialization, no lock needed for reading
func Instance() *zerolog.Logger {
	initOnce.Do(initLogger)
	return &instance
}

func SetAppName(name string) {
	mu.Lock()
	defer mu.Unlock()

	if name == "" {
		return
	}

	appName = name

	// If Instance() was already called earlier, rebuild the logger with the new name
	if initialized {
		initLoggerLocked()
	}
}

func SetLogLevel(level zerolog.Level) {
	zerolog.SetGlobalLevel(level)
}

// Expose logger methods
func Debug() *zerolog.Event {
	return Instance().Debug()
}

func Info() *zerolog.Event {
	return Instance().Info()
}

func Warn() *zerolog.Event {
	return Instance().Warn()
}

func Error() *zerolog.Event {
	return Instance().Error()
}

func Fatal() *zerolog.Event {
	return Instance().Fatal()
}

func Panic() *zerolog.Event {
	return Instance().Panic()
}
