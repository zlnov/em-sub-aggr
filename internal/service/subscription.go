package service

import (
	"context"
	"time"

	"github.com/zlnov/em-sub-aggr/internal/domain"
	"github.com/zlnov/em-sub-aggr/internal/repository"
)

// Предоставляет бизнес-операции для подписок.
type SubscriptionService struct {
	repo repository.SubscriptionRepository
}

// Создаёт новый экземпляр сервиса.
func NewSubscriptionService(repo repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{repo: repo}
}

// Обёртки CRUD, делегирующие выполнение операций репозиторию.
func (s *SubscriptionService) Create(ctx context.Context, sub *domain.Subscription) error {
	sub.StartDate = domain.NormalizeMonth(sub.StartDate)
	if sub.EndDate != nil {
		d := domain.NormalizeMonth(*sub.EndDate)
		sub.EndDate = &d
	}
	return s.repo.Create(ctx, sub)
}

func (s *SubscriptionService) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SubscriptionService) Update(ctx context.Context, sub *domain.Subscription) error {
	sub.StartDate = domain.NormalizeMonth(sub.StartDate)
	if sub.EndDate != nil {
		d := domain.NormalizeMonth(*sub.EndDate)
		sub.EndDate = &d
	}
	return s.repo.Update(ctx, sub)
}

func (s *SubscriptionService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *SubscriptionService) List(ctx context.Context, userID string) ([]*domain.Subscription, error) {
	return s.repo.List(ctx, userID)
}

// Вычисляет общую стоимость для пользователя за период.
func (s *SubscriptionService) Aggregate(ctx context.Context, userID string, serviceName *string, from, to time.Time) (int, error) {
	// Retrieve all subscriptions for the user.
	subs, err := s.repo.List(ctx, userID)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, sub := range subs {
		if serviceName != nil && *serviceName != sub.ServiceName {
			continue
		}
		// Determine active months within the requested period.
		start := sub.StartDate
		end := sub.EndDate
		if end == nil {
			// Bounded by request period.
			end = &to
		}
		// Normalize to first of month.
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = &to
		}
		if start.After(*end) {
			continue
		}
		months := monthsBetween(start, *end)
		total += months * sub.Price
	}
	return total, nil
}

// monthsBetween возвращает количество месяцев между двумя датами (включительно).
func monthsBetween(a, b time.Time) int {
	if a.After(b) {
		a, b = b, a
	}
	yearDiff := b.Year() - a.Year()
	monthDiff := int(b.Month()) - int(a.Month())
	return yearDiff*12 + monthDiff + 1
}
