package middleware_test

import (
	"context"
	"github.com/VanceMichael/gzheritage/internal/middleware"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPTimeoutPreservesCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	called := false
	handler := middleware.Timeout(time.Minute, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Context().Err() == nil {
			t.Fatal("caller cancellation was lost")
		}
	}))
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Fatal("handler not invoked")
	}
}
