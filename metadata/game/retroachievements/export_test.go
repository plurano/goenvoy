package retroachievements

// DecodeCauseForTest exposes decodeCause to external tests with custom JSON targets.
func DecodeCauseForTest(err error, dst any) error { return decodeCause(err, dst) }

// TransportCauseForTest exposes transportCause for direct request and response comparisons.
func TransportCauseForTest(err error, request bool) error { return transportCause(err, request) }

// BodyCloseErrorForTest wraps a close failure as the client does.
func BodyCloseErrorForTest(err error) error { return newBodyCloseError("retroachievements", err) }
