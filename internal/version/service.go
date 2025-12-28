package version

import (
	"golang.org/x/mod/semver"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Check(platform, currentVersion string) (map[string]interface{}, error) {
	v, err := s.repo.GetByPlatform(platform)
	if err != nil {
		return nil, err
	}

	forceUpdate := semver.Compare("v"+currentVersion, "v"+v.MinSupportedVersion) < 0

	return map[string]interface{}{
		"latestVersion":       v.LatestVersion,
		"minSupportedVersion": v.MinSupportedVersion,
		"forceUpdate":         forceUpdate,
	}, nil
}

func (s *Service) UpsertVersion(v AppVersion) error {
	return s.repo.Upsert(v)
}

func (s *Service) UpdateVersion(v AppVersion) error {
	return s.repo.Update(v)
}

func (s *Service) DeleteVersion(platform string) error {
	return s.repo.Delete(platform)
}
