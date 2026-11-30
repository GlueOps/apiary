package config

import "testing"

func TestOAuthRedirectBaseDefaultsToBaseURL(t *testing.T) {
	c := &Config{BaseURL: "https://apiary.example.com"}
	c.applyDerivedDefaults()
	if c.OAuthRedirectBase != "https://apiary.example.com" {
		t.Fatalf("OAuthRedirectBase = %q; unset, providers get a relative redirect_uri and refuse it",
			c.OAuthRedirectBase)
	}

	c = &Config{BaseURL: "https://ui.example.com", OAuthRedirectBase: "https://api.example.com"}
	c.applyDerivedDefaults()
	if c.OAuthRedirectBase != "https://api.example.com" {
		t.Fatalf("an explicit OAUTH_REDIRECT_BASE was overwritten: %q", c.OAuthRedirectBase)
	}
}
