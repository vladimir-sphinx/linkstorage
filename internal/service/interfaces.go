package service

import (
	"linkstorage/internal/models"
	"time"
)

type LinkRepository interface {
	Create(link *models.Link) error
	FindByShortCode(shortCode string) (*models.Link, error)
	FindAll(limit, offset int) ([]*models.Link, error)
	Delete(shortCode string) error
	IncrementVisits(shortCode string) error
	Count() (int64, error)
}

type CacheRepository interface {
	Set(key string, value any, ttl time.Duration) error
	Get(key string, value any) error
	Delete(key string) error
}
