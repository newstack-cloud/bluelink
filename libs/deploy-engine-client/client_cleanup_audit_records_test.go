// Tests for the CleanupAuditRecords method in the DeployEngine client.
package deployengine

import (
	"context"
	"net/http"
	"time"

	"github.com/newstack-cloud/bluelink/libs/blueprint-state/manage"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/errors"
)

func (s *ClientSuite) Test_cleanup_audit_records() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.CleanupAuditRecords(context.Background())
	s.Require().NoError(err)

	s.Assert().Equal("test-cleanup-operation-id", operation.ID)
	s.Assert().Equal(manage.CleanupTypeAuditRecords, operation.CleanupType)
	s.Assert().Equal(manage.CleanupOperationStatusRunning, operation.Status)
}

func (s *ClientSuite) Test_cleanup_audit_records_fails_for_unauthorised_client() {
	client := s.createAPIKeyClient("invalid-api-key")

	_, err := client.CleanupAuditRecords(context.Background())
	s.Require().Error(err)

	clientErr, isClientErr := err.(*errors.ClientError)
	s.Require().True(isClientErr)
	s.Assert().Equal(http.StatusUnauthorized, clientErr.StatusCode)
}

func (s *ClientSuite) Test_get_audit_records_cleanup_operation() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.GetCleanupOperation(
		context.Background(),
		manage.CleanupTypeAuditRecords,
		"test-operation-id",
	)
	s.Require().NoError(err)

	s.Assert().Equal("test-operation-id", operation.ID)
	s.Assert().Equal(manage.CleanupTypeAuditRecords, operation.CleanupType)
	s.Assert().Equal(int64(42), operation.ItemsDeleted)
}

func (s *ClientSuite) Test_wait_for_audit_records_cleanup_completion() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.WaitForCleanupCompletion(
		context.Background(),
		manage.CleanupTypeAuditRecords,
		"test-operation-id",
		time.Millisecond,
	)
	s.Require().NoError(err)

	s.Assert().Equal(manage.CleanupTypeAuditRecords, operation.CleanupType)
	s.Assert().Equal(manage.CleanupOperationStatusCompleted, operation.Status)
}
