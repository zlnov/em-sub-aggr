package transporthttp

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	//"github.com/rs/zerolog/log"
	"github.com/zlnov/em-sub-aggr/internal/domain"
	"github.com/zlnov/em-sub-aggr/internal/repository"
	"github.com/zlnov/em-sub-aggr/internal/service"
)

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
func (h *Handler) createSubscription(w http.ResponseWriter, r *http.Request) {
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
	start, err := time.Parse("2006-01", dto.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid start_date")
		return
	}
	var end *time.Time
	if dto.EndDate != "" {
		t, err := time.Parse("2006-01", dto.EndDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid end_date")
			return
		}
		end = &t
	}
	sub := &domain.Subscription{ID: uuid.New().String(), ServiceName: dto.ServiceName, Price: dto.Price, UserID: uid.String(), StartDate: start, EndDate: end}
	if err := h.svc.Create(r.Context(), sub); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

// обрабатывает GET /subscriptions/{id}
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
	start, err := time.Parse("2006-01", dto.StartDate)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid start_date")
		return
	}
	var end *time.Time
	if dto.EndDate != "" {
		t, err := time.Parse("2006-01", dto.EndDate)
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
func (h *Handler) deleteSubscription(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// обрабатывает GET /subscriptions?user_id=...
func (h *Handler) listSubscriptions(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id required")
		return
	}
	subs, err := h.svc.List(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, subs)
}

// обрабатывает GET /subscriptions/aggregate?user_id=&service_name=&from=&to=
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
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if fromStr == "" || toStr == "" {
		writeError(w, http.StatusBadRequest, "from and to required")
		return
	}
	from, err := time.Parse("2006-01", fromStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from")
		return
	}
	to, err := time.Parse("2006-01", toStr)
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
		"period":       map[string]string{"from": fromStr, "to": toStr},
		"total_price":  total,
	}
	json.NewEncoder(w).Encode(resp)
}
