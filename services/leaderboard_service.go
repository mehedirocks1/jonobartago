package services

import (
	"context"
	"fmt"
	"time"

	"jonobarta/database"
	"jonobarta/models"
	"jonobarta/repository"
)

type LeaderboardService struct {
	userRepo *repository.UserRepository
	redis    *database.RedisClient
}

func NewLeaderboardService(userRepo *repository.UserRepository, redis *database.RedisClient) *LeaderboardService {
	return &LeaderboardService{
		userRepo: userRepo,
		redis:    redis,
	}
}

func (s *LeaderboardService) GetTopLeaderboard(limit int) ([]models.LeaderboardEntry, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cacheKey := fmt.Sprintf("leaderboard:top:%d", limit)

	var cachedLeaderboard []models.LeaderboardEntry
	if s.redis.GetJSON(ctx, cacheKey, &cachedLeaderboard) {
		return cachedLeaderboard, true, nil // Cache Hit
	}

	entries, err := s.userRepo.GetLeaderboard(limit)
	if err != nil {
		return nil, false, err
	}

	// Cache in Redis for 5 minutes
	s.redis.SetJSON(ctx, cacheKey, entries, 5*time.Minute)
	return entries, false, nil // Cache Miss
}
