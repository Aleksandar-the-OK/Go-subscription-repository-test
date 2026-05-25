package http

import (
	"encoding/json"
	"net/http"
	"time"

	"sub_service/internal/repository"
	"sub_service/internal/service"
	"sub_service/logging"

	"github.com/go-chi/chi/v5"
)

type SubscriptionHandler struct {
	Repo *repository.Repository // Database repository
}

// Helper: check if a string is empty
func isEmpty(s string) bool {
	return len(s) == 0
}

// CreateSubscription godoc
// @Summary Create a new subscription
// @Description Creates a subscription record for a user
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body service.Subscription true "Subscription data"
// @Success 201 {string} string "ID of created subscription"
// @Failure 400 {object} http.ErrorResponse
// @Failure 500 {object} http.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	logging.Logger.Info("create request received")

	//Decode JSON body
	var sub service.Subscription

	decoder := json.NewDecoder(r.Body)
	decodeErr := decoder.Decode(&sub)
	if decodeErr != nil {
		logging.Logger.Error("invalid JSON", "error", decodeErr)
		WriteError(w, http.StatusBadRequest, "invalid JSON", decodeErr.Error())
		return
	}

	// Step 2: Validate input fields
	if isEmpty(sub.ServiceName) {
		WriteError(w, http.StatusBadRequest, "invalid input", "service_name is required")
		return
	}
	if sub.Price < 0 {
		WriteError(w, http.StatusBadRequest, "invalid input", "price must be >= 0")
		return
	}
	if isEmpty(sub.UserID) {
		WriteError(w, http.StatusBadRequest, "invalid input", "user_id is required")
		return
	}
	if isEmpty(sub.StartDate) {
		WriteError(w, http.StatusBadRequest, "invalid input", "start_date is required")
		return
	}

	//Log
	logging.Logger.Info("creating subscription",
		"service", sub.ServiceName,
		"user_id", sub.UserID,
	)

	// Insert into database
	id, createErr := h.Repo.CreateSubscription(sub)
	if createErr != nil {
		logging.Logger.Error("failed to create subscription", "error", createErr)
		WriteError(w, http.StatusInternalServerError, "failed to create subscription", createErr.Error())
		return
	}

	logging.Logger.Info("subscription created", "id", id)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(id))
}

// ListSubscriptions godoc
// @Summary List all subscriptions
// @Description Returns all subscriptions in the system
// @Tags subscriptions
// @Produce json
// @Success 200 {array} service.Subscription
// @Failure 500 {object} http.ErrorResponse
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	logging.Logger.Info("list subscriptions request")

	//Fetch all subscriptions
	subs, err := h.Repo.ListSubscriptions()
	if err != nil {
		logging.Logger.Error("failed to list subscriptions", "error", err)
		WriteError(w, http.StatusInternalServerError, "failed to fetch subscriptions", err.Error())
		return
	}

	//Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

// GetSubscriptionByID godoc
// @Summary Get a subscription by ID
// @Description Returns a single subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} service.Subscription
// @Failure 400 {object} http.ErrorResponse
// @Failure 404 {object} http.ErrorResponse
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	//Extract ID
	id := chi.URLParam(r, "id")
	logging.Logger.Info("get subscription by id", "id", id)

	if isEmpty(id) {
		WriteError(w, http.StatusBadRequest, "missing id", "")
		return
	}

	//Fetch subscription
	sub, err := h.Repo.GetSubscriptionByID(id)
	if err != nil {
		logging.Logger.Error("subscription not found", "id", id, "error", err)
		WriteError(w, http.StatusNotFound, "subscription not found", err.Error())
		return
	}

	//Return JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// UpdateSubscription godoc
// @Summary Update a subscription
// @Description Updates an existing subscription by ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body service.Subscription true "Updated subscription"
// @Success 204 "No Content"
// @Failure 400 {object} http.ErrorResponse
// @Failure 500 {object} http.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	//Extract ID
	id := chi.URLParam(r, "id")
	logging.Logger.Info("update request", "id", id)

	if isEmpty(id) {
		WriteError(w, http.StatusBadRequest, "missing id", "")
		return
	}

	//Decode JSON body
	var sub service.Subscription
	decoder := json.NewDecoder(r.Body)
	decodeErr := decoder.Decode(&sub)
	if decodeErr != nil {
		logging.Logger.Error("invalid JSON", "error", decodeErr)
		WriteError(w, http.StatusBadRequest, "invalid JSON", decodeErr.Error())
		return
	}

	//Validate fields
	if isEmpty(sub.ServiceName) {
		WriteError(w, http.StatusBadRequest, "invalid input", "service_name is required")
		return
	}
	if sub.Price < 0 {
		WriteError(w, http.StatusBadRequest, "invalid input", "price must be >= 0")
		return
	}
	if isEmpty(sub.UserID) {
		WriteError(w, http.StatusBadRequest, "invalid input", "user_id is required")
		return
	}
	if isEmpty(sub.StartDate) {
		WriteError(w, http.StatusBadRequest, "invalid input", "start_date is required")
		return
	}

	//Assign ID
	sub.ID = id

	//Update in DB
	updateErr := h.Repo.UpdateSubscription(sub)
	if updateErr != nil {
		logging.Logger.Error("update failed", "id", id, "error", updateErr)
		WriteError(w, http.StatusInternalServerError, "failed to update subscription", updateErr.Error())
		return
	}

	logging.Logger.Info("subscription updated", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// DeleteSubscription godoc
// @Summary Delete a subscription
// @Description Deletes a subscription by ID
// @Tags subscriptions
// @Param id path string true "Subscription ID"
// @Success 204 "No Content"
// @Failure 400 {object} http.ErrorResponse
// @Failure 500 {object} http.ErrorResponse
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	//Extract ID
	id := chi.URLParam(r, "id")
	logging.Logger.Info("delete request", "id", id)

	if isEmpty(id) {
		WriteError(w, http.StatusBadRequest, "missing id", "")
		return
	}

	//Delete from DB
	deleteErr := h.Repo.DeleteSubscription(id)
	if deleteErr != nil {
		logging.Logger.Error("delete failed", "id", id, "error", deleteErr)
		WriteError(w, http.StatusInternalServerError, "failed to delete subscription", deleteErr.Error())
		return
	}

	logging.Logger.Info("subscription deleted", "id", id)
	w.WriteHeader(http.StatusNoContent)
}

// CalculateTotalCost godoc
// @Summary Calculate total subscription cost
// @Description Calculates total cost between two dates, optionally filtered by user_id and service_name
// @Tags subscriptions
// @Produce json
// @Param from query string true "Start date (MM-YYYY)"
// @Param to query string true "End date (MM-YYYY)"
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service name"
// @Success 200 {object} map[string]int
// @Failure 400 {object} http.ErrorResponse
// @Failure 500 {object} http.ErrorResponse
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) TotalCost(w http.ResponseWriter, r *http.Request) {
	// Extract query params
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")

	logging.Logger.Info("total cost request",
		"from", from,
		"to", to,
		"user_id", userID,
		"service_name", serviceName,
	)

	//Validate required params
	if isEmpty(from) || isEmpty(to) {
		WriteError(w, http.StatusBadRequest, "missing query params", "'from' and 'to' are required")
		return
	}

	//Parse dates
	fromDate, fromErr := time.Parse("01-2006", from)
	if fromErr != nil {
		logging.Logger.Error("invalid 'from' format", "value", from, "error", fromErr)
		WriteError(w, http.StatusBadRequest, "invalid 'from' format", "expected MM-YYYY")
		return
	}

	toDate, toErr := time.Parse("01-2006", to)
	if toErr != nil {
		logging.Logger.Error("invalid 'to' format", "value", to, "error", toErr)
		WriteError(w, http.StatusBadRequest, "invalid 'to' format", "expected MM-YYYY")
		return
	}

	//Convert to YYYY-MM-DD for DB
	fromStr := fromDate.Format("2006-01-02")
	toStr := toDate.Format("2006-01-02")

	//Calculate total cost
	total, calcErr := h.Repo.CalculateTotalCost(fromStr, toStr, userID, serviceName)
	if calcErr != nil {
		logging.Logger.Error("failed to calculate total cost", "error", calcErr)
		WriteError(w, http.StatusInternalServerError, "failed to calculate total cost", calcErr.Error())
		return
	}

	//Return result
	logging.Logger.Info("total cost calculated", "total", total)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"total": total})
}
