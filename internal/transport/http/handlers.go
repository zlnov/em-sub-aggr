package transporthttp

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zlnov/em-sub-aggr/internal/domain"
	"github.com/zlnov/em-sub-aggr/internal/repository"
	"github.com/zlnov/em-sub-aggr/internal/service"
)

// DTOs for Swagger
// CreateSubscriptionRequest represents request payload for creating subscription
type CreateSubscriptionRequest struct {
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"06-2026"`
}

// DTOs for Swagger
type ErrorResponse struct {
	Error string `json:"error" example:"invalid start_date"`
}

// DTOs for Swagger
type ErrorStatusConflict struct {
	Error string `json:"error" example:"subscription already exists"`
}

// DTOs for Swagger
type ErrorStatusBadRequest struct {
	Error string `json:"error" example:"invalid from"`
}

// DTOs for Swagger
type ErrorStatusInternalServerError struct {
	Error string `json:"error" example:"internal server error"`
}

// DTOs for Swagger
type ErrorStatusNotFound struct {
	Error string `json:"error" example:"not foun"`
}

// SubscriptionResponse represents subscription data returned by API
type SubscriptionResponse struct {
	ID          string  `json:"id"`
	ServiceName string  `json:"service_name"`
	Price       int     `json:"price"`
	UserID      string  `json:"user_id"`
	StartDate   string  `json:"start_date"`
	EndDate     *string `json:"end_date,omitempty"`
}

// Содержит зависимости для HTTP-обработчиков.
type Handler struct {
	svc *service.SubscriptionService
}

// Создаёт новый HTTP-обработчик.
func NewHandler(repo repository.SubscriptionRepository) *Handler {
	return &Handler{svc: service.NewSubscriptionService(repo)}
}

// Регистрирует все маршруты на переданном маршрутизаторе.
func RegisterRoutes(r chi.Router, pool *pgxpool.Pool) {
	// Create repository and handler.
	repo := repository.NewPGXRepository(pool)
	h := NewHandler(repo)
	r.Route("/subscriptions", func(r chi.Router) {
		r.Use(middleware.RequestID)
		r.Post("/", h.createSubscription)
		r.Get("/aggregate", h.aggregate)
		r.Get("/{id}", h.getSubscription)
		r.Put("/{id}", h.updateSubscription)
		r.Delete("/{id}", h.deleteSubscription)
		r.Get("/", h.listSubscriptions)
	})
}

// обрабатывает POST /subscriptions
// @Summary Create a new subscription
// @Description Создать новую подписку для пользователя
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body CreateSubscriptionRequest true "Subscription to create"
// @Success 201 {object} SubscriptionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorStatusConflict
// @Router /subscriptions [post]
func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
	var dto CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	uid, err := uuid.Parse(dto.UserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}
	start, err := time.Parse("01-2006", dto.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid start_date")
		return
	}
	var end *time.Time
	if dto.EndDate != "" {
		t, err := time.Parse("01-2006", dto.EndDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid end_date")
			return
		}
		end = &t
	}
	sub := &domain.Subscription{ID: uuid.New().String(), ServiceName: dto.ServiceName, Price: dto.Price, UserID: uid.String(), StartDate: start, EndDate: end}
	if err := h.svc.Create(r.Context(), sub); err != nil {
		if strings.Contains(err.Error(), "subscription already exists") {
			writeError(w, http.StatusConflict, "subscription already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

// обрабатывает GET /subscriptions/{id}
// @Summary Get subscription by ID
// @Description Получить сведения о подписке id - идентификатору записи подписки в базе данных (subscription_id)
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} SubscriptionResponse
// @Failure 404 {object} ErrorStatusNotFound
// @Router /subscriptions/{id} [get]
func (h *Handler) getSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sub, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// обрабатывает PUT /subscriptions/{id}
// @Summary Update subscription
// @Description Обновить существующую подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body CreateSubscriptionRequest true "Updated subscription"
// @Success 200 {object} SubscriptionResponse
// @Failure 400 {object} ErrorStatusBadRequest
// @Failure 500 {object} ErrorStatusInternalServerError
// @Router /subscriptions/{id} [put]
func (h *Handler) updateSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var dto struct {
		ServiceName string `json:"service_name"`
		Price       int    `json:"price"`
		UserID      string `json:"user_id"`
		StartDate   string `json:"start_date"`
		EndDate     string `json:"end_date,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	uid, err := uuid.Parse(dto.UserID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user_id")
		return
	}
	start, err := time.Parse("01-2006", dto.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid start_date")
		return
	}
	var end *time.Time
	if dto.EndDate != "" {
		t, err := time.Parse("01-2006", dto.EndDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid end_date")
			return
		}
		end = &t
	}
	sub := &domain.Subscription{ID: id, ServiceName: dto.ServiceName, Price: dto.Price, UserID: uid.String(), StartDate: start, EndDate: end}
	if err := h.svc.Update(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// обрабатывает DELETE /subscriptions/{id}
// @Summary Delete subscription
// @Description Удалить подписку по id - идентификатору записи подписки в базе данных (subscription_id)
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 204
// @Failure 500 {object} ErrorStatusInternalServerError
// @Router /subscriptions/{id} [delete]
func (h *Handler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// обрабатывает GET /subscriptions?user_id=...
// @Summary List subscriptions
// @Description Отобразить все подписки или отфильтровать по user_id
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string false "Filter by user ID"
// @Success 200 {array} SubscriptionResponse
// @Failure 500 {object} ErrorStatusInternalServerError
// @Router /subscriptions [get]
func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	// user_id опционально – если отсутствует, вернем все подписки
	subs, err := h.svc.List(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, subs)
}

// обрабатывает GET /subscriptions/aggregate?user_id=&service_name=&from=&to=
// @Summary Aggregate subscriptions
// @Description Подсчет суммарной стоимости всех подписок за выбранный период с фильтрацией по user_id пользователя и названию подписки
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param user_id query string true "User ID"
// @Param service_name query string false "Service name"
// @Param start_date query string true "Start date (MM-YYYY)"
// @Param end_date query string true "End date (MM- YYYY)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} ErrorStatusBadRequest
// @Failure 500 {object} ErrorStatusInternalServerError
// @Router /subscriptions/aggregate [get]
func (h *Handler) aggregate(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id required")
		return
	}
	serviceName := r.URL.Query().Get("service_name")
	var svcPtr *string
	if serviceName != "" {
		svcPtr = &serviceName
	}
	fromStr := r.URL.Query().Get("start_date")
	toStr := r.URL.Query().Get("end_date")
	if fromStr == "" || toStr == "" {
		log.Println("Ошибка дат: ", fromStr, toStr)
		writeError(w, http.StatusBadRequest, "from and to required")
		return
	}
	from, err := time.Parse("01-2006", fromStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from")
		return
	}
	to, err := time.Parse("01-2006", toStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid to")
		return
	}
	total, err := h.svc.Aggregate(r.Context(), userID, svcPtr, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	resp := map[string]interface{}{
		"user_id":      userID,
		"service_name": serviceName,
		"period":       map[string]string{"start_date": fromStr, "end_date": toStr},
		"total_price":  total,
	}
	json.NewEncoder(w).Encode(resp)
}
