-- Создаем уникальный индекс для предотвращения дублирования подписок
-- +goose Up
CREATE UNIQUE INDEX IF NOT EXISTS uniq_user_service
ON subscriptions(user_id, service_name);

-- +goose Down
DROP INDEX IF EXISTS uniq_user_service;