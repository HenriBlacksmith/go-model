package api

func newTestSettings(baseURL, releaseID string) Settings {
	return Settings{
		BaseURL:           baseURL,
		DefaultPageSize:   10,
		ReleaseID:         releaseID,
		AuditEnabled:      true,
		AuditExcludePaths: []string{"/api/v1/health"},
	}
}
