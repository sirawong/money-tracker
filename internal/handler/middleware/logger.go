package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/siraphopw/money-tracker/pkg/logger"
)

type LoggerMiddlewareConfig struct {
	SkipPaths       []string
	SensitiveFields []string
	LogRequestBody  bool
	LogResponseBody bool
	MaxBodyLogSize  int
}

var defaultLoggerConfig = LoggerMiddlewareConfig{
	SkipPaths: []string{"/health"},
	SensitiveFields: []string{
		"password", "token", "access_token", "refresh_token",
		"api_key", "secret", "authorization", "credit_card",
	},
	LogRequestBody:  true,
	LogResponseBody: false,
	MaxBodyLogSize:  1024,
}

func GinSlog() gin.HandlerFunc {
	return GinSlogWithConfig(defaultLoggerConfig)
}

func GinSlogWithConfig(config LoggerMiddlewareConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		if shouldSkipPath(path, config.SkipPaths) {
			c.Next()
			return
		}

		raw := c.Request.URL.RawQuery
		if raw != "" {
			path = path + "?" + raw
		}

		requestID := uuid.New().String()
		c.Header("X-Request-ID", requestID)

		ctx := logger.WithFields(c.Request.Context(),
			"request_id", requestID,
			"method", c.Request.Method,
			"path", path,
			"ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
		)

		c.Request = c.Request.WithContext(ctx)

		logger.InfoContext(ctx, "Request started")

		if config.LogRequestBody && shouldLogBody(c.Request.Method) {
			logRequestBody(ctx, c, config)
		}

		var responseBody *bytes.Buffer
		if config.LogResponseBody {
			responseBody = &bytes.Buffer{}
			c.Writer = &responseWriter{
				ResponseWriter: c.Writer,
				body:           responseBody,
			}
		}

		c.Next()

		latency := time.Since(start)

		if config.LogResponseBody && responseBody != nil {
			logResponseBody(ctx, responseBody, config)
		}

		logger.InfoContext(ctx, "Request completed",
			"status", c.Writer.Status(),
			"latency", latency.String(),
			"latency_ms", latency.Nanoseconds()/1000000,
			"response_size", c.Writer.Size(),
		)

		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.ErrorContext(ctx, err)
			}
		}
	}
}

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func shouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

func shouldLogBody(method string) bool {
	return method == "POST" || method == "PUT" || method == "PATCH"
}

func logRequestBody(ctx context.Context, c *gin.Context, config LoggerMiddlewareConfig) {
	if c.Request.Body == nil {
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.WarnContext(ctx, "Failed to read request body", "error", err.Error())
		return
	}

	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	if len(body) > config.MaxBodyLogSize {
		logger.DebugContext(ctx, "Request body too large, skipping log",
			"body_size", len(body),
			"max_size", config.MaxBodyLogSize,
		)
		return
	}

	if isJSONContent(c.GetHeader("Content-Type")) {
		sanitizedBody := sanitizeJSON(body, config.SensitiveFields)
		logger.DebugContext(ctx, "Request body", "body", sanitizedBody)
	} else {
		logger.DebugContext(ctx, "Request body (non-JSON)",
			"content_type", c.GetHeader("Content-Type"),
			"body_size", len(body),
		)
	}
}

func logResponseBody(ctx context.Context, responseBody *bytes.Buffer, config LoggerMiddlewareConfig) {
	body := responseBody.Bytes()

	if len(body) > config.MaxBodyLogSize {
		logger.DebugContext(ctx, "Response body too large, skipping log",
			"body_size", len(body),
			"max_size", config.MaxBodyLogSize,
		)
		return
	}

	if len(body) > 0 && body[0] == '{' {
		sanitizedBody := sanitizeJSON(body, config.SensitiveFields)
		logger.DebugContext(ctx, "Response body", "body", sanitizedBody)
	}
}

func isJSONContent(contentType string) bool {
	return strings.Contains(strings.ToLower(contentType), "application/json")
}

func sanitizeJSON(body []byte, sensitiveFields []string) map[string]any {
	var data map[string]any
	if err := json.Unmarshal(body, &data); err != nil {
		return map[string]any{
			"error":    "failed_to_parse_json",
			"raw_size": len(body),
		}
	}

	sanitizeMap(data, sensitiveFields)

	return data
}

func sanitizeMap(data map[string]any, sensitiveFields []string) {
	for key, value := range data {
		if isSensitiveField(key, sensitiveFields) {
			data[key] = "[REDACTED]"
			continue
		}

		switch v := value.(type) {
		case map[string]any:
			sanitizeMap(v, sensitiveFields)
		case []any:
			sanitizeSlice(v, sensitiveFields)
		}
	}
}

func sanitizeSlice(slice []any, sensitiveFields []string) {
	for i, item := range slice {
		switch v := item.(type) {
		case map[string]any:
			sanitizeMap(v, sensitiveFields)
		case []any:
			sanitizeSlice(v, sensitiveFields)
		default:
			slice[i] = v
		}
	}
}

func isSensitiveField(fieldName string, sensitiveFields []string) bool {
	fieldLower := strings.ToLower(fieldName)
	for _, sensitive := range sensitiveFields {
		if strings.Contains(fieldLower, strings.ToLower(sensitive)) {
			return true
		}
	}
	return false
}
