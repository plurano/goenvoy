package retroachievements

// DecodeCauseForTest exposes decodeCause to external tests with custom JSON targets.
func DecodeCauseForTest(err error) error { return decodeCause(err) }
