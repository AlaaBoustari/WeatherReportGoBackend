package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
)

type tokenVerifier func(ctx context.Context, token string) (userID string, err error)

func cognitoVerifier(issuer, clientID string) tokenVerifier {
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 5 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, issuer+"/.well-known/jwks.json")
	return newTokenVerifier(issuer, clientID, keys)
}

func registerProtectedRoutes(router *gin.Engine, verify tokenVerifier) {
	router.GET("/api/me", requireAccessToken(verify), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"sub": c.GetString("sub")})
	})
}

func newTokenVerifier(issuer, clientID string, keys oidc.KeySet) tokenVerifier {
	verifier := oidc.NewVerifier(issuer, keys, &oidc.Config{
		SupportedSigningAlgs: []string{oidc.RS256},
		SkipClientIDCheck: true,
	})

	return func(ctx context.Context, raw string) (string, error) {
		token, err := verifier.Verify(ctx, raw)
		if err != nil {
			return "", err
		}
		var claims struct {
			ClientID string `json:"client_id"`
			TokenUse string `json:"token_use"`
		}
		if err := token.Claims(&claims); err != nil {
			return "", err
		}
		if claims.TokenUse != "access" || claims.ClientID != clientID || token.Subject == "" {
			return "", errors.New("invalid access token claims")
		}
		return token.Subject, nil
	}
}

func requireAccessToken(verify tokenVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, raw, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		raw = strings.TrimSpace(raw)
		if ok && strings.EqualFold(scheme, "Bearer") && raw != "" {
			sub, err := verify(c.Request.Context(), raw)
			if err == nil {
				c.Set("sub", sub)
				c.Next()
				return
			}
		}
		c.Header("WWW-Authenticate", "Bearer")
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	}
}
