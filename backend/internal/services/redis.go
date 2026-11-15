package services

import (
	"context"
	"log"

	"orthovision-backend/internal/config"

	"github.com/redis/go-redis/v9"
)

var (
	RDB *redis.Client
	Ctx = context.Background()
)

const QueueMRITasks = "orthovision:mri_tasks"

func ConnectRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	_, err := rdb.Ping(Ctx).Result()
	if err != nil {
		log.Printf("[redis] Warning: Redis ping failed (%s): %v", cfg.RedisAddr, err)
	} else {
		log.Println("[redis] Connected to Redis successfully.")
	}

	RDB = rdb
	return rdb
}

func PushMRITask(scanID, filePath string) error {
	if RDB == nil {
		log.Println("[redis] Stub: Redis not initialized, skipping queue push.")
		return nil
	}
	// Payload format: scanID:filePath
	return RDB.LPush(Ctx, QueueMRITasks, scanID+":"+filePath).Err()
}
