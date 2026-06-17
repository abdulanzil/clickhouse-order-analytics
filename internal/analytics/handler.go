package analytics

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Handler exposes ingestion and analytics over HTTP.
type Handler struct {
	repository *Repository
}

// NewHandler creates a Handler backed by the given repository.
func NewHandler(repository *Repository) *Handler {
	return &Handler{repository: repository}
}

type eventRequest struct {
	EventTime   *time.Time `json:"eventTime"`
	OrderID     string     `json:"orderId"`
	ProductID   string     `json:"productId"`
	Category    string     `json:"category"`
	Quantity    uint32     `json:"quantity"`
	AmountMinor int64      `json:"amountMinor"`
}

type revenueResponse struct {
	Hour         time.Time `json:"hour"`
	Category     string    `json:"category"`
	OrderCount   uint64    `json:"orderCount"`
	RevenueMinor int64     `json:"revenueMinor"`
}

// IngestEvents handles POST /events with a JSON array of events.
func (h *Handler) IngestEvents(w http.ResponseWriter, r *http.Request) {
	var requests []eventRequest
	if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(requests) == 0 {
		writeError(w, http.StatusBadRequest, "at least one event is required")
		return
	}

	events := make([]OrderEvent, 0, len(requests))
	for _, request := range requests {
		event, err := request.toOrderEvent()
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		events = append(events, event)
	}

	if err := h.repository.IngestEvents(r.Context(), events); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to ingest events")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]int{"ingested": len(events)})
}

// GetRevenue handles GET /analytics/revenue?from=&to=&category=.
func (h *Handler) GetRevenue(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseTimeRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	rollup, err := h.repository.RevenueByHour(r.Context(), from, to, r.URL.Query().Get("category"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load revenue")
		return
	}

	writeJSON(w, http.StatusOK, toRevenueResponses(rollup))
}

func (request eventRequest) toOrderEvent() (OrderEvent, error) {
	if request.ProductID == "" || request.Category == "" || request.Quantity == 0 || request.AmountMinor <= 0 {
		return OrderEvent{}, errInvalidEvent
	}

	eventTime := time.Now().UTC()
	if request.EventTime != nil {
		eventTime = request.EventTime.UTC()
	}

	orderID := uuid.New()
	if request.OrderID != "" {
		parsed, err := uuid.Parse(request.OrderID)
		if err != nil {
			return OrderEvent{}, errInvalidOrderID
		}
		orderID = parsed
	}

	return OrderEvent{
		EventTime:   eventTime,
		OrderID:     orderID,
		ProductID:   request.ProductID,
		Category:    request.Category,
		Quantity:    request.Quantity,
		AmountMinor: request.AmountMinor,
	}, nil
}

func parseTimeRange(rawFrom, rawTo string) (time.Time, time.Time, error) {
	to := time.Now().UTC()
	if rawTo != "" {
		parsed, err := time.Parse(time.RFC3339, rawTo)
		if err != nil {
			return time.Time{}, time.Time{}, errInvalidTimeRange
		}
		to = parsed
	}

	from := to.Add(-24 * time.Hour)
	if rawFrom != "" {
		parsed, err := time.Parse(time.RFC3339, rawFrom)
		if err != nil {
			return time.Time{}, time.Time{}, errInvalidTimeRange
		}
		from = parsed
	}

	return from, to, nil
}

func toRevenueResponses(rollup []HourlyRevenue) []revenueResponse {
	responses := make([]revenueResponse, 0, len(rollup))
	for _, row := range rollup {
		responses = append(responses, revenueResponse{
			Hour:         row.Hour,
			Category:     row.Category,
			OrderCount:   row.OrderCount,
			RevenueMinor: row.RevenueMinor,
		})
	}
	return responses
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
