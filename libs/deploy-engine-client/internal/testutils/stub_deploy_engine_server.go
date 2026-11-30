// Provides a stub implementation of a Deploy Engine server.
// This allows for thorough testing of the client including
// client streaming behaviour and the various authentication
// methods supported by the Deploy Engine v1 API.
package testutils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/newstack-cloud/bluelink/libs/blueprint-state/manage"
	"github.com/newstack-cloud/bluelink/libs/blueprint/changes"
	"github.com/newstack-cloud/bluelink/libs/blueprint/container"
	"github.com/newstack-cloud/bluelink/libs/blueprint/core"
	"github.com/newstack-cloud/bluelink/libs/blueprint/provider"
	"github.com/newstack-cloud/bluelink/libs/blueprint/schema"
	"github.com/newstack-cloud/bluelink/libs/blueprint/state"
	"github.com/newstack-cloud/bluelink/libs/common/sigv1"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/errors"
)

const (
	testFailingStreamEventID = "test-failing-stream-event-id"
)

type TestServerConfig struct {
	AllowedAPIKeys                   []string
	AllowedBearerTokens              []string
	AllowedBluelinkSignatureKeyPairs map[string]*sigv1.KeyPair
	// A string that will be present in some part of the request
	// to the server that will trigger behaviour to simulate
	// an internal server error.
	InternalServerErrorTrigger   string
	NetworkErrorTrigger          string
	DeserialiseErrorTrigger      string
	InternalServerErrorTriggerID string
	NetworkErrorTriggerID        string
	DeserialiseErrorTriggerID    string
	FailingStreamTriggerID       string
	DriftDetectedChangesetID     string
	UseUnixDomainSocket          bool
	UnixDomainSocketPath         string
	// Called with the query parameters of each audit trail query the server receives,
	// so tests can check how a client encoded its filters.
	AuditQueryRecorder func(query url.Values)
}

func CreateDeployEngineServer(
	serverConfig *TestServerConfig,
	stubValidationEvents []*manage.Event,
	stubChangeStagingEvents []*manage.Event,
	stubDriftDetectedEvents []*manage.Event,
	stubDeploymentEvents []*manage.Event,
	clock core.Clock,
) *httptest.Server {
	router := mux.NewRouter()
	router.Use(authMiddleware(serverConfig, clock))
	ctrl := &stubDeployEngineController{
		serverConfig:            serverConfig,
		clock:                   clock,
		stubValidationEvents:    stubValidationEvents,
		stubChangeStagingEvents: stubChangeStagingEvents,
		stubDriftDetectedEvents: stubDriftDetectedEvents,
		stubDeploymentEvents:    stubDeploymentEvents,
	}

	router.HandleFunc(
		"/v1/validations",
		ctrl.createBlueprintValidationHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/validations/{id}",
		ctrl.getBlueprintValidationHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/validations/{id}/stream",
		ctrl.streamBlueprintValidationEventsHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/validations/cleanup",
		ctrl.cleanupHandler(manage.CleanupTypeValidations),
	).Methods("POST")

	router.HandleFunc(
		"/v1/validations/cleanup/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeValidations),
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/changes",
		ctrl.createChangesetHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/changes/{id}",
		ctrl.getChangesetHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/changes/{id}/stream",
		ctrl.streamChangeStagingEventsHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/changes/cleanup",
		ctrl.cleanupHandler(manage.CleanupTypeChangesets),
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/changes/cleanup/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeChangesets),
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/instances",
		ctrl.createBlueprintInstanceHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/instances/{id}",
		ctrl.updateBlueprintInstanceHandler,
	).Methods("PATCH")

	router.HandleFunc(
		"/v1/deployments/instances/{id}",
		ctrl.getBlueprintInstanceHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/instances/{id}/exports",
		ctrl.getBlueprintInstanceExportsHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/instances/{id}/destroy",
		ctrl.destroyBlueprintInstanceHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/instances/{id}/stream",
		ctrl.streamDeploymentEventsHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/events/cleanup",
		ctrl.cleanupHandler(manage.CleanupTypeEvents),
	).Methods("POST")

	router.HandleFunc(
		"/v1/events/cleanup/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeEvents),
	).Methods("GET")

	router.HandleFunc(
		"/v1/deployments/instances/{id}/reconciliation/check",
		ctrl.checkReconciliationHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/instances/{id}/reconciliation/apply",
		ctrl.applyReconciliationHandler,
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/reconciliation-results/cleanup",
		ctrl.cleanupHandler(manage.CleanupTypeReconciliationResults),
	).Methods("POST")

	router.HandleFunc(
		"/v1/deployments/reconciliation-results/cleanup/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeReconciliationResults),
	).Methods("GET")

	router.HandleFunc(
		"/v1/audit/records/cleanup",
		ctrl.cleanupHandler(manage.CleanupTypeAuditRecords),
	).Methods("POST")

	router.HandleFunc(
		"/v1/audit/records/cleanup/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeAuditRecords),
	).Methods("GET")

	router.HandleFunc(
		"/v1/audit/records",
		ctrl.queryAuditRecordsHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/audit/records/{id}",
		ctrl.getAuditRecordHandler,
	).Methods("GET")

	router.HandleFunc(
		"/v1/state/housekeeping",
		ctrl.cleanupHandler(manage.CleanupTypeStateHousekeeping),
	).Methods("POST")

	router.HandleFunc(
		"/v1/state/housekeeping/{id}",
		ctrl.getCleanupStatusHandler(manage.CleanupTypeStateHousekeeping),
	).Methods("GET")

	if serverConfig.UseUnixDomainSocket {
		return NewUnixDomainSocketServer(
			serverConfig.UnixDomainSocketPath,
			router,
		)
	}

	server := httptest.NewServer(router)
	ctrl.server = server

	return server
}

type stubDeployEngineController struct {
	serverConfig            *TestServerConfig
	clock                   core.Clock
	server                  *httptest.Server
	stubValidationEvents    []*manage.Event
	stubChangeStagingEvents []*manage.Event
	stubDriftDetectedEvents []*manage.Event
	stubDeploymentEvents    []*manage.Event
}

type postRequestPayload struct {
	// Will be checked to produce 422 error responses.
	FileSourceScheme string `json:"fileSourceScheme"`
	// Will be checked to produce 500 error responses.
	BlueprintFile string `json:"blueprintFile"`
	// InstanceName is the user-defined name for the blueprint instance.
	// This is used when creating a new blueprint instance.
	InstanceName string `json:"instanceName"`
	ChangeSetID  string `json:"changeSetId"`
}

func (c *stubDeployEngineController) createBlueprintValidationHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For POST requests, the server error trigger will be in
	// the "blueprintFile" field of the request body.
	payload := &postRequestPayload{}
	exitEarly := decodeRequestBody(w, r, payload)
	if exitEarly {
		return
	}

	exitEarly = c.handlePostErrorTriggers(w, payload)
	if exitEarly {
		return
	}

	blueprintValidation := &manage.BlueprintValidation{
		ID:                "test-validation-id",
		Status:            manage.BlueprintValidationStatusStarting,
		BlueprintLocation: "test-blueprint-location",
		Created:           c.clock.Now().Unix(),
	}

	// Wrap response with lastEventId
	response := map[string]any{
		"lastEventId": "test-last-event-id",
		"data":        blueprintValidation,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) getBlueprintValidationHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	blueprintValidation := &manage.BlueprintValidation{
		ID:                "test-validation-id",
		Status:            manage.BlueprintValidationStatusValidated,
		BlueprintLocation: "test-blueprint-location",
		Created:           c.clock.Now().Unix(),
	}

	respBytes, _ := json.Marshal(blueprintValidation)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) streamBlueprintValidationEventsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	failStream := id == c.serverConfig.FailingStreamTriggerID
	streamEvents(w, c.stubValidationEvents, failStream)
}

func (c *stubDeployEngineController) createChangesetHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For POST requests, the server error trigger will be in
	// the "blueprintFile" field of the request body.
	payload := &postRequestPayload{}
	exitEarly := decodeRequestBody(w, r, payload)
	if exitEarly {
		return
	}

	exitEarly = c.handlePostErrorTriggers(w, payload)
	if exitEarly {
		return
	}

	changeset := &manage.Changeset{
		ID:                "test-changeset-id",
		InstanceID:        "test-instance-id",
		Status:            manage.ChangesetStatusStarting,
		Destroy:           false,
		Changes:           stubChanges,
		BlueprintLocation: "test-blueprint-location",
		Created:           c.clock.Now().Unix(),
	}

	// Wrap response with lastEventId
	response := map[string]any{
		"lastEventId": "test-last-event-id",
		"data":        changeset,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) getChangesetHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	changeset := &manage.Changeset{
		ID:                "test-changeset-id",
		InstanceID:        "test-instance-id",
		Destroy:           false,
		Status:            manage.ChangesetStatusChangesStaged,
		Changes:           stubChanges,
		BlueprintLocation: "test-blueprint-location",
		Created:           c.clock.Now().Unix(),
	}

	respBytes, _ := json.Marshal(changeset)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) streamChangeStagingEventsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	failStream := id == c.serverConfig.FailingStreamTriggerID

	// Serve drift detected events if the changeset ID matches.
	if id == c.serverConfig.DriftDetectedChangesetID {
		streamEvents(w, c.stubDriftDetectedEvents, failStream)
		return
	}

	streamEvents(w, c.stubChangeStagingEvents, failStream)
}

func (c *stubDeployEngineController) createBlueprintInstanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For POST requests, the server error trigger will be in
	// the "blueprintFile" field of the request body.
	payload := &postRequestPayload{}
	exitEarly := decodeRequestBody(w, r, payload)
	if exitEarly {
		return
	}

	exitEarly = c.handlePostErrorTriggers(w, payload)
	if exitEarly {
		return
	}

	if handleCreateConflictTriggers(w, payload) {
		return
	}

	// Use the provided instance name from the payload if available,
	// otherwise fall back to a default test name.
	instanceName := payload.InstanceName
	if instanceName == "" {
		instanceName = "test-instance-name"
	}

	blueprintInstance := NewInstanceState("test-instance-id", instanceName, core.InstanceStatusDeploying)

	// Wrap response with lastEventId
	response := map[string]any{
		"lastEventId": "test-last-event-id",
		"data":        blueprintInstance,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) updateBlueprintInstanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For PATCH requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusAccepted)
	if exitEarly {
		return
	}

	payload := &postRequestPayload{}
	if decodeRequestBody(w, r, payload) {
		return
	}

	if handleUpdateConflictTriggers(w, id, payload.ChangeSetID) {
		return
	}

	blueprintInstance := NewInstanceState(id, "test-instance-name", core.InstanceStatusDeploying)

	// Wrap response with lastEventId
	response := map[string]any{
		"lastEventId": "test-last-event-id",
		"data":        blueprintInstance,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) getBlueprintInstanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	blueprintInstance := NewInstanceState(id, "test-instance-name", core.InstanceStatusDeploying)

	respBytes, _ := json.Marshal(blueprintInstance)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) getBlueprintInstanceExportsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	exports := map[string]*state.ExportState{
		"exportedField1": {
			Value: core.MappingNodeFromString("exportedValue1"),
			Type:  schema.ExportTypeString,
			Field: "resources[\"resource-1\"].spec.name",
		},
	}

	respBytes, _ := json.Marshal(exports)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) destroyBlueprintInstanceHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For the requests to POST /deployments/instances/{id}/destroy,
	// the error trigger will be in the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusAccepted)
	if exitEarly {
		return
	}

	payload := &postRequestPayload{}
	if decodeRequestBody(w, r, payload) {
		return
	}

	if payload.ChangeSetID == StubOtherInstanceChangesetID {
		writeConflictError(w, map[string]any{
			"code":                errors.ErrorCodeChangesetInstanceMismatch,
			"changesetInstanceId": StubChangesetInstanceID,
			"instanceId":          id,
		})
		return
	}

	blueprintInstance := NewInstanceState(id, "test-instance-name", core.InstanceStatusDestroying)

	// Wrap response with lastEventId
	response := map[string]any{
		"lastEventId": "test-last-event-id",
		"data":        blueprintInstance,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) streamDeploymentEventsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For GET requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	failStream := id == c.serverConfig.FailingStreamTriggerID
	streamEvents(w, c.stubDeploymentEvents, failStream)
}

func (c *stubDeployEngineController) handlePostErrorTriggers(
	w http.ResponseWriter,
	payload *postRequestPayload,
) bool {
	if payload.FileSourceScheme != "file" {
		writeUnprocessableEntityError(w)
		return true
	}

	if payload.BlueprintFile == c.serverConfig.InternalServerErrorTrigger {
		writeInternalServerError(w)
		return true
	}

	if payload.BlueprintFile == c.serverConfig.NetworkErrorTrigger {
		// Simulate a network error by closing all connections to the server.
		c.server.CloseClientConnections()
		return true
	}

	if payload.BlueprintFile == c.serverConfig.DeserialiseErrorTrigger {
		// Return a 202 response with invalid JSON.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"invalid": "json"`))
		return true
	}

	return false
}

func (c *stubDeployEngineController) cleanupHandler(
	cleanupType manage.CleanupType,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c.writeCleanupOperationResponse(w, cleanupType)
	}
}

func (c *stubDeployEngineController) writeCleanupOperationResponse(
	w http.ResponseWriter,
	cleanupType manage.CleanupType,
) {
	operation := &manage.CleanupOperation{
		ID:            "test-cleanup-operation-id",
		CleanupType:   cleanupType,
		Status:        manage.CleanupOperationStatusRunning,
		StartedAt:     c.clock.Now().Unix(),
		ThresholdDate: c.clock.Now().Add(-7 * 24 * time.Hour).Unix(),
	}

	response := map[string]any{
		"data": operation,
	}

	respBytes, _ := json.Marshal(response)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) getCleanupStatusHandler(
	cleanupType manage.CleanupType,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id := vars["id"]

		exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
		if exitEarly {
			return
		}

		operation := &manage.CleanupOperation{
			ID:            id,
			CleanupType:   cleanupType,
			Status:        manage.CleanupOperationStatusCompleted,
			StartedAt:     c.clock.Now().Add(-1 * time.Minute).Unix(),
			EndedAt:       c.clock.Now().Unix(),
			ItemsDeleted:  42,
			ThresholdDate: c.clock.Now().Add(-7 * 24 * time.Hour).Unix(),
		}

		respBytes, _ := json.Marshal(operation)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(respBytes)
	}
}

func (c *stubDeployEngineController) checkReconciliationHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For POST requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	result := stubReconciliationCheckResult(id)
	respBytes, _ := json.Marshal(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) applyReconciliationHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// For POST requests, the error trigger will be in
	// the id path parameter.
	vars := mux.Vars(r)
	id := vars["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	result := stubApplyReconciliationResult(id)
	respBytes, _ := json.Marshal(result)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respBytes)
}

func (c *stubDeployEngineController) handleIDErrorTriggers(
	w http.ResponseWriter,
	id string,
	statusCode int,
) bool {
	if id == c.serverConfig.InternalServerErrorTriggerID {
		writeInternalServerError(w)
		return true
	}

	if id == c.serverConfig.NetworkErrorTriggerID {
		// Simulate a network error by closing all connections to the server.
		c.server.CloseClientConnections()
		return true
	}

	if id == c.serverConfig.DeserialiseErrorTriggerID {
		// Return a 200 response with invalid JSON.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write([]byte(`{"invalid": "json"`))
		return true
	}

	return false
}

func authMiddleware(
	serverConfig *TestServerConfig,
	clock core.Clock,
) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check for API key
			apiKey := r.Header.Get("Bluelink-Api-Key")
			if apiKey != "" && slices.Contains(serverConfig.AllowedAPIKeys, apiKey) {
				next.ServeHTTP(w, r)
				return
			}

			// Check for Bearer token
			bearerTokenHeader := r.Header.Get("Authorization")
			bearerToken := strings.TrimPrefix(bearerTokenHeader, "Bearer ")
			if bearerToken != "" && slices.Contains(serverConfig.AllowedBearerTokens, bearerToken) {
				next.ServeHTTP(w, r)
				return
			}

			// Check for Bluelink signature key pair
			bluelinkSignature := r.Header.Get(sigv1.SignatureHeaderName)
			if bluelinkSignature != "" {
				err := sigv1.VerifySignature(
					serverConfig.AllowedBluelinkSignatureKeyPairs,
					r.Header,
					clock,
					&sigv1.VerifyOptions{},
				)
				if err == nil {
					next.ServeHTTP(w, r)
					return
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"message":"Unauthorized"}`))
		})
	}
}

func writeUnprocessableEntityError(w http.ResponseWriter) {
	response := errors.Response{
		Message: "fileSourceScheme must be \"file\"",
		Errors: []*errors.ValidationError{
			{
				Location: "fileSourceScheme",
				Message:  "fileSourceScheme must be \"file\"",
				Type:     "invalid",
			},
		},
	}
	writeJSON(w, http.StatusUnprocessableEntity, response)
}

func writeInternalServerError(w http.ResponseWriter) {
	writeJSONError(w, http.StatusInternalServerError, "an unexpected error occurred")
}

// Decodes a JSON request body into the provided payload
// and returns true if an error occurred and a response has been sent to the client.
func decodeRequestBody(w http.ResponseWriter, r *http.Request, payload any) bool {
	if err := json.NewDecoder(r.Body).Decode(payload); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"failed to parse the request body"}`))
		return true
	}

	return false
}

func streamEvents(
	w http.ResponseWriter,
	events []*manage.Event,
	failStream bool,
) {
	// Check if the ResponseWriter supports flushing.
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	if failStream {
		writeErrorEvent(
			w,
			testFailingStreamEventID,
			"An unexpected error occurred in stream process",
			flusher,
		)
		return
	}

	for _, evt := range events {
		writeEvent(w, evt, flusher)
	}
}

func writeErrorEvent(
	w http.ResponseWriter,
	id string,
	message string,
	flusher http.Flusher,
) {
	errorEvt := &manage.Event{
		ID:   id,
		Type: "error",
		Data: fmt.Sprintf(
			`{"message":"%s"}`,
			message,
		),
	}
	writeEvent(w, errorEvt, flusher)
}

func writeEvent(
	w http.ResponseWriter,
	evt *manage.Event,
	flusher http.Flusher,
) {
	fmt.Fprintf(w, "event: %s\n", evt.Type)
	fmt.Fprintf(w, "id: %s\n", evt.ID)
	fmt.Fprintf(w, "data: %s\n\n", evt.Data)

	// Flush the data immediatly instead of buffering it for later.
	flusher.Flush()
}

var stubChanges = &changes.BlueprintChanges{
	ResourceChanges: map[string]provider.Changes{
		"resource-1": {
			NewFields: []provider.FieldChange{
				{
					FieldPath: "spec.name",
					PrevValue: core.MappingNodeFromString("old-name"),
					NewValue:  core.MappingNodeFromString("new-name"),
				},
			},
		},
	},
	RemovedResources:  []string{"resource-2", "resource-3"},
	RetainedResources: []string{"resource-4"},
}

func stubReconciliationCheckResult(instanceID string) *container.ReconciliationCheckResult {
	return &container.ReconciliationCheckResult{
		InstanceID: instanceID,
		Resources: []container.ResourceReconcileResult{
			{
				ResourceID:        "resource-1-id",
				ResourceName:      "resource-1",
				ResourceType:      "test/resource",
				Type:              container.ReconciliationTypeDrift,
				OldStatus:         core.PreciseResourceStatusCreated,
				NewStatus:         core.PreciseResourceStatusCreated,
				ExternalState:     core.MappingNodeFromString("external-state-value"),
				PersistedState:    core.MappingNodeFromString("persisted-state-value"),
				ResourceExists:    true,
				RecommendedAction: container.ReconciliationActionAcceptExternal,
			},
		},
		Links: []container.LinkReconcileResult{
			{
				LinkID:            "link-1-id",
				LinkName:          "resource-1::resource-2",
				Type:              container.ReconciliationTypeInterrupted,
				OldStatus:         core.PreciseLinkStatusLinkedResourcesUpdateRollingBack,
				NewStatus:         core.PreciseLinkStatusLinkedResourcesUpdated,
				RecommendedAction: container.ReconciliationActionUpdateStatus,
			},
		},
		HasInterrupted: true,
		HasDrift:       true,
	}
}

func stubApplyReconciliationResult(instanceID string) *container.ApplyReconciliationResult {
	return &container.ApplyReconciliationResult{
		InstanceID:       instanceID,
		ResourcesUpdated: 1,
		LinksUpdated:     1,
		Errors:           []container.ReconciliationError{},
	}
}

// NewInstanceState creates the instance the stub engine responds with. Its maps are empty
// rather than nil, as the deploy engine sends them.
func NewInstanceState(id string, name string, status core.InstanceStatus) *state.InstanceState {
	return &state.InstanceState{
		InstanceID:      id,
		InstanceName:    name,
		Status:          status,
		ResourceIDs:     map[string]string{},
		Resources:       map[string]*state.ResourceState{},
		Links:           map[string]*state.LinkState{},
		Metadata:        map[string]*core.MappingNode{},
		Exports:         map[string]*state.ExportState{},
		ChildBlueprints: map[string]*state.InstanceState{},
	}
}

const (
	// StubAuditRecordID is the ID of the first audit record the stub server holds,
	// the only one it serves by ID.
	StubAuditRecordID = "test-audit-record-id-1"
	// StubSecondAuditRecordID is the ID of the second audit record the stub server holds.
	StubSecondAuditRecordID = "test-audit-record-id-2"
	// StubMissingCursorAction is an action filter that makes the stub server answer a
	// query with a page that reports more records but carries no cursor.
	StubMissingCursorAction = "test.missing-cursor"
)

// The stub's trail holds two records. A query for a limit of 1 gets the first with a
// cursor to the second, so a client's paging can be exercised.
func (c *stubDeployEngineController) queryAuditRecordsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	params := r.URL.Query()
	if c.serverConfig.AuditQueryRecorder != nil {
		c.serverConfig.AuditQueryRecorder(params)
	}

	outcome := params.Get("outcome")
	if outcome != "" && outcome != manage.OutcomeSuccess && outcome != manage.OutcomeFailure {
		writeJSONError(
			w,
			http.StatusBadRequest,
			"the \"outcome\" query parameter must be \"success\" or \"failure\"",
		)
		return
	}

	records := c.stubAuditRecords()
	response := map[string]any{"records": records, "hasMore": false}
	if params.Get("action") == StubMissingCursorAction {
		response["hasMore"] = true
	}
	if params.Get("limit") == "1" {
		response["records"] = records[:1]
		response["hasMore"] = true
		response["nextCursor"] = map[string]any{
			"afterTimestamp": records[0].Timestamp,
			"afterId":        records[0].ID,
		}
	}

	writeJSON(w, http.StatusOK, response)
}

func (c *stubDeployEngineController) getAuditRecordHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := mux.Vars(r)["id"]
	exitEarly := c.handleIDErrorTriggers(w, id, http.StatusOK)
	if exitEarly {
		return
	}

	if id != StubAuditRecordID {
		writeJSONError(
			w,
			http.StatusNotFound,
			fmt.Sprintf("audit record with ID %s not found", id),
		)
		return
	}

	writeJSON(w, http.StatusOK, c.stubAuditRecords()[0])
}

func (c *stubDeployEngineController) stubAuditRecords() []*manage.AuditRecord {
	timestamp := c.clock.Now().Unix()
	return []*manage.AuditRecord{
		{
			ID:               StubAuditRecordID,
			Timestamp:        timestamp,
			Action:           "instance.destroy",
			Target:           "test-instance-id",
			Outcome:          manage.OutcomeSuccess,
			StatusCode:       http.StatusAccepted,
			Method:           http.MethodPost,
			Path:             "/v1/deployments/instances/test-instance-id/destroy",
			PrincipalMethod:  "apiKey",
			PrincipalSubject: "test-principal",
		},
		{
			ID:               StubSecondAuditRecordID,
			Timestamp:        timestamp,
			Action:           "instance.create",
			Outcome:          manage.OutcomeFailure,
			StatusCode:       http.StatusConflict,
			Method:           http.MethodPost,
			Path:             "/v1/deployments/instances",
			PrincipalMethod:  "apiKey",
			PrincipalSubject: "test-principal",
		},
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, body any) {
	bodyBytes, _ := json.Marshal(body)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(bodyBytes)
}

// The fields go at the top level of the body, beside the message, as the engine writes them.
func writeConflictError(w http.ResponseWriter, fields map[string]any) {
	body := map[string]any{"message": "conflict"}
	for key, value := range fields {
		body[key] = value
	}
	writeJSON(w, http.StatusConflict, body)
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, errors.Response{Message: message})
}

const (
	// StubTakenInstanceName is an instance name that the stub server answers a create
	// with as already in use, held by StubNameHolderInstanceID.
	StubTakenInstanceName = "test-taken-instance-name"
	// StubNameHolderInstanceID is the instance that holds StubTakenInstanceName.
	StubNameHolderInstanceID = "test-name-holder-instance-id"
	// StubTakenNameHolderGoneInstanceName is an instance name that the stub server
	// answers a create with as in use, without the holder's ID, as the engine does when
	// the holder is removed before it can be looked up.
	StubTakenNameHolderGoneInstanceName = "test-taken-instance-name-holder-gone"
	// StubOtherInstanceChangesetID is a change set the stub server reports as staged for
	// StubChangesetInstanceID when a create or destroy uses it.
	StubOtherInstanceChangesetID = "test-other-instance-changeset-id"
	// StubChangesetInstanceID is the instance StubOtherInstanceChangesetID was staged for.
	StubChangesetInstanceID = "test-changeset-instance-id"
	// StubNewInstanceChangesetID is a change set the stub server reports as staged for a
	// new instance when an update uses it.
	StubNewInstanceChangesetID = "test-new-instance-changeset-id"
	// StubDriftBlockedChangesetID is a change set the stub server answers an update with
	// as blocked by drift.
	StubDriftBlockedChangesetID = "test-drift-blocked-changeset-id"
)

func handleCreateConflictTriggers(w http.ResponseWriter, payload *postRequestPayload) bool {
	switch {
	case payload.InstanceName == StubTakenInstanceName:
		writeConflictError(w, map[string]any{
			"code":       errors.ErrorCodeInstanceAlreadyExists,
			"instanceId": StubNameHolderInstanceID,
		})
	case payload.InstanceName == StubTakenNameHolderGoneInstanceName:
		writeConflictError(w, map[string]any{"code": errors.ErrorCodeInstanceAlreadyExists})
	case payload.ChangeSetID == StubOtherInstanceChangesetID:
		writeConflictError(w, map[string]any{
			"code":                errors.ErrorCodeChangesetInstanceMismatch,
			"changesetInstanceId": StubChangesetInstanceID,
		})
	default:
		return false
	}
	return true
}

func handleUpdateConflictTriggers(w http.ResponseWriter, instanceID string, changesetID string) bool {
	switch changesetID {
	case StubNewInstanceChangesetID:
		writeConflictError(w, map[string]any{
			"code":       errors.ErrorCodeChangesetInstanceMismatch,
			"instanceId": instanceID,
		})
	case StubDriftBlockedChangesetID:
		writeJSON(w, http.StatusConflict, map[string]any{
			"message":              "drift detected",
			"instanceId":           instanceID,
			"changesetId":          StubDriftBlockedChangesetID,
			"reconciliationResult": stubReconciliationCheckResult(instanceID),
		})
	default:
		return false
	}
	return true
}
