package main

// Optional Google Drive / email linking (v0.3.0 setup wizard).
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0.
//
// Plain rules: only the OAuth client ID is stored in settings. No password
// is ever asked for or stored. Sign-in happens on Google's own page with
// PKCE, tokens stay in a private file on this PC, and Disconnect revokes
// and deletes them. Local editing always works without sign-in.

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const googleScopes = "openid email https://www.googleapis.com/auth/drive.file"

type googleToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Email        string `json:"email,omitempty"`
	ExpiresAt    int64  `json:"expires_at,omitempty"`
}

var pendingVerifier string // PKCE verifier for the sign-in in progress

func tokenFile() string { return filepath.Join(dataDir, "google-token.json") }

func loadToken() *googleToken {
	data, err := os.ReadFile(tokenFile())
	if err != nil {
		return nil
	}
	var t googleToken
	if json.Unmarshal(data, &t) != nil || t.AccessToken == "" {
		return nil
	}
	return &t
}

func accountStatus() map[string]interface{} {
	s := loadSettings()
	clientID := s.GoogleClientID
	if clientID == "" {
		clientID = os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	}
	t := loadToken()
	status := map[string]interface{}{
		"configured": clientID != "",
		"connected":  t != nil,
		"scopes":     strings.Fields(googleScopes),
		"note": "Optional and online-only. Paste your own Google OAuth client ID " +
			"(Desktop app type) in Settings to enable. No password is collected " +
			"or stored. Local editing works without sign-in.",
	}
	if t != nil && t.Email != "" {
		status["email"] = t.Email
	}
	return status
}

func randomString(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// handleOAuthStart sends the browser to Google's sign-in page (PKCE).
func handleOAuthStart(w http.ResponseWriter, r *http.Request) {
	s := loadSettings()
	clientID := s.GoogleClientID
	if clientID == "" {
		clientID = os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	}
	if clientID == "" {
		sendJSON(w, 400, map[string]interface{}{"ok": false,
			"error": "Paste your Google OAuth client ID in Settings first (setup steps are on that page)."})
		return
	}
	pendingVerifier = randomString(32)
	sum := sha256.Sum256([]byte(pendingVerifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	redirect := fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", realPort)
	q := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirect},
		"response_type":         {"code"},
		"scope":                 {googleScopes},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent"},
		"state":                 {randomString(8)},
	}
	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusFound)
}

// handleOAuthCallback exchanges the one-time code for tokens (PKCE, no secret).
func handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	headers(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	code := r.URL.Query().Get("code")
	if code == "" || pendingVerifier == "" {
		_, _ = w.Write([]byte("<p>Sign-in did not complete. <a href=\"/local-host\">Back to Settings</a></p>"))
		return
	}
	s := loadSettings()
	clientID := s.GoogleClientID
	if clientID == "" {
		clientID = os.Getenv("GOOGLE_OAUTH_CLIENT_ID")
	}
	form := url.Values{
		"code":          {code},
		"client_id":     {clientID},
		"redirect_uri":  {fmt.Sprintf("http://127.0.0.1:%d/oauth/callback", realPort)},
		"grant_type":    {"authorization_code"},
		"code_verifier": {pendingVerifier},
	}
	pendingVerifier = ""
	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		_, _ = w.Write([]byte("<p>Could not reach Google. Local editing still works. <a href=\"/local-host\">Back to Settings</a></p>"))
		return
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 65536))
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Error        string `json:"error"`
	}
	_ = json.Unmarshal(body, &tok)
	if tok.AccessToken == "" {
		_, _ = w.Write([]byte("<p>Google did not accept that client ID for a desktop sign-in (" +
			tok.Error + "). Check the setup steps in Settings: use a Desktop app " +
			"OAuth client. Local editing still works without sign-in. " +
			"<a href=\"/local-host\">Back to Settings</a></p>"))
		return
	}
	gt := googleToken{AccessToken: tok.AccessToken, RefreshToken: tok.RefreshToken,
		ExpiresAt: time.Now().Unix() + tok.ExpiresIn}
	// Best effort: note which email connected, for the Settings page.
	req, _ := http.NewRequest(http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	if ures, err := client.Do(req); err == nil {
		ubody, _ := io.ReadAll(io.LimitReader(ures.Body, 65536))
		ures.Body.Close()
		var info struct {
			Email string `json:"email"`
		}
		_ = json.Unmarshal(ubody, &info)
		gt.Email = info.Email
	}
	data, _ := json.MarshalIndent(gt, "", "  ")
	_ = os.WriteFile(tokenFile(), append(data, '\n'), 0600)
	_, _ = w.Write([]byte("<p>Connected. You can close this tab and use BentoPDF locally as usual. " +
		"<a href=\"/local-host\">Back to Settings</a></p>"))
}

// handleDisconnect revokes the token with Google and deletes it locally.
func handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if t := loadToken(); t != nil {
		token := t.RefreshToken
		if token == "" {
			token = t.AccessToken
		}
		client := &http.Client{Timeout: 15 * time.Second}
		if res, err := client.PostForm("https://oauth2.googleapis.com/revoke",
			url.Values{"token": {token}}); err == nil {
			res.Body.Close()
		}
	}
	_ = os.Remove(tokenFile())
	sendJSON(w, 200, map[string]interface{}{"ok": true, "connected": false,
		"note": "Disconnected and revoked. Local editing keeps working."})
}
