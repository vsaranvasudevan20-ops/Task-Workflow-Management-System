package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"taskmanager/internal/constants"

	"github.com/gin-gonic/gin"
	jwt "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const clientIPContextKey contextKey = "client_ip"

const (
	defaultAccessTTL  = 15 * time.Minute
	defaultRefreshTTL = 7 * 24 * time.Hour
)

type Claims struct {
	UserID    uint   `json:"user_id"`
	Role      string `json:"role"`
	Email     string `json:"email"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

type JWTAuth struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJWTAuth(secret string) *JWTAuth {
	return NewJWTAuthWithTTL(secret, defaultAccessTTL, defaultRefreshTTL)
}

func NewJWTAuthWithTTL(secret string, accessTTL, refreshTTL time.Duration) *JWTAuth {
	if secret == "" {
		bytes := make([]byte, 32)
		if _, err := rand.Read(bytes); err == nil {
			secret = base64.RawURLEncoding.EncodeToString(bytes)
		}
	}
	if accessTTL <= 0 {
		accessTTL = defaultAccessTTL
	}
	if refreshTTL <= 0 {
		refreshTTL = defaultRefreshTTL
	}
	return &JWTAuth{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (a *JWTAuth) GenerateAccessToken(userID uint, role, email string) (string, time.Time, error) {
	expiresAt := time.Now().Add(a.accessTTL)
	claims := Claims{
		UserID:    userID,
		Role:      role,
		Email:     email,
		TokenType: constants.TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.FormatUint(uint64(userID), 10),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(a.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (a *JWTAuth) GenerateRefreshToken(userID uint, role, email string) (string, time.Time, error) {
	expiresAt := time.Now().Add(a.refreshTTL)
	claims := Claims{
		UserID:    userID,
		Role:      role,
		Email:     email,
		TokenType: constants.TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   strconv.FormatUint(uint64(userID), 10),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(a.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

func (a *JWTAuth) ValidateAccessToken(tokenString string) (Claims, error) {
	return a.validateToken(tokenString, constants.TokenTypeAccess)
}

func (a *JWTAuth) ValidateRefreshToken(tokenString string) (Claims, error) {
	return a.validateToken(tokenString, constants.TokenTypeRefresh)
}

func (a *JWTAuth) validateToken(tokenString, wantType string) (Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New(constants.ErrorUnexpectedSigningMethod)
		}
		return a.secret, nil
	})
	if err != nil {
		return Claims{}, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return Claims{}, errors.New(constants.ErrorInvalidToken)
	}
	if claims.TokenType != wantType {
		return Claims{}, errors.New(constants.ErrorInvalidTokenType)
	}
	return *claims, nil
}

func (a *JWTAuth) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := bearerToken(c)
		if err != nil {
			log.Printf("%s ip=%s method=%s url=%s error=%v", constants.LogAuthenticationReject, c.ClientIP(), c.Request.Method, RequestURL(c.Request), err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": err.Error()}})
			return
		}
		claims, err := a.ValidateAccessToken(tokenString)
		if err != nil {
			log.Printf("%s ip=%s method=%s url=%s error=%v", constants.LogAuthenticationReject, c.ClientIP(), c.Request.Method, RequestURL(c.Request), err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": constants.ErrorInvalidAccessToken}})
			return
		}
		c.Set(constants.ContextUserID, claims.UserID)
		c.Set(constants.ContextUserRole, claims.Role)
		c.Set(constants.ContextUserEmail, claims.Email)
		c.Next()
	}
}

func (a *JWTAuth) RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get(constants.ContextUserRole)
		if !exists {
			log.Printf("%s ip=%s method=%s url=%s error=%s", constants.LogAuthenticationReject, c.ClientIP(), c.Request.Method, RequestURL(c.Request), constants.ErrorAuthenticationRequired)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"message": constants.ErrorAuthenticationRequired}})
			return
		}
		roleName, _ := role.(string)
		if !containsRole(roleName, roles) {
			log.Printf("%s ip=%s method=%s url=%s role=%s error=%s", constants.LogAuthenticationReject, c.ClientIP(), c.Request.Method, RequestURL(c.Request), roleName, constants.ErrorInsufficientPermissions)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"message": constants.ErrorInsufficientPermissions}})
			return
		}
		c.Next()
	}
}

func CurrentUser(c *gin.Context) (Claims, bool) {
	rawUserID, ok := c.Get(constants.ContextUserID)
	if !ok {
		return Claims{}, false
	}
	userID, ok := rawUserID.(uint)
	if !ok || userID == 0 {
		return Claims{}, false
	}
	rawRole, _ := c.Get(constants.ContextUserRole)
	role, _ := rawRole.(string)
	rawEmail, _ := c.Get(constants.ContextUserEmail)
	email, _ := rawEmail.(string)
	return Claims{
		UserID: userID,
		Role:   role,
		Email:  email,
	}, true
}

func bearerToken(c *gin.Context) (string, error) {
	token := strings.TrimSpace(c.GetHeader(constants.HeaderAuthorization))
	if token == "" {
		return "", errors.New(constants.ErrorMissingBearerToken)
	}
	parts := strings.SplitN(token, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], constants.BearerScheme) || strings.TrimSpace(parts[1]) == "" {
		return "", errors.New(constants.ErrorInvalidAuthorizationHead)
	}
	return strings.TrimSpace(parts[1]), nil
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; base-uri 'none'")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

func containsRole(role string, allowed []string) bool {
	for _, item := range allowed {
		if item == role {
			return true
		}
	}
	return false
}
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPContextKey, ip)
}

func ClientIPFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	ip, _ := ctx.Value(clientIPContextKey).(string)
	return ip
}

func RequestURL(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	if r.URL.Scheme != "" {
		return r.URL.String()
	}
	uri := r.URL.RequestURI()
	if r.Host == "" {
		return uri
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host + uri
}

func AuditLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Request = c.Request.WithContext(WithClientIP(c.Request.Context(), c.ClientIP()))

		c.Next()

		log.Printf(
			"%s method=%s url=%s status=%d duration=%s ip=%s",
			constants.LogRequest,
			c.Request.Method,
			RequestURL(c.Request),
			c.Writer.Status(),
			time.Since(start),
			c.ClientIP(),
		)
	}
}

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

// AuthRateLimit limits authentication attempts per client IP.
func AuthRateLimit(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	entries := make(map[string]*rateLimitEntry)

	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}

		now := time.Now()
		ip := c.ClientIP()

		mu.Lock()
		entry := entries[ip]
		if entry == nil || !now.Before(entry.resetAt) {
			entry = &rateLimitEntry{resetAt: now.Add(window)}
			entries[ip] = entry
		}
		entry.count++
		remaining := entry.count
		mu.Unlock()

		if remaining > maxAttempts {
			c.Header("Retry-After", fmt.Sprintf("%d", int(time.Until(entry.resetAt).Seconds())))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": gin.H{"message": "too many requests"}})
			return
		}

		c.Next()
	}
}
