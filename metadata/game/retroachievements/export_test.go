package retroachievements

// DecodeCauseForTest exposes decodeCause to external tests with custom JSON targets.
func DecodeCauseForTest(err error, dst any) error { return decodeCause(err, dst) }
