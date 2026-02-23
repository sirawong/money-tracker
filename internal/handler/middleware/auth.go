package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/internal/handler/response"
	"github.com/siraphopw/money-tracker/pkg/token"
)

const (
	authorizationHeader = "authorization"
	authorizationBearer = "bearer"
	AuthPayloadKey      = "auth_payload"
)

func Auth(tokenMaker *token.PasetoMaker) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader(authorizationHeader)
		if authHeader == "" {
			err := errs.ErrUnauthorized.New("authorization header is missing")
			response.HandleResponse(ctx, nil, err)
			ctx.Abort()
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) != 2 || strings.ToLower(fields[0]) != authorizationBearer {
			err := errs.ErrUnauthorized.New("invalid authorization header format")
			response.HandleResponse(ctx, nil, err)
			ctx.Abort()
			return
		}

		payload, err := tokenMaker.VerifyToken(fields[1])
		if err != nil {
			appErr := errs.ErrUnauthorized.WithError(err)
			response.HandleResponse(ctx, nil, appErr)
			ctx.Abort()
			return
		}

		ctx.Set(AuthPayloadKey, payload)
		ctx.Next()
	}
}
