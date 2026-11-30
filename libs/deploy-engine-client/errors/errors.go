package errors

import (
	"fmt"
	"net/http"

	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/types"
)

// AuthPrepError is an error type that indicates an issue with
// preparing authentication headers for a request.
type AuthPrepError struct {
	Message string
}

func (e *AuthPrepError) Error() string {
	return fmt.Sprintf("auth prep error: %s", e.Message)
}

// AuthInitError is an error type that indicates an issue with
// initialising auth configuration when creating a new
// deploy engine client.
type AuthInitError struct {
	Message string
}

func (e *AuthInitError) Error() string {
	return fmt.Sprintf("auth init error: %s", e.Message)
}

// SerialiseError is an error type that indicates an issue with
// serialising a request or response.
type SerialiseError struct {
	Message string
}

func (e *SerialiseError) Error() string {
	return fmt.Sprintf("serialise error: %s", e.Message)
}

// DeserialiseError is an error type that indicates an issue with
// deserialising a request or response.
type DeserialiseError struct {
	Message string
}

func (e *DeserialiseError) Error() string {
	return fmt.Sprintf("deserialise error: %s", e.Message)
}

// RequestPrepError is an error type that indicates an issue with
// preparing a request for the deploy engine client.
type RequestPrepError struct {
	Message string
}

func (e *RequestPrepError) Error() string {
	return fmt.Sprintf("request prep error: %s", e.Message)
}

// RequestError is an error type that indicates an issue with
// making a request to the deploy engine client.
// This will usually wrap a network or timeout error.
type RequestError struct {
	Err error
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("request error: %s", e.Err.Error())
}

// ClientError is an error type that indicates an unexpected
// response from the deploy engine client.
// This will usually wrap a non-2xx status code and
// an error message from the server.
type ClientError struct {
	StatusCode int
	Message    string
	// Code is an optional error code that provides more specific information
	// about the error type. This allows clients to handle specific errors
	// programmatically without relying on message string matching.
	Code string
	// An optional list of validation errors that will usually
	// be populated for 422 responses for input validation errors.
	ValidationErrors []*ValidationError
	// An optional list of diagnostics that provide additional information
	// about validation errors related to failed attempts to load a blueprint
	// document.
	// This will usually be populated for 422 responses.
	ValidationDiagnostics []*core.Diagnostic
	// DriftBlockedResponse is populated for 409 responses when an operation
	// is blocked due to drift detection. Contains the reconciliation result
	// and changeset ID for continuing after reconciliation.
	DriftBlockedResponse *types.DriftBlockedResponse
	// InstanceID is set on a 409 to the instance the conflict involves. For
	// ErrorCodeInstanceAlreadyExists, it is the instance that holds the requested name,
	// and is empty when that instance was removed before the engine could look it up.
	// The name has then most likely been freed, and as nothing was deployed, retrying
	// the create is safe and may succeed.
	// For ErrorCodeChangesetInstanceMismatch, it is the instance the change set was
	// applied to, and is empty when the change set was applied to a new instance.
	InstanceID string
	// ChangesetInstanceID is set for ErrorCodeChangesetInstanceMismatch to the instance
	// the change set was staged for, and is empty when it was staged for a new instance.
	ChangesetInstanceID string
}

// ValidationError is a struct that represents a validation error
// that can be returned in responses to clients.
type ValidationError struct {
	Location string `json:"location"`
	Message  string `json:"message"`
	Type     string `json:"type"`
}

// Response is a struct that represents a JSON error response
// from the Deploy Engine API.
type Response struct {
	Message     string             `json:"message"`
	Code        string             `json:"code,omitempty"`
	Errors      []*ValidationError `json:"errors,omitempty"`
	Diagnostics []*core.Diagnostic `json:"validationDiagnostics,omitempty"`
	// InstanceID and ChangesetInstanceID are set on 409 responses,
	// as ClientError describes.
	InstanceID          string `json:"instanceId,omitempty"`
	ChangesetInstanceID string `json:"changesetInstanceId,omitempty"`
}

func (e *ClientError) Error() string {
	return fmt.Sprintf(
		"client error: %s (status code: %d)",
		e.Message,
		e.StatusCode,
	)
}

// StreamError is an error type that indicates an unexpected error
// during an operation that can be streamed.
type StreamError struct {
	Event *types.StreamErrorMessageEvent
}

func (e *StreamError) Error() string {
	diagnosticsMessage := ""
	if len(e.Event.Diagnostics) > 0 {
		diagnosticWord := "diagnostics"
		if len(e.Event.Diagnostics) == 1 {
			diagnosticWord = "diagnostic"
		}
		diagnosticsMessage = fmt.Sprintf(
			" (%d %s)",
			len(e.Event.Diagnostics),
			diagnosticWord,
		)
	}

	return fmt.Sprintf(
		"stream error: %s%s",
		e.Event.Message,
		diagnosticsMessage,
	)
}

// IsNotFoundError checks if the error is a client error
// with a 404 status code, indicating that the requested resource
// was not found.
// This also returns the concrete client error that allows the caller
// access to more precise information about the error.
func IsNotFoundError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.StatusCode == http.StatusNotFound
	}
	return nil, false
}

// IsValidationError checks if the error is a client error
// with a 422 or 400 status code, indicating that one or more elements
// of the request failed validation.
// This also returns the concrete client error that allows the caller
// access to more precise information about the error.
func IsValidationError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.StatusCode == http.StatusUnprocessableEntity ||
			clientErr.StatusCode == http.StatusBadRequest
	}
	return nil, false
}

// IsDriftBlockedError checks if the error is a client error
// with a 409 status code, indicating that the operation is blocked
// due to drift detection. When true, the ClientError.DriftBlockedResponse
// field will contain the reconciliation result and changeset ID.
// This also returns the concrete client error that allows the caller
// access to more precise information about the error.
func IsDriftBlockedError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.StatusCode == http.StatusConflict &&
			clientErr.DriftBlockedResponse != nil
	}
	return nil, false
}

// ErrorCodeDestroyChangeset is the error code returned when attempting
// to deploy using a changeset that was created for a destroy operation.
const ErrorCodeDestroyChangeset = "DESTROY_CHANGESET"

// IsDestroyChangesetError checks if the error is a client error
// indicating that a destroy changeset was used with a deploy operation.
func IsDestroyChangesetError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.Code == ErrorCodeDestroyChangeset
	}
	return nil, false
}

// ErrorCodeDeployChangeset is the error code returned when attempting
// to destroy using a changeset that was created for a deploy operation.
const ErrorCodeDeployChangeset = "DEPLOY_CHANGESET"

// IsDeployChangesetError checks if the error is a client error
// indicating that a deploy changeset was used with a destroy operation.
func IsDeployChangesetError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.Code == ErrorCodeDeployChangeset
	}
	return nil, false
}

// ErrorCodeInstanceAlreadyExists is the error code returned with a 409 when a request
// to create a blueprint instance names an instance that already exists.
// ClientError.InstanceID holds the ID of the existing instance when the engine found it,
// so a caller can update that instance instead.
const ErrorCodeInstanceAlreadyExists = "INSTANCE_ALREADY_EXISTS"

// IsInstanceAlreadyExistsError checks if the error is a client error
// indicating that the instance name given to create a blueprint instance is in use.
func IsInstanceAlreadyExistsError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.Code == ErrorCodeInstanceAlreadyExists
	}
	return nil, false
}

// ErrorCodeChangesetInstanceMismatch is the error code returned with a 409 when a
// deploy or destroy uses a change set staged for a different target: another instance,
// a new instance when the target exists, or an existing instance when the request
// creates one.
// ClientError.ChangesetInstanceID and ClientError.InstanceID hold the two instances.
const ErrorCodeChangesetInstanceMismatch = "CHANGESET_INSTANCE_MISMATCH"

// IsChangesetInstanceMismatchError checks if the error is a client error
// indicating that a change set was used with an instance it wasn't staged for.
func IsChangesetInstanceMismatchError(err error) (*ClientError, bool) {
	if clientErr, ok := err.(*ClientError); ok {
		return clientErr, clientErr.Code == ErrorCodeChangesetInstanceMismatch
	}
	return nil, false
}
