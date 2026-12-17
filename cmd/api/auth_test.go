package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
)

func TestMe(t *testing.T) {
	const issuer = "https://issuer.example"
	const clientID = "browser"
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	keys := &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&key.PublicKey}}
	registerProtectedRoutes(router, newTokenVerifier(issuer, clientID, keys))

	tests := []struct {
		name   string
		change func(map[string]any)
		status int
	}{
		{name: "valid", status: http.StatusOK},
		{name: "missing", status: http.StatusUnauthorized},
		{name: "invalid", status: http.StatusUnauthorized},
		{name: "wrong signature", status: http.StatusUnauthorized},
		{name: "expired", status: http.StatusUnauthorized, change: func(claims map[string]any) {
			claims["exp"] = time.Now().Add(-time.Hour).Unix()
		}},
		{name: "ID token", status: http.StatusUnauthorized, change: func(claims map[string]any) {
			claims["token_use"] = "id"
		}},
		{name: "wrong client", status: http.StatusUnauthorized, change: func(claims map[string]any) {
			claims["client_id"] = "other"
		}},
		{name: "wrong issuer", status: http.StatusUnauthorized, change: func(claims map[string]any) {
			claims["iss"] = "https://other.example"
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
			switch tc.name {
			case "missing":
			case "invalid":
				req.Header.Set("Authorization", "Bearer invalid")
			default:
				claims := map[string]any{
					"iss": issuer, "client_id": clientID, "sub": "farmer-123",
					"token_use": "access", "exp": time.Now().Add(time.Hour).Unix(),
				}
				if tc.change != nil {
					tc.change(claims)
				}
				raw := signTestToken(t, key, claims, tc.name == "wrong signature")
				req.Header.Set("Authorization", "Bearer "+raw)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d. Body: %s", response.Code, tc.status, response.Body.String())
			}
			if tc.status == http.StatusOK && response.Body.String() != `{"sub":"farmer-123"}` {
				t.Fatalf("unexpected response: %s", response.Body.String())
			}
		})
	}
}

func signTestToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any, corrupt bool) string {
	t.Helper()
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}

	encode := base64.RawURLEncoding.EncodeToString
	message := encode([]byte(`{"alg":"RS256","typ":"JWT"}`)) + "." + encode(payload)
	digest := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	if corrupt {
		signature[0] ^= 1
	}
	return message + "." + encode(signature)
}
