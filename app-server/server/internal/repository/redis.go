package repository

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	log "github.com/sirupsen/logrus"
)

var (
	client *redis.Client
	ttl    = 60 * time.Second
)

func init() {
	mode := os.Getenv("REDIS_MODE")
	switch mode {
	case "sentinel":
		sentinels := os.Getenv("REDIS_ADDRS")
		if sentinels == "" {
			log.Info("[REDIS] REDIS_ADDRS not set; cache disabled")
			return
		}

		master := os.Getenv("REDIS_MASTER_NAME")
		if master == "" {
			log.Info("[REDIS] REDIS_MASTER_NAME not set; cache disabled")
			return
		}

		password := os.Getenv("REDIS_PASSWORD")
		db := parseEnvInt("REDIS_DB", 0)

		if secStr := os.Getenv("REDIS_TTL_SECONDS"); secStr != "" {
			if sec, err := strconv.Atoi(secStr); err != nil {
				log.Warnf("[REDIS] invalid redis_ttl_seconds=%q; using %s", secStr, ttl.String())
			} else if sec <= 0 {
				log.Warnf("[REDIS] redis_ttl_seconds=%d; using %s", sec, ttl.String())
			} else {
				ttl = time.Duration(sec) * time.Second
			}
		}

		splitedAddrs := strings.Split(sentinels, ",")

		c := redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    master,
			SentinelAddrs: splitedAddrs,
			Password:      password,
			DB:            db,
		})

		client = c
		return
	case "standalone":
		address := os.Getenv("REDIS_ADDR")
		if address == "" {
			log.Info("[REDIS] REDIS_ADDR not set; cache disabled")
			return
		}

		password := os.Getenv("REDIS_PASSWORD")
		db := parseEnvInt("REDIS_DB", 0)

		if secStr := os.Getenv("REDIS_TTL_SECONDS"); secStr != "" {
			if sec, err := strconv.Atoi(secStr); err != nil {
				log.Warnf("[REDIS] invalid redis_ttl_seconds=%q; using %s", secStr, ttl.String())
			} else if sec <= 0 {
				log.Warnf("[REDIS] redis_ttl_seconds=%d; using %s", sec, ttl.String())
			} else {
				ttl = time.Duration(sec) * time.Second
			}
		}
		c := redis.NewClient(&redis.Options{
			Addr:     address,
			Password: password,
			DB:       db,
		})

		client = c
		return
	default:
		log.Info("[REDIS] invalid REDIS_MODE=%q; cache disabled", mode)
		return
	}
}

func GetRedis() *redis.Client {
	return client
}

func TTL() time.Duration {
	return ttl
}

func parseEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Warnf("[%s] invalid int value %q; using %d", key, v, fallback)
		return fallback
	}
	return n
}
