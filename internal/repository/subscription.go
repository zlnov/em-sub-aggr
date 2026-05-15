package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zlnov/em-sub-aggr/internal/domain"
)

// Контракт операций для Subscription
type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id string) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, userID string) ([]*domain.Subscription, error)
	Aggregate(ctx context.Context, userID string, serviceName *string, from, to time.Time) ([]*domain.Subscription, error)
}

// Реализация SubscriptionRepository на основе pgx.
type pgxSubscriptionRepo struct {
	pool *pgxpool.Pool
}

// Создаем новый pgxSubscriptionRepo.
func NewPGXRepository(pool *pgxpool.Pool) SubscriptionRepository {
	return &pgxSubscriptionRepo{pool: pool}
}

func (r *pgxSubscriptionRepo) Create(ctx context.Context, sub *domain.Subscription) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO subscriptions (id, service_name, price, user_id, start_date, end_date) VALUES ($1,$2,$3,$4,$5,$6)`,
		sub.ID, sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate)
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return fmt.Errorf("subscription already exists: %w", err)
		}
	}
	return err
}

func (r *pgxSubscriptionRepo) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	row := r.pool.QueryRow(ctx, `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE id=$1`, id)
	var sub domain.Subscription
	var end sql.NullTime
	if err := row.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &end); err != nil {
		return nil, err
	}
	if end.Valid {
		sub.EndDate = &end.Time
	}
	return &sub, nil
}

func (r *pgxSubscriptionRepo) Update(ctx context.Context, sub *domain.Subscription) error {
	_, err := r.pool.Exec(ctx, `UPDATE subscriptions SET service_name=$1, price=$2, user_id=$3, start_date=$4, end_date=$5 WHERE id=$6`,
		sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate, sub.ID)
	return err
}

func (r *pgxSubscriptionRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
	return err
}

func (r *pgxSubscriptionRepo) List(ctx context.Context, userID string) ([]*domain.Subscription, error) {
	query := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`
	args := []interface{}{}

	if userID != "" {
		query += ` WHERE user_id=$1`
		args = append(args, userID)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		var end sql.NullTime
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &end); err != nil {
			return nil, err
		}
		if end.Valid {
			sub.EndDate = &end.Time
		}
		subs = append(subs, &sub)
	}
	return subs, nil
}

func (r *pgxSubscriptionRepo) Aggregate(ctx context.Context, userID string, serviceName *string, from, to time.Time) ([]*domain.Subscription, error) {
	base := `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions WHERE user_id=$1`
	args := []interface{}{userID}
	if serviceName != nil {
		base += ` AND service_name=$2`
		args = append(args, *serviceName)
	}
	base += ` AND start_date <= $3 AND (end_date IS NULL OR end_date >= $4)`
	args = append(args, to, from)
	rows, err := r.pool.Query(ctx, base, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var subs []*domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		var end sql.NullTime
		if err := rows.Scan(&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &end); err != nil {
			return nil, err
		}
		if end.Valid {
			sub.EndDate = &end.Time
		}
		subs = append(subs, &sub)
	}
	return subs, nil
}

// monthsBetween возвращает количество месяцев между двумя датами (включительно)
func monthsBetween(a, b time.Time) int {
	if a.After(b) {
		a, b = b, a
	}
	yearDiff := b.Year() - a.Year()
	monthDiff := int(b.Month()) - int(a.Month())
	return yearDiff*12 + monthDiff + 1
}
