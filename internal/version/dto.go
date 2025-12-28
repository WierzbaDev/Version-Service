package version

type UpsertVersionRequest struct {
	Platform            string `json:"platform" binding:"required"`
	LatestVersion       string `json:"latestVersion" binding:"required"`
	MinSupportedVersion string `json:"minSupportedVersion" binding:"required"`
}
