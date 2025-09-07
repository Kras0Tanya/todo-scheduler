package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// jwtSecret should be configurable in real production
var jwtSecret = []byte("super-secret")

// configuration injected into handlers
type AuthConfig struct {
	Password string
	Hash     string
}

// structure for incoming request
type signinReq struct {
	Password string `json:"password"`
}

// structure for response
type signinResp struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// passwordHash calculates SHA256 of the password
func passwordHash(p string) string {
	sum := sha256.Sum256([]byte(p))
	return hex.EncodeToString(sum[:])
}

// signinHandler handles POST /api/signin
func signinHandler(cfg AuthConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not supported")
			return
		}

		var req signinReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Error reading JSON")
			return
		}

		if cfg.Password == "" {
			writeJSONError(w, http.StatusInternalServerError, "Password not set on server")
			return
		}

		if req.Password != cfg.Password {
			writeJSONError(w, http.StatusUnauthorized, "Invalid password")
			return
		}

		// create token with password hash
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"hash":   cfg.Hash,
			"exp":    time.Now().Add(8 * time.Hour).Unix(),
			"iat":    time.Now().Unix(),
			"issuer": "todo-scheduler",
		})

		tokenStr, err := token.SignedString(jwtSecret)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "Error generating token")
			return
		}

		writeJSON(w, signinResp{Token: tokenStr})
	}
}

// authMiddleware checks the token from cookie "token"
func authMiddleware(cfg AuthConfig, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// if password is not set, protection is disabled
		if cfg.Password == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, "Not authorized")
			return
		}

		tok, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})
		if err != nil || !tok.Valid {
			writeJSONError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			writeJSONError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		if claims["hash"] != cfg.Hash {
			writeJSONError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		next(w, r)
	}
}
