package cache

import (
	"context"
	"encoding/json"
	"time"
	"github.com/redis/go-redis/v9"
	"github.com/ShivamYadav0/GoGateway/internal/models"
)

type ProductCache struct {
	Client *redis.Client
}

func (c *ProductCache) SetProduct(ctx context.Context, key string, p models.Product) error {
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return c.Client.Set(ctx, "prod:"+key, data, 10*time.Minute).Err()
}

func (c *ProductCache) GetProduct(ctx context.Context, key string) (*models.Product, error) {
	val, err := c.Client.Get(ctx, "prod:"+key).Result()
	if err != nil {
		return nil, err
	}
	var p models.Product
	err = json.Unmarshal([]byte(val), &p)
	return &p, err
}