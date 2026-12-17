package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Release struct {
	TagName string `json:"tag_name"`
	URL     string `json:"html_url"`
}

func checkForUpdate() error {
	const url = "https://api.github.com/repos/loissascha/dzgoi/releases/latest"

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GithubAPI: %s", resp.Status)
	}

	var release Release
	err = json.NewDecoder(resp.Body).Decode(&release)
	if err != nil {
		return err
	}

	if release.TagName != version {
		fmt.Println("There's a newer version available:", release.TagName, "url:", release.URL)
	}
	return nil
}
