package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/ia-generative/backend/internal/config"
	"github.com/ia-generative/backend/internal/ctxkeys"
	"github.com/ia-generative/backend/internal/service"
)

type DummyHandler struct {
	svc    *service.DummyService
	cfg    *config.Config
	logger *zap.Logger
}

func NewDummyHandler(svc *service.DummyService, cfg *config.Config, logger *zap.Logger) *DummyHandler {
	return &DummyHandler{svc: svc, cfg: cfg, logger: logger}
}

// bearerSec is reused across all protected operations.
var bearerSec = []map[string][]string{{"BearerAuth": {}}}

// ─── Timestamp ───────────────────────────────────────────────────────────────

type timestampOutput struct {
	Body struct {
		Timestamp string `json:"timestamp" doc:"Current server time (RFC3339)" example:"2024-01-01T00:00:00Z"`
	}
}

// ─── Users ───────────────────────────────────────────────────────────────────

type userMeOutput struct {
	Body struct {
		UserID   string    `json:"user_id"   doc:"Keycloak subject (sub claim)"`
		LastSeen time.Time `json:"last_seen" doc:"Last activity timestamp"`
	}
}

// ─── Items ───────────────────────────────────────────────────────────────────

// Item is the canonical item representation returned by the API.
type Item struct {
	ID        string    `json:"id"         doc:"Unique item identifier"`
	Name      string    `json:"name"       doc:"Item name"`
	CreatedAt time.Time `json:"created_at" doc:"Creation timestamp"`
}

type listItemsInput struct {
	Limit  int    `query:"limit"  minimum:"1" maximum:"100" default:"20" doc:"Max items to return"`
	Offset int    `query:"offset" minimum:"0"               default:"0"  doc:"Pagination offset"`
	Search string `query:"search" maxLength:"100"                        doc:"Optional name filter (substring)"`
}

type listItemsOutput struct {
	Body struct {
		Items  []Item `json:"items"`
		Total  int    `json:"total"  doc:"Total number of matching items"`
		Limit  int    `json:"limit"`
		Offset int    `json:"offset"`
	}
}

type createItemInput struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"200" doc:"Item name" example:"My awesome item"`
	}
}

type createItemOutput struct {
	Body Item
}

func (h *DummyHandler) Register(api huma.API) {
	// GET /timestamp — protected
	huma.Register(api, huma.Operation{
		OperationID: "get-timestamp",
		Method:      http.MethodGet,
		Path:        "/timestamp",
		Summary:     "Server timestamp",
		Description: "Returns the current server time and records the caller's last-seen timestamp.",
		Tags:        []string{"Misc"},
		Security:    bearerSec,
	}, func(ctx context.Context, _ *struct{}) (*timestampOutput, error) {
		userID, ok := ctx.Value(ctxkeys.UserID).(string)
		if !ok || userID == "" {
			// return nil, huma.Error401Unauthorized("authentication required")
			userID = "anonymous"
		}
		ts := h.svc.Timestamp(ctx, &service.TimestampRequest{UserID: userID})
		out := &timestampOutput{}
		out.Body.Timestamp = ts
		return out, nil
	})

	// GET /users/me — protected
	huma.Register(api, huma.Operation{
		OperationID: "get-current-user",
		Method:      http.MethodGet,
		Path:        "/users/me",
		Summary:     "Current user profile",
		Description: "Returns the profile of the authenticated user derived from the JWT claims.",
		Tags:        []string{"Users"},
		Security:    bearerSec,
	}, func(ctx context.Context, _ *struct{}) (*userMeOutput, error) {
		userID, ok := ctx.Value(ctxkeys.UserID).(string)
		if !ok || userID == "" {
			return nil, huma.Error401Unauthorized("authentication required")
		}
		out := &userMeOutput{}
		out.Body.UserID = userID
		out.Body.LastSeen = time.Now().UTC()
		return out, nil
	})

	// GET /items — protected, paginated list
	huma.Register(api, huma.Operation{
		OperationID: "list-items",
		Method:      http.MethodGet,
		Path:        "/items",
		Summary:     "List items",
		Description: "Returns a paginated list of items, optionally filtered by name.",
		Tags:        []string{"Items"},
		Security:    bearerSec,
	}, func(ctx context.Context, input *listItemsInput) (*listItemsOutput, error) {
		if _, ok := ctx.Value(ctxkeys.UserID).(string); !ok {
			return nil, huma.Error401Unauthorized("authentication required")
		}
		// Demo: generate synthetic items to illustrate request/response shape.
		// Replace with a real repository call in production.
		items := make([]Item, input.Limit)
		for i := range items {
			items[i] = Item{
				ID:        fmt.Sprintf("item-%04d", input.Offset+i+1),
				Name:      fmt.Sprintf("Item %d", input.Offset+i+1),
				CreatedAt: time.Now().UTC().Add(-time.Duration(i) * time.Hour),
			}
		}
		out := &listItemsOutput{}
		out.Body.Items = items
		out.Body.Total = 100
		out.Body.Limit = input.Limit
		out.Body.Offset = input.Offset
		return out, nil
	})

	// POST /items — protected, creates a new item
	huma.Register(api, huma.Operation{
		OperationID:   "create-item",
		Method:        http.MethodPost,
		Path:          "/items",
		Summary:       "Create item",
		Description:   "Creates a new item and returns the created resource.",
		Tags:          []string{"Items"},
		Security:      bearerSec,
		DefaultStatus: http.StatusCreated,
	}, func(ctx context.Context, input *createItemInput) (*createItemOutput, error) {
		if _, ok := ctx.Value(ctxkeys.UserID).(string); !ok {
			return nil, huma.Error401Unauthorized("authentication required")
		}
		return &createItemOutput{
			Body: Item{
				ID:        uuid.NewString(),
				Name:      input.Body.Name,
				CreatedAt: time.Now().UTC(),
			},
		}, nil
	})
}
