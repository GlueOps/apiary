package bee

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	apiary "github.com/glueops/apiary/sdk/go"
)

// An agent whose credential is rejected logs this error every two seconds, and
// it is the only explanation an operator gets on the host. It used to read
// `401 Unauthorized %!s(*string=0x...) (%!s(*string=0x...))`.
func TestAnAPIErrorSaysWhatTheServerSaid(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"title":"Unauthorized","status":401,"detail":"invalid agent credential"}`))
	}))
	defer srv.Close()

	c, err := NewClient(srv.URL, "pub", "secret")
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.FleetAPI.FleetBeeHeartbeat(context.Background()).
		HeartbeatRequestBody(*apiary.NewHeartbeatRequestBody()).Execute()
	if err == nil {
		t.Fatal("a 401 returned no error")
	}
	if got, want := err.Error(), "401 Unauthorized: invalid agent credential"; got != want {
		t.Fatalf("error reads %q, want %q", got, want)
	}
}
