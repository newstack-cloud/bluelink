package types

import "github.com/newstack-cloud/bluelink/libs/blueprint-state/manage"

// AuditRecordQuery narrows a read of the deploy engine's audit trail.
// A zero-valued field leaves that filter out of the query. Any other value is sent
// as given, so the engine rejects a negative bound or limit rather than ignoring it.
type AuditRecordQuery struct {
	// From bounds the query to records at or after this unix timestamp in seconds.
	// Inclusive.
	From int64
	// To bounds the query to records before this unix timestamp in seconds.
	// Exclusive.
	To int64
	// After resumes the listing immediately after a record already read.
	// Pass the NextCursor of the previous page. The engine ignores a cursor whose
	// AfterTimestamp is zero and starts the listing again at From.
	After *AuditRecordCursor
	// Action restricts the query to a single action name, such as "instance.destroy".
	Action string
	// PrincipalSubject restricts the query to the actions of one principal.
	PrincipalSubject string
	// Outcome restricts the query to manage.OutcomeSuccess or manage.OutcomeFailure.
	Outcome string
	// Limit caps the number of records returned. Zero applies the engine's default
	// (manage.DefaultAuditQueryLimit). The engine rejects a limit above 1000.
	Limit int
}

// AuditRecordCursor resumes an audit trail listing after a record.
type AuditRecordCursor struct {
	AfterTimestamp int64  `json:"afterTimestamp"`
	AfterID        string `json:"afterId"`
}

// AuditRecordsPage holds a page of the audit trail.
type AuditRecordsPage struct {
	// Records are the matching records, oldest first.
	Records []*manage.AuditRecord `json:"records"`
	// HasMore says whether the trail holds further records matching the query
	// beyond this page. A page is the whole answer only when this is false.
	HasMore bool `json:"hasMore"`
	// NextCursor resumes the listing immediately after this page,
	// and is nil when nothing follows it.
	NextCursor *AuditRecordCursor `json:"nextCursor,omitempty"`
}
