package service

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"sync"
	"time"

	"linkstorage/internal/models"
)

type LinkService struct {
	repo  LinkRepository
	cache CacheRepository
	mu    sync.RWMutex
}

func NewLinkService(repo LinkRepository, cache CacheRepository) *LinkService {
	return &LinkService{
		repo:  repo,
		cache: cache,
	}
}

func (s *LinkService) CreateShortLink(originalURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	log.Printf("[DEBUG] Creating short link for URL: %s", originalURL)

	// Generate short code
	shortCode, err := s.generateShortCode()
	if err != nil {
		return "", fmt.Errorf("failed to generate short code: %w", err)
	}

	link := &models.Link{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
		Visits:      0,
	}

	if err := s.repo.Create(link); err != nil {
		return "", fmt.Errorf("failed to create link: %w", err)
	}

	// Cache the link
	if s.cache != nil {
		if err := s.cache.Set(shortCode, link, 0); err != nil {
			// Log error but don't fail the request
			log.Printf("Failed to cache link: %v", err)
		}
	}

	return shortCode, nil
}

func (s *LinkService) GetLink(shortCode string) (*models.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.getLinkInternal(shortCode)
}

func (s *LinkService) getLinkInternal(shortCode string) (*models.Link, error) {

	log.Printf("[DEBUG] Getting link for short_code: %s", shortCode)
	// Try to get from cache first
	var link models.Link
	if s.cache != nil {
		if err := s.cache.Get(shortCode, &link); err == nil && link.ShortCode != "" {
			// Found in cache
			log.Printf("[DEBUG] Link found in cache: %s", shortCode)
			return &link, nil
		}
	}

	// Not in cache, get from database
	linkFromDB, err := s.repo.FindByShortCode(shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to find link: %w", err)
	}
	if linkFromDB == nil {
		return nil, nil
	}

	log.Printf("[DEBUG] Link found in database: %s", shortCode)
	// Update cache
	if s.cache != nil {
		if err := s.cache.Set(shortCode, linkFromDB, 0); err != nil {
			log.Printf("Failed to update cache: %v", err)
		}
	}

	return linkFromDB, nil
}

func (s *LinkService) GetLinkAndIncrementVisits(shortCode string) (*models.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, err := s.getLinkInternal(shortCode)
	if err != nil {
		return nil, fmt.Errorf("failed to find link: %w", err)
	}
	if link == nil {
		return nil, nil
	}

	// Increment visits in database
	if err := s.repo.IncrementVisits(shortCode); err != nil {
		return nil, fmt.Errorf("failed to increment visits: %w", err)
	}

	// Update visits count in memory
	link.Visits++

	// Update cache
	if s.cache != nil {
		if err := s.cache.Set(shortCode, link, 0); err != nil {
			log.Printf("Failed to update cache: %v", err)
		}
	}

	return link, nil
}

func (s *LinkService) GetLinks(limit, offset int) ([]*models.Link, int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	links, err := s.repo.FindAll(limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get links: %w", err)
	}

	total, err := s.repo.Count()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count links: %w", err)
	}

	return links, total, nil
}

func (s *LinkService) DeleteLink(shortCode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Delete from database
	if err := s.repo.Delete(shortCode); err != nil {
		return fmt.Errorf("failed to delete link: %w", err)
	}

	// Delete from cache
	if s.cache != nil {
		if err := s.cache.Delete(shortCode); err != nil {
			log.Printf("Failed to delete from cache: %v", err)
		}
	}

	return nil
}

func (s *LinkService) generateShortCode() (string, error) {
	// Generate 6 bytes of random data
	bytes := make([]byte, 6)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Encode to base64 and remove padding
	shortCode := base64.URLEncoding.EncodeToString(bytes)
	shortCode = shortCode[:8] // Take first 8 characters

	return shortCode, nil
}
