package google

import (
	"context"
	"fmt"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	ggoogle "golang.org/x/oauth2/google"

	"github.com/hikuga/sewerp/backend/internal/modules/iam/entities"
)

// Provider verifies Google ID tokens and exchanges authorization codes with PKCE.
type Provider struct {
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func New(clientID, clientSecret, redirectURL string) *Provider {
	oauthCfg := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "email", "profile"},
		Endpoint:     ggoogle.Endpoint,
	}
	ctx := context.Background()
	keySet := oidc.NewRemoteKeySet(ctx, "https://www.googleapis.com/oauth2/v3/certs")
	verifier := oidc.NewVerifier("https://accounts.google.com", keySet, &oidc.Config{
		ClientID: clientID,
	})
	return &Provider{oauth: oauthCfg, verifier: verifier}
}

// AuthCodeURL returns the Google consent URL with PKCE S256 challenge.
func (p *Provider) AuthCodeURL(state, codeVerifier string) string {
	challenge := oauth2.S256ChallengeOption(codeVerifier)
	return p.oauth.AuthCodeURL(state, challenge, oauth2.AccessTypeOffline)
}

// Exchange validates the code and the returned ID token, then normalizes the claims.
func (p *Provider) Exchange(ctx context.Context, code, codeVerifier string) (entities.GoogleIdentity, error) {
	token, err := p.oauth.Exchange(ctx, code, oauth2.VerifierOption(codeVerifier))
	if err != nil {
		return entities.GoogleIdentity{}, fmt.Errorf("exchange google code: %w", err)
	}

	rawID, ok := token.Extra("id_token").(string)
	if !ok || rawID == "" {
		return entities.GoogleIdentity{}, fmt.Errorf("google response has no id_token")
	}
	idToken, err := p.verifier.Verify(ctx, rawID)
	if err != nil {
		return entities.GoogleIdentity{}, fmt.Errorf("verify google id token: %w", err)
	}

	var claims struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return entities.GoogleIdentity{}, fmt.Errorf("read google claims: %w", err)
	}

	return entities.GoogleIdentity{
		Sub:           claims.Sub,
		Email:         strings.ToLower(strings.TrimSpace(claims.Email)),
		EmailVerified: claims.EmailVerified,
		Name:          strings.TrimSpace(claims.Name),
		Picture:       strings.TrimSpace(claims.Picture),
		AccessToken:   token.AccessToken,
		RefreshToken:  token.RefreshToken,
		IDToken:       rawID,
		TokenExpiry:   token.Expiry,
	}, nil
}
