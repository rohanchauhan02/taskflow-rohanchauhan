package ctx

import (
	"errors"
	"strconv"

	"github.com/google/uuid"
	"github.com/ocuris/flux"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// UserIDKey is the key used to store the user ID in the request context.
const UserIDKey = "user_id"

// GetUserID extracts the user ID from the flux Context.
func GetUserID(c *flux.Context) (uuid.UUID, error) {
	val, ok := c.Get(UserIDKey)
	if !ok || val == nil {
		return uuid.Nil, errors.New("user_id not found in context")
	}

	userIDStr, ok := val.(string)
	if !ok {
		return uuid.Nil, errors.New("user_id is not a string")
	}

	return uuid.Parse(userIDStr)
}

// HandlerFunc is a convenience type for handlers that use our custom context.
type HandlerFunc func(*Context) error

// Context is a wrapper around flux.Context that adds helper methods.
type Context struct {
	*flux.Context
}

// UserID returns the current user's ID as a UUID.
func (c *Context) UserID() (uuid.UUID, error) {
	return GetUserID(c.Context)
}

// Wrap converts a custom Context handler into a standard flux.HandlerFunc.
// It also adds tracing and error reporting.
func Wrap(h HandlerFunc) flux.HandlerFunc {
	tracer := otel.Tracer("http-handler")

	return func(c *flux.Context) error {
		ctx, span := tracer.Start(c.Request.Context(), c.Request.Method+" "+c.Request.URL.Path)
		defer span.End()

		// Update request context with trace info
		c.Request = c.Request.WithContext(ctx)

		// Set span attributes
		span.SetAttributes(
			attribute.String("http.method", c.Request.Method),
			attribute.String("http.path", c.Request.URL.Path),
		)

		// Recovery
		defer func() {
			if r := recover(); r != nil {
				span.RecordError(errors.New("panic occurred"))
				span.SetStatus(codes.Error, "panic")
			}
		}()

		err := h(&Context{Context: c})
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return err
	}
}

// QueryInt returns the integer value of a query parameter or a default value.
func (c *Context) QueryInt(name string, defaultValue int) int {
	valStr := c.Query(name)
	if valStr == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultValue
	}
	return val
}

// Response is a helper to standardize API responses.
type Response struct {
	Status  string      `json:"status,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Fields  interface{} `json:"fields,omitempty"`
}
