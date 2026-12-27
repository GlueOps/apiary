package me

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/buildinfo"
)

type GetVersionResponse struct {
	Body struct {
		Version string `json:"version" example:"v1.4.0" doc:"Release tag, or dev-<short commit> for a source build, or dev."`
		Commit  string `json:"commit" example:"2d3d7ca" doc:"Short commit the server was built from, or none."`
		Date    string `json:"date" example:"2026-11-29T18:20:00Z" doc:"Build time, UTC, or unknown."`
	}
}

// RegisterVersion exposes the server's build stamp to signed-in users.
//
// For the UI, which shows it beside Sign out: an operator comparing what the
// fleet runs against what the control plane runs, or reporting a bug, needs
// the build without shelling into the container.
//
// Signed-in only, deliberately. An exact build is a small gift to anyone
// matching a deployment against published advisories, and nobody who cannot
// sign in has a use for it.
func RegisterVersion(hapi huma.API) {
	huma.Register(hapi, huma.Operation{
		OperationID: "version-get",
		Method:      http.MethodGet,
		Path:        "/version",
		Summary:     "Get the server version",
		Description: "The build stamp of the running control plane: version, commit and build date.",
		Tags:        []string{"Profile"},
		Security:    apimiddleware.SecurityUserOnly,
	}, func(ctx context.Context, _ *struct{}) (*GetVersionResponse, error) {
		if p, ok := apimiddleware.PrincipalFromContext(ctx); !ok || p.UserID == nil {
			return nil, huma.Error401Unauthorized("not authenticated")
		}
		out := &GetVersionResponse{}
		out.Body.Version = buildinfo.Version
		out.Body.Commit = buildinfo.Commit
		out.Body.Date = buildinfo.Date
		return out, nil
	})
}
