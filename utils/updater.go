package utils

import (
	"encoding/json"

	"github.com/Masterminds/semver/v3"
	"github.com/zenpaw-labs/skypaw/network"
)

func UnmarshalGithubLatestReleaseResponse(data []byte) (GithubLatestReleaseResponse, error) {
	var r GithubLatestReleaseResponse
	err := json.Unmarshal(data, &r)
	return r, err
}

func (r *GithubLatestReleaseResponse) Marshal() ([]byte, error) {
	return json.Marshal(r)
}

type GithubLatestReleaseResponse struct {
	TagName string  `json:"tag_name"`
	HTMLURL string  `json:"html_url"`
	Body    string  `json:"body"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func IsUpdatesAvailable(currentVersion string) (bool, string, error) {
	cVer, err := semver.NewVersion(currentVersion)
	if err != nil {
		return false, "", err
	}
	githubResponse := GithubLatestReleaseResponse{}
	if err := network.GetJSON(network.GithubLatestReleaseEndpoint, &githubResponse); err != nil {
		return false, "", err
	}
	lVer, err := semver.NewVersion(githubResponse.TagName)
	if err != nil {
		return false, "", err
	}

	return lVer.GreaterThan(cVer), lVer.String(), nil
}
