package jsonrpc

import (
	"encoding/json"
	"errors"

	"github.com/sirupsen/logrus"
)

// Handler is a function that handles a JSON-RPC method
type Handler func(params json.RawMessage) (any, error)

type Server struct {
	handlers map[string]Handler
	logger   *logrus.Logger
}

// NewServer creates a new JSON-RPC server
func NewServer(logger *logrus.Logger) *Server {
	return &Server{
		handlers: make(map[string]Handler),
		logger:   logger,
	}
}

// RegisterMethod registers a handler for a method
func (s *Server) RegisterMethod(method string, handler Handler) {
	s.handlers[method] = handler
	s.logger.WithField("method", method).Debug("Registered handler")
}

// HandleRequest processes a single JSON-RPC request
func (s *Server) HandleRequest(req *Request) *Response {
	s.logger.WithFields(logrus.Fields{
		"method": req.Method,
		"id":     req.ID,
	}).Debug("Handling request")

	if err := req.Validate(); err != nil {
		var jsonErr *Error
		if errors.As(err, &jsonErr) {
			return NewErrorResponse(req.ID, jsonErr)
		}
		return NewErrorResponse(req.ID, NewInternalError(err))
	}

	// Execute handler
	handler, ok := s.handlers[req.Method]
	if !ok {
		return NewErrorResponse(req.ID, NewMethodNotFoundError(req.Method))
	}

	result, err := handler(req.Params)
	if err != nil {
		// Check if it's already a JSON-RPC error
		var jsonErr *Error
		if errors.As(err, &jsonErr) {
			return NewErrorResponse(req.ID, jsonErr)
		}

		// Convert to internal error
		return NewErrorResponse(req.ID, NewInternalError(err))
	}

	return NewSuccessResponse(result, req.ID)
}
