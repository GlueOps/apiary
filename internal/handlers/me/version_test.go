package me

import (
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/glueops/apiary/internal/apimiddleware"
	"github.com/glueops/apiary/internal/buildinfo"
	"github.com/google/uuid"
)

// withPrincipal stands in for the auth middleware, which is tested on its own.
func withPrincipal(p *apimiddleware.Principal) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if p != nil {
			ctx = huma.WithContext(ctx, apimiddleware.WithPrincipal(ctx.Context(), p))
		}
		next(ctx)
	}
}

func TestVersionReportsTheBuildStamp(t *testing.T) {
	prev := [3]string{buildinfo.Version, buildinfo.Commit, buildinfo.Date}
	t.Cleanup(func() { buildinfo.Version, buildinfo.Commit, buildinfo.Date = prev[0], prev[1], prev[2] })
	buildinfo.Version, buildinfo.Commit, buildinfo.Date = "dev-2d3d7ca", "2d3d7ca", "2026-11-29T18:20:00Z"

	_, api := humatest.New(t)
	uid := uuid.New()
	api.UseMiddleware(withPrincipal(&apimiddleware.Principal{UserID: &uid}))
	RegisterVersion(api)

	resp := api.Get("/version")
	if resp.Code != http.StatusOK {
		t.Fatalf("status %d: %s", resp.Code, resp.Body.String())
	}
	body := resp.Body.String()
	for _, want := range []string{`"version":"dev-2d3d7ca"`, `"commit":"2d3d7ca"`, `"date":"2026-11-29T18:20:00Z"`} {
		if !strings.Contains(body, want) {
			t.Errorf("response is missing %s: %s", want, body)
		}
	}
}

// Without a signed-in user the build is not disclosed: an exact version is
// only useful to someone matching the deployment against advisories.
func TestVersionRefusesWithoutAUser(t *testing.T) {
	_, api := humatest.New(t)
	api.UseMiddleware(withPrincipal(nil))
	RegisterVersion(api)

	if resp := api.Get("/version"); resp.Code != http.StatusUnauthorized {
		t.Fatalf("an anonymous request got %d, want 401: %s", resp.Code, resp.Body.String())
	}
}
