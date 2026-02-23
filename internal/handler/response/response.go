package response

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"

	"github.com/siraphopw/money-tracker/internal/errs"
	"github.com/siraphopw/money-tracker/pkg/logger"
)

type ResponseType int

const (
	TypeDefault ResponseType = iota
	TypeCreated
)

var trans ut.Translator

func HandleResponse(c *gin.Context, data any, err error) {
	HandleWithType(c, data, err, TypeDefault)
}

func HandleCreatedResponse(c *gin.Context, data any, err error) {
	HandleWithType(c, data, err, TypeCreated)
}

func HandleWithType(c *gin.Context, data any, err error, responseType ResponseType) {
	ctx := c.Request.Context()

	if err != nil {
		var validationErrs validator.ValidationErrors
		if errors.As(err, &validationErrs) {
			errorDetails := make(map[string]string)
			for _, e := range validationErrs {
				errorDetails[e.Field()] = e.Translate(trans)
			}

			appErr := errs.ErrBadRequest.WithDetails(errorDetails)
			logger.ErrorContextWithMsg(ctx, "Validation error", err, "http_status", appErr.HttpStatusCode)
			c.JSON(appErr.HttpStatusCode, appErr)
			return
		}

		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			logger.ErrorContextWithMsg(ctx, appErr.Message, err, "http_status", appErr.HttpStatusCode, "error_detail", appErr.Detail)
			c.JSON(appErr.HttpStatusCode, appErr)
		} else {
			logger.ErrorContext(ctx, err)
			wrappedErr := errs.ErrInternal.WithError(err)
			c.JSON(http.StatusInternalServerError, wrappedErr)
		}
		return
	}

	statusCode := getSuccessStatusCode(responseType, data != nil)

	if data != nil {
		logger.DebugContext(ctx, "Successful response with data",
			"status_code", statusCode,
			"response_type", responseType,
		)
		c.JSON(statusCode, data)
	} else {
		logger.DebugContext(ctx, "Successful response without data",
			"status_code", statusCode,
			"response_type", responseType,
		)
		c.Status(statusCode)
	}
}

func getSuccessStatusCode(responseType ResponseType, hasData bool) int {
	switch responseType {
	case TypeCreated:
		return http.StatusCreated
	default:
		if hasData {
			return http.StatusOK
		}
		return http.StatusNoContent
	}
}

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		enLocale := en.New()
		uni := ut.New(enLocale, enLocale)
		trans, _ = uni.GetTranslator("en")
		_ = enTranslations.RegisterDefaultTranslations(v, trans)

		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		_ = v.RegisterTranslation("required", trans, func(ut ut.Translator) error {
			return ut.Add("required", "{0} is a required field", true)
		}, func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T("required", fe.Field())
			return t
		})

		_ = v.RegisterTranslation("gt", trans, func(ut ut.Translator) error {
			return ut.Add("gt", "{0} must be greater than {1}", true)
		}, func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T("gt", fe.Field(), fe.Param())
			return t
		})
	}
}
