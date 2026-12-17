package retroachievements

// DecodeCauseForTest exposes decodeCause to external tests with custom JSON targets.
func DecodeCauseForTest(err error, dst any) error { return decodeCause(err, dst) }

// TransportCauseForTest exposes transportCause for direct request and response comparisons.
func TransportCauseForTest(err error, request bool) error { return transportCause(err, request) }
