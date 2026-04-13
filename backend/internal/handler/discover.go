package handler

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ia-generative/backend/internal/config"
	"github.com/ia-generative/backend/internal/model"
	"github.com/ia-generative/backend/internal/service"
)

type DiscoverHandler struct {
	cfg *config.Config
	svc *service.DummyService
}

func NewDiscoverHandler(cfg *config.Config, svc *service.DummyService) *DiscoverHandler {
	return &DiscoverHandler{cfg: cfg, svc: svc}
}

type discoverOutput struct {
	Body model.Discover
}

func (h *DiscoverHandler) Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "discover",
		Method:      http.MethodGet,
		Path:        "/discover",
		Summary:     "Discover OIDC endpoints",
		Description: "Returns the OIDC/OAuth2 endpoints for the authentication provider.",
		Tags:        []string{"Auth"},
	}, func(ctx context.Context, _ *struct{}) (*discoverOutput, error) {
		return &discoverOutput{Body: h.baseResponse(h.cfg.KeycloakClientID)}, nil
	})
}

func (h *DiscoverHandler) baseResponse(clientID string) model.Discover {
	base := strings.TrimRight(h.cfg.KeycloakPublicURI, "/")
	prefix := "/realms/" + h.cfg.KeycloakRealm + "/protocol/openid-connect"
	return model.Discover{
		AuthUrl:   base + prefix + "/auth",
		TokenUrl:  base + prefix + "/token",
		LogoutUrl: base + prefix + "/logout",
		ClientID:  clientID,
	}
}
