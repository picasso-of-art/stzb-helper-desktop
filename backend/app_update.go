package main

// app_update.go: the update check (formerly part of app_reference.go, which was
// removed together with the 资料查询 page).

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	releaseLatestURL = "https://github.com/CNdahan/stzbHelperXc/releases/latest"
	releaseAPIURL    = "https://api.github.com/repos/CNdahan/stzbHelperXc/releases/latest"
	releaseTagPrefix = "https://github.com/CNdahan/stzbHelperXc/releases/tag/"
	userAgent        = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) stzbHelper"
)

var (
	// The binary used href="/CNdahan/stzbHelperXc/releases/tag/([^"]+)"; GitHub
	// now emits absolute URLs, so match the path fragment anywhere.
	releaseTagRe = regexp.MustCompile(`releases/tag/([^"?#\\\s]+)`)
	apiLatestRe  = regexp.MustCompile(`"tag_name"\s*:\s*"([^"]+)"`)
)

// latestReleaseTag extracts the newest tag from the releases page, falling back
// to the GitHub API when the HTML no longer carries it.
func latestReleaseTag(body []byte) string {
	if m := releaseTagRe.FindSubmatch(body); len(m) >= 2 {
		return string(m[1])
	}
	client := &http.Client{Timeout: 20 * time.Second}
	req, err := http.NewRequest(http.MethodGet, releaseAPIURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	apiBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	if m := apiLatestRe.FindSubmatch(apiBody); len(m) >= 2 {
		return string(m[1])
	}
	return ""
}

// CheckUpdate fetches the GitHub releases page and compares the newest tag.
func (a *App) CheckUpdate() string {
	result := map[string]interface{}{
		"hasUpdate":  false,
		"latestVer":  Version,
		"currentVer": Version,
		"releaseUrl": "",
		"message":    "",
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest(http.MethodGet, releaseLatestURL, nil)
	if err != nil {
		result["message"] = "创建请求失败: " + err.Error()
		return responseData(result)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html")

	resp, err := client.Do(req)
	if err != nil {
		result["message"] = "检查更新失败: " + err.Error()
		return responseData(result)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result["message"] = "读取更新信息失败: " + err.Error()
		return responseData(result)
	}
	if resp.StatusCode != http.StatusOK {
		// e.g. the GitHub repo is gone (404) - report it without failing hard
		log.Printf("检查更新: HTTP %d from %s", resp.StatusCode, releaseLatestURL)
		result["message"] = fmt.Sprintf("检查更新失败: HTTP %d", resp.StatusCode)
		return responseData(result)
	}

	latest := latestReleaseTag(body)
	if latest == "" {
		if final := resp.Request.URL.String(); strings.Contains(final, "/releases/tag/") {
			latest = final[strings.Index(final, "/releases/tag/")+len("/releases/tag/"):]
		}
	}
	if i := strings.IndexAny(latest, "?#"); i >= 0 {
		latest = latest[:i]
	}
	if latest == "" {
		log.Printf("检查更新: 未解析到版本, final=%s, body=%d bytes", resp.Request.URL, len(body))
		result["message"] = "未找到版本信息"
		return responseData(result)
	}
	result["latestVer"] = latest
	result["releaseUrl"] = releaseTagPrefix + latest
	result["hasUpdate"] = latest != Version
	if latest != Version {
		result["message"] = "发现新版本: " + latest
	} else {
		result["message"] = "已是最新版本"
	}
	log.Printf("检查更新: 当前 %s, 最新 %s", Version, latest)
	return responseData(result)
}
