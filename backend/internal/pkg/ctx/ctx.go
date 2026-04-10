package ctx

import (
	"errors"

	"github.com/google/uuid"
	"github.com/ocuris/flux"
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
// This is the "Bridge" pattern mentioned in the recommendations.
func Wrap(h HandlerFunc) flux.HandlerFunc {
	return func(c *flux.Context) error {
		return h(&Context{Context: c})
	}
}

// Response is a helper to standardize API responses.
type Response struct {
	Status  string      `json:"status,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   string      `json:"error,omitempty"`
	Fields  interface{} `json:"fields,omitempty"`
}
