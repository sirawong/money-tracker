package handler_test

import (
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/internal/handler/middleware"
	"github.com/siraphopw/money-tracker/pkg/token"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// injectAuth is a test middleware that sets a fake auth payload in the context.
func injectAuth(userID uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.AuthPayloadKey, &token.Payload{UserID: userID})
		c.Next()
	}
}

// doRequest performs an HTTP request against the provided router.
func doRequest(r *gin.Engine, method, url, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}
