package env

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/antonybholmes/go-sys/log"
	"github.com/joho/godotenv"
)

var (
	once       sync.Once
	production bool
)

// func init() {
// 	log.Debug().Msgf("loading envs...")

// 	// force loading of .env files
// 	err := godotenv.Load() //Overload()

// 	if err != nil {
// 		log.Debug().Msgf("error loading .env file(s)")
// 	}

// 	// Set production mode based on ENVIRONMENT, ENV, or APP_ENV var
// 	env := strings.ToLower(EnvOr("ENVIRONMENT", EnvOr("ENV", EnvOr("APP_ENV", ""))))
// 	production = strings.HasPrefix(env, "prod")
// }

func init() {
	Load()
}

func Load(filenames ...string) {
	once.Do(func() {
		log.Debug().Msgf("loading envs...")

		_ = godotenv.Load(filenames...)

		env := strings.TrimSpace(strings.ToLower(
			EnvOr("ENVIRONMENT", EnvOr("ENV", EnvOr("APP_ENV", ""))),
		))
		production = strings.HasPrefix(env, "prod")
	})
}

// IsProduction returns whether the app is running in production mode.
func IsProduction() bool {
	return production
}

// func Load(file string) {
// 	godotenv.Load(file)
// }

func Ls() {
	envs := os.Environ()

	sort.Strings(envs)

	for _, e := range envs {
		log.Debug().Msgf("%s", e)
	}
}

func Get(name string) string {
	return os.Getenv(name)
}

func GetInt(name string, fallback int) int {
	v := Get(name)

	if v != "" {
		c, err := strconv.Atoi(v)

		if err == nil {
			return c
		}
	}

	return fallback
}

func GetUint(name string, fallback uint) uint {
	return uint(GetUint64(name, uint64(fallback)))
}

func GetUint64(name string, fallback uint64) uint64 {
	v := Get(name)

	if v != "" {
		c, err := strconv.ParseUint(v, 10, 64)

		if err == nil {
			return c
		}
	}

	return fallback
}

func GetUint32(name string, fallback uint32) uint32 {
	v := Get(name)

	if v != "" {
		c, err := strconv.ParseUint(v, 10, 32)

		if err == nil {
			return uint32(c)
		}
	}

	return uint32(fallback)
}

// Interpret an env variable as a duration or return
// a default if the variable is not found
func GetMin(name string, fallback time.Duration) time.Duration {
	return GetTime(name, time.Minute, fallback)
}

func GetHour(name string, fallback time.Duration) time.Duration {
	return GetTime(name, time.Hour, fallback)
}

func GetTime(name string, unit time.Duration, fallback time.Duration) time.Duration {
	v := Get(name)

	if v != "" {
		c, err := strconv.ParseInt(v, 10, 32)

		if err == nil {
			log.Debug().Msgf("found %v with value %d", name, c)
			return time.Duration(c) * unit
		}
	}

	return fallback
}

// EnvOr returns the value of the environment variable or a fallback if it is empty.
func EnvOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// EnvOrMust returns the value of the environment variable or a fallback if it is empty.
// If both are empty, it logs a fatal error to force user to create setting
func EnvOrMust(key, fallback string) string {
	value := EnvOr(key, fallback)

	if value == "" {
		log.Fatal().Msgf("environment variable %s is required", key)
	}

	return value
}

func EnvMust(key string) string {
	value := os.Getenv(key)

	if value == "" {
		log.Fatal().Msgf("environment variable %s is required", key)
	}

	return value
}

// ProdOrDev returns the production value if the app is running in
// production mode, otherwise it returns the development value.
func ProdOrDev(prodValue, devValue string) string {
	if IsProduction() {
		return prodValue
	}
	return devValue
}
