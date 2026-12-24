package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestIPRateLimiterAllowsBurstThenBlocks(t *testing.T) {
	limiter := newIPRateLimiter(60, 3)
	now := time.Now()

	for i := range 3 {
		if !limiter.allow("1.1.1.1", now) {
			t.Fatalf("request %d blocked within burst", i+1)
		}
	}
	if limiter.allow("1.1.1.1", now) {
		t.Fatal("request over burst allowed")
	}
	if !limiter.allow("2.2.2.2", now) {
		t.Fatal("other client blocked")
	}
	if !limiter.allow("1.1.1.1", now.Add(time.Second)) {
		t.Fatal("token was not refilled after one second")
	}
}

func TestIPRateLimiterDropsIdleVisitors(t *testing.T) {
	limiter := newIPRateLimiter(60, 1)
	now := time.Now()

	limiter.allow("1.1.1.1", now)
	limiter.allow("2.2.2.2", now.Add(limiterIdleTTL+limiterCleanupInterval+time.Second))

	if _, ok := limiter.visitors["1.1.1.1"]; ok {
		t.Fatal("idle visitor was not removed")
	}
}

func TestRateLimitMiddlewareReturns429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(rateLimit(60, 1))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	codes := make([]int, 0, 2)
	for range 2 {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		router.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}

	if codes[0] != http.StatusOK || codes[1] != http.StatusTooManyRequests {
		t.Fatalf("unexpected status codes: %v", codes)
	}
}

func TestRateLimitDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(rateLimit(0, 0))
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusOK) })

	for range 5 {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("disabled limiter blocked request: %d", rec.Code)
		}
	}
}
