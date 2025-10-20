package health

import (
	"context"
	"net/http"
	"time"

	"github.com/victoragudo/go-ecommerce-api/app/api"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *Handler {
	return &Handler{
		db: db,
	}
}

type Response struct {
	Status string `json:"status"`
}

type ReadyResponse struct {
	Status   string            `json:"status"`
	Database string            `json:"database"`
	Checks   map[string]string `json:"checks"`
}

func (h *Handler) HandleHealth(w http.ResponseWriter, _ *http.Request) {
	response := Response{
		Status: "ok",
	}
	api.OKResponse(w, response)
}

func (h *Handler) HandleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	checks := make(map[string]string)
	overallStatus := "ready"
	dbStatus := "ok"

	sqlDB, err := h.db.DB()
	if err != nil {
		dbStatus = "error"
		overallStatus = "not_ready"
		checks["database"] = "failed to get database connection"
	} else {
		if err := sqlDB.PingContext(ctx); err != nil {
			dbStatus = "error"
			overallStatus = "not_ready"
			checks["database"] = "database ping failed"
		} else {
			checks["database"] = "ok"
		}
	}

	response := ReadyResponse{
		Status:   overallStatus,
		Database: dbStatus,
		Checks:   checks,
	}

	if overallStatus == "not_ready" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	api.OKResponse(w, response)
}
