// Tests for the RunStateHousekeeping method in the DeployEngine client.
package deployengine

import (
	"context"
	"net/http"
	"time"

	"github.com/newstack-cloud/bluelink/libs/blueprint-state/manage"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/errors"
)

func (s *ClientSuite) Test_run_state_housekeeping() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.RunStateHousekeeping(context.Background())
	s.Require().NoError(err)

	s.Assert().Equal("test-cleanup-operation-id", operation.ID)
	s.Assert().Equal(manage.CleanupTypeStateHousekeeping, operation.CleanupType)
	s.Assert().Equal(manage.CleanupOperationStatusRunning, operation.Status)
}

func (s *ClientSuite) Test_run_state_housekeeping_fails_for_unauthorised_client() {
	client := s.createAPIKeyClient("invalid-api-key")

	_, err := client.RunStateHousekeeping(context.Background())
	s.Require().Error(err)

	clientErr, isClientErr := err.(*errors.ClientError)
	s.Require().True(isClientErr)
	s.Assert().Equal(http.StatusUnauthorized, clientErr.StatusCode)
}

func (s *ClientSuite) Test_get_state_housekeeping_operation() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.GetCleanupOperation(
		context.Background(),
		manage.CleanupTypeStateHousekeeping,
		"test-operation-id",
	)
	s.Require().NoError(err)

	s.Assert().Equal("test-operation-id", operation.ID)
	s.Assert().Equal(manage.CleanupTypeStateHousekeeping, operation.CleanupType)
	s.Assert().Equal(manage.CleanupOperationStatusCompleted, operation.Status)
}

func (s *ClientSuite) Test_wait_for_state_housekeeping_completion() {
	client := s.createAPIKeyClient(testAPIKey)

	operation, err := client.WaitForCleanupCompletion(
		context.Background(),
		manage.CleanupTypeStateHousekeeping,
		"test-operation-id",
		time.Millisecond,
	)
	s.Require().NoError(err)

	s.Assert().Equal(manage.CleanupTypeStateHousekeeping, operation.CleanupType)
	s.Assert().Equal(manage.CleanupOperationStatusCompleted, operation.Status)
}
