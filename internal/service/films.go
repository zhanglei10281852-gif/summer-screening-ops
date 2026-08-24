package service

import (
	"context"
	"fmt"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/domain"
	"github.com/zhanglei10281852-gif/summer-screening-ops/internal/repository"
	"strings"
	"time"
)

type FilmService struct{ Films repository.FilmRepo }

func (s FilmService) Create(ctx context.Context, actorID string, in domain.CreateFilmInput) (domain.Film, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.OriginalTitle = strings.TrimSpace(in.OriginalTitle)
	if in.Title == "" || in.OriginalTitle == "" || in.RuntimeMinutes < 30 || in.RuntimeMinutes > 360 {
		return domain.Film{}, domain.ErrValidation
	}
	now := time.Now().UTC()
	f := domain.Film{ID: fmt.Sprintf("film-%d", now.UnixNano()), Title: in.Title, OriginalTitle: in.OriginalTitle, RuntimeMinutes: in.RuntimeMinutes, Classification: in.Classification, Status: "draft", CreatedBy: actorID, CreatedAt: now, UpdatedAt: now}
	if err := s.Films.Create(ctx, f); err != nil {
		return domain.Film{}, fmt.Errorf("create film: %w", err)
	}
	return f, nil
}
func (s FilmService) List(ctx context.Context, limit, offset int) ([]domain.Film, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.Films.List(ctx, limit, offset)
}
