// Tests for the QueryAuditRecords and GetAuditRecord methods in the DeployEngine client.
package deployengine

import (
	"context"
	"net/http"
	"net/url"

	"github.com/newstack-cloud/bluelink/libs/blueprint-state/manage"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/errors"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/internal/testutils"
	"github.com/newstack-cloud/bluelink/libs/deploy-engine-client/types"
)

func (s *ClientSuite) Test_query_audit_records() {
	client := s.createAPIKeyClient(testAPIKey)

	page, err := client.QueryAuditRecords(context.Background(), nil)
	s.Require().NoError(err)

	s.Require().Len(page.Records, 2)
	s.Assert().Equal(testutils.StubAuditRecordID, page.Records[0].ID)
	s.Assert().Equal("instance.destroy", page.Records[0].Action)
	s.Assert().Equal(manage.OutcomeSuccess, page.Records[0].Outcome)
	s.Assert().Equal(testutils.StubSecondAuditRecordID, page.Records[1].ID)
	s.Assert().False(page.HasMore)
	s.Assert().Nil(page.NextCursor)
	s.Assert().Empty(s.lastAuditQuery)
}

func (s *ClientSuite) Test_query_audit_records_sends_every_filter() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		From: 1700000000,
		To:   1700003600,
		After: &types.AuditRecordCursor{
			AfterTimestamp: 1700000100,
			AfterID:        "test-after-id",
		},
		Action:           "instance.destroy",
		PrincipalSubject: "test-principal",
		Outcome:          manage.OutcomeFailure,
		Limit:            50,
	})
	s.Require().NoError(err)

	s.Assert().Equal(url.Values{
		"from":             {"1700000000"},
		"to":               {"1700003600"},
		"afterTimestamp":   {"1700000100"},
		"afterId":          {"test-after-id"},
		"action":           {"instance.destroy"},
		"principalSubject": {"test-principal"},
		"outcome":          {"failure"},
		"limit":            {"50"},
	}, s.lastAuditQuery)
}

func (s *ClientSuite) Test_query_audit_records_leaves_unset_filters_out() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		Action: "instance.destroy",
	})
	s.Require().NoError(err)

	s.Assert().Equal(url.Values{"action": {"instance.destroy"}}, s.lastAuditQuery)
}

func (s *ClientSuite) Test_query_audit_records_pages_with_the_next_cursor() {
	client := s.createAPIKeyClient(testAPIKey)

	page, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		Limit: 1,
	})
	s.Require().NoError(err)

	s.Require().Len(page.Records, 1)
	s.Assert().True(page.HasMore)
	s.Require().NotNil(page.NextCursor)
	s.Assert().Equal(testutils.StubAuditRecordID, page.NextCursor.AfterID)
	s.Assert().Equal(page.Records[0].Timestamp, page.NextCursor.AfterTimestamp)

	_, err = client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		After: page.NextCursor,
		Limit: 1,
	})
	s.Require().NoError(err)

	s.Assert().Equal(testutils.StubAuditRecordID, s.lastAuditQuery.Get("afterId"))
}

func (s *ClientSuite) Test_query_audit_records_reports_a_rejected_filter() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		Outcome: "unknown",
	})
	s.Require().Error(err)

	clientErr, isValidationErr := errors.IsValidationError(err)
	s.Require().True(isValidationErr)
	s.Assert().Equal(http.StatusBadRequest, clientErr.StatusCode)
	s.Assert().Contains(clientErr.Message, "outcome")
}

func (s *ClientSuite) Test_query_audit_records_fails_for_unauthorised_client() {
	client := s.createAPIKeyClient("invalid-api-key")

	_, err := client.QueryAuditRecords(context.Background(), nil)
	s.Require().Error(err)

	clientErr, isClientErr := err.(*errors.ClientError)
	s.Require().True(isClientErr)
	s.Assert().Equal(http.StatusUnauthorized, clientErr.StatusCode)
}

func (s *ClientSuite) Test_get_audit_record() {
	client := s.createAPIKeyClient(testAPIKey)

	record, err := client.GetAuditRecord(context.Background(), testutils.StubAuditRecordID)
	s.Require().NoError(err)

	s.Assert().Equal(testutils.StubAuditRecordID, record.ID)
	s.Assert().Equal("instance.destroy", record.Action)
	s.Assert().Equal("test-principal", record.PrincipalSubject)
}

func (s *ClientSuite) Test_get_audit_record_reports_an_unknown_id_as_not_found() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.GetAuditRecord(context.Background(), "missing-record-id")
	s.Require().Error(err)

	clientErr, isNotFound := errors.IsNotFoundError(err)
	s.Require().True(isNotFound)
	s.Assert().Contains(clientErr.Message, "missing-record-id")
}

func (s *ClientSuite) Test_get_audit_record_escapes_the_id() {
	client := s.createAPIKeyClient(testAPIKey)

	// Unescaped, everything from the "?" would be sent as a query string, and the
	// request would fetch the stub's record instead of looking up this ID.
	_, err := client.GetAuditRecord(
		context.Background(),
		testutils.StubAuditRecordID+"?limit=1",
	)
	s.Require().Error(err)

	_, isNotFound := errors.IsNotFoundError(err)
	s.Assert().True(isNotFound)
}

func (s *ClientSuite) Test_get_audit_record_fails_for_unauthorised_client() {
	client := s.createAPIKeyClient("invalid-api-key")

	_, err := client.GetAuditRecord(context.Background(), testutils.StubAuditRecordID)
	s.Require().Error(err)

	clientErr, isClientErr := err.(*errors.ClientError)
	s.Require().True(isClientErr)
	s.Assert().Equal(http.StatusUnauthorized, clientErr.StatusCode)
}

func (s *ClientSuite) Test_query_audit_records_sends_negative_values_for_the_engine_to_reject() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		From:  -1,
		To:    -1,
		Limit: -5,
	})
	s.Require().NoError(err)

	s.Assert().Equal(url.Values{
		"from":  {"-1"},
		"to":    {"-1"},
		"limit": {"-5"},
	}, s.lastAuditQuery)
}

func (s *ClientSuite) Test_query_audit_records_fails_for_a_page_with_more_records_and_no_cursor() {
	client := s.createAPIKeyClient(testAPIKey)

	_, err := client.QueryAuditRecords(context.Background(), &types.AuditRecordQuery{
		Action: testutils.StubMissingCursorAction,
	})
	s.Require().Error(err)

	_, isDeserialiseErr := err.(*errors.DeserialiseError)
	s.Assert().True(isDeserialiseErr)
}

func (s *ClientSuite) Test_get_audit_record_fails_when_the_response_holds_another_record() {
	client := s.createAPIKeyClient(testAPIKey)

	// The router cleans "." out of the path and redirects the request to the query
	// endpoint, which answers 200 with a page rather than a record.
	_, err := client.GetAuditRecord(context.Background(), ".")
	s.Require().Error(err)

	_, isDeserialiseErr := err.(*errors.DeserialiseError)
	s.Assert().True(isDeserialiseErr)
}

func (s *ClientSuite) Test_get_audit_record_fails_due_to_invalid_json_response() {
	client := s.createNoRetryAPIKeyClient()

	_, err := client.GetAuditRecord(context.Background(), deserialiseErrorTriggerID)
	s.Require().Error(err)

	_, isDeserialiseErr := err.(*errors.DeserialiseError)
	s.Assert().True(isDeserialiseErr)
}

func (s *ClientSuite) Test_get_audit_record_fails_due_to_internal_server_error() {
	client := s.createNoRetryAPIKeyClient()

	_, err := client.GetAuditRecord(context.Background(), internalServerErrorTriggerID)
	s.Require().Error(err)

	clientErr, isClientErr := err.(*errors.ClientError)
	s.Require().True(isClientErr)
	s.Assert().Equal(http.StatusInternalServerError, clientErr.StatusCode)
}

func (s *ClientSuite) Test_get_audit_record_fails_due_to_network_error() {
	client := s.createNoRetryAPIKeyClient()

	_, err := client.GetAuditRecord(context.Background(), networkErrorTriggerID)
	s.Require().Error(err)

	_, isRequestErr := err.(*errors.RequestError)
	s.Assert().True(isRequestErr)
}
