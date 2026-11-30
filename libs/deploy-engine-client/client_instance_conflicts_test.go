// Tests for the 409 responses the DeployEngine client reports when a create, update or
// destroy conflicts with an existing instance or with the instance a change set was staged for.
package deployengine

import (
	"context"
	"net/http"

	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/errors"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/internal/testutils"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/types"
)

func (s *ClientSuite) Test_create_blueprint_instance_reports_the_instance_holding_the_name() {
	_, err := s.createInstance(&types.BlueprintInstancePayload{
		InstanceName: testutils.StubTakenInstanceName,
	})
	s.Require().Error(err)

	clientErr, isAlreadyExists := errors.IsInstanceAlreadyExistsError(err)
	s.Require().True(isAlreadyExists)
	s.Assert().Equal(http.StatusConflict, clientErr.StatusCode)
	s.Assert().Equal(testutils.StubNameHolderInstanceID, clientErr.InstanceID)
	s.Assert().Empty(clientErr.ChangesetInstanceID)
}

func (s *ClientSuite) Test_create_blueprint_instance_reports_a_name_conflict_without_the_holder() {
	_, err := s.createInstance(&types.BlueprintInstancePayload{
		InstanceName: testutils.StubTakenNameHolderGoneInstanceName,
	})
	s.Require().Error(err)

	clientErr, isAlreadyExists := errors.IsInstanceAlreadyExistsError(err)
	s.Require().True(isAlreadyExists)
	s.Assert().Empty(clientErr.InstanceID)

	_, isMismatch := errors.IsChangesetInstanceMismatchError(err)
	s.Assert().False(isMismatch)
}

func (s *ClientSuite) Test_create_blueprint_instance_reports_a_change_set_staged_for_another_instance() {
	_, err := s.createInstance(&types.BlueprintInstancePayload{
		InstanceName: "test-new-instance",
		ChangeSetID:  testutils.StubOtherInstanceChangesetID,
	})
	s.Require().Error(err)

	clientErr, isMismatch := errors.IsChangesetInstanceMismatchError(err)
	s.Require().True(isMismatch)
	s.Assert().Equal(http.StatusConflict, clientErr.StatusCode)
	s.Assert().Equal(testutils.StubChangesetInstanceID, clientErr.ChangesetInstanceID)
	s.Assert().Empty(clientErr.InstanceID)

	_, isDriftBlocked := errors.IsDriftBlockedError(err)
	s.Assert().False(isDriftBlocked)
	_, isAlreadyExists := errors.IsInstanceAlreadyExistsError(err)
	s.Assert().False(isAlreadyExists)
}

func (s *ClientSuite) Test_update_blueprint_instance_reports_a_change_set_staged_for_a_new_instance() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.UpdateBlueprintInstance(
		context.Background(),
		"test-instance-100",
		&types.BlueprintInstancePayload{
			BlueprintDocumentInfo: types.BlueprintDocumentInfo{FileSourceScheme: "file"},
			ChangeSetID:           testutils.StubNewInstanceChangesetID,
		},
	)
	s.Require().Error(err)

	clientErr, isMismatch := errors.IsChangesetInstanceMismatchError(err)
	s.Require().True(isMismatch)
	s.Assert().Equal("test-instance-100", clientErr.InstanceID)
	s.Assert().Empty(clientErr.ChangesetInstanceID)
}

func (s *ClientSuite) Test_destroy_blueprint_instance_reports_a_change_set_staged_for_another_instance() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.DestroyBlueprintInstance(
		context.Background(),
		"test-instance-100",
		&types.DestroyBlueprintInstancePayload{
			ChangeSetID: testutils.StubOtherInstanceChangesetID,
		},
	)
	s.Require().Error(err)

	clientErr, isMismatch := errors.IsChangesetInstanceMismatchError(err)
	s.Require().True(isMismatch)
	s.Assert().Equal("test-instance-100", clientErr.InstanceID)
	s.Assert().Equal(testutils.StubChangesetInstanceID, clientErr.ChangesetInstanceID)
}

func (s *ClientSuite) Test_update_blueprint_instance_still_reports_drift_as_drift() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.UpdateBlueprintInstance(
		context.Background(),
		"test-instance-100",
		&types.BlueprintInstancePayload{
			BlueprintDocumentInfo: types.BlueprintDocumentInfo{FileSourceScheme: "file"},
			ChangeSetID:           testutils.StubDriftBlockedChangesetID,
		},
	)
	s.Require().Error(err)

	clientErr, isDriftBlocked := errors.IsDriftBlockedError(err)
	s.Require().True(isDriftBlocked)
	s.Assert().Equal(testutils.StubDriftBlockedChangesetID, clientErr.DriftBlockedResponse.ChangesetID)
	s.Assert().NotNil(clientErr.DriftBlockedResponse.ReconciliationResult)

	_, isMismatch := errors.IsChangesetInstanceMismatchError(err)
	s.Assert().False(isMismatch)
	_, isAlreadyExists := errors.IsInstanceAlreadyExistsError(err)
	s.Assert().False(isAlreadyExists)
}

func (s *ClientSuite) createInstance(
	payload *types.BlueprintInstancePayload,
) (*types.BlueprintInstanceResponse, error) {
	payload.FileSourceScheme = "file"
	return s.createAPIKeyClient(testAPIKey).CreateBlueprintInstance(context.Background(), payload)
}
