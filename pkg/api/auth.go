package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("super-secret")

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
func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not supported"}`, http.StatusMethodNotAllowed)
		return
	}

	var req signinReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, signinResp{Error: "Error reading JSON"})
		return
	}

	envPass := os.Getenv("TODO_PASSWORD")
	if envPass == "" {
		writeJSON(w, signinResp{Error: "Password not set on server"})
		return
	}

	if req.Password != envPass {
		w.WriteHeader(http.StatusUnauthorized)
		writeJSON(w, signinResp{Error: "Invalid password"})
		return
	}

	// create token with password hash
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"hash":   passwordHash(envPass),
		"exp":    time.Now().Add(8 * time.Hour).Unix(),
		"iat":    time.Now().Unix(),
		"issuer": "todo-scheduler",
	})

	tokenStr, err := token.SignedString(jwtSecret)
	if err != nil {
		writeJSON(w, signinResp{Error: "Error generating token"})
		return
	}

	writeJSON(w, signinResp{Token: tokenStr})
}

// authMiddleware checks the token from cookie "token"
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		envPass := os.Getenv("TODO_PASSWORD")
		if envPass == "" {
			// if password is not set, protection is disabled
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "Not authorized"})
			return
		}

		tok, err := jwt.Parse(cookie.Value, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})
		if err != nil || !tok.Valid {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "Invalid token"})
			return
		}

		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "Invalid token"})
			return
		}

		if claims["hash"] != passwordHash(envPass) {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]string{"error": "Invalid token"})
			return
		}

		next(w, r)
	}
}
