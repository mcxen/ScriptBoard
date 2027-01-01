package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/mod/semver"
)

const releaseAPI = "https://api.github.com/repos/" + updateRepo + "/releases"

func versionTag(version string) string {
	return "v" + strings.TrimPrefix(version, "v")
}

func isBetaVersion(version string) bool {
	pre := semver.Prerelease(versionTag(version))
	return pre == "-beta" || strings.HasPrefix(pre, "-beta.")
}

type githubRelease struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
	} `json:"assets"`
}

func (r githubRelease) hasAPK() bool {
	for _, asset := range r.Assets {
		if asset.Name == apkName(r.Tag) {
			return true
		}
	}
	return false
}

// GitHub lists releases by date, not by version. Include stable versions
// so a beta installation can graduate to the corresponding stable release.
func (s *mirrorSource) betaTag(ctx context.Context, apk bool) (string, error) {
	const pageSize = 20
	var best string
	for page := 1; page <= 10; page++ {
		url := fmt.Sprintf("%s?per_page=%d&page=%d", releaseAPI, pageSize, page)
		var releases []githubRelease
		// Each entry includes the release notes and the full asset list.
		_, err := readUpdateJSON(ctx, s, url, 8<<20, &releases)
		if err != nil {
			return "", err
		}
		stable := false
		for _, r := range releases {
			if r.Draft || !semver.IsValid(r.Tag) || apk && !r.hasAPK() {
				continue
			}
			if semver.Prerelease(r.Tag) == "" && !r.Prerelease {
				stable = true
			} else if !isBetaVersion(r.Tag) {
				continue
			}
			if semver.Compare(r.Tag, best) > 0 {
				best = r.Tag
			}
		}
		if stable || len(releases) < pageSize {
			break
		}
	}
	if best == "" {
		return "", errors.New("update: no published stable or beta release")
	}
	return best, nil
}
