package api

import (
	"net/http"
	"time"
)

type User struct {
	ID             string `json:"_id"`
	Username       string `json:"username"`
	DisplayName    string `json:"displayName"`
	ProfilePicture string `json:"pfp"`
	ClanTag        string `json:"clanTag"`
	ClanColor      string `json:"clanColor"`
	Country        string `json:"country"`
	HideFlag       bool   `json:"hideFlag"`
	About          string `json:"about"`
	// SocialLinks       `json:"socialLinks"`
	FollowersCount   int `json:"followersCount"`
	FollowingCount   int `json:"followingCount"`
	ConnectionsCount int `json:"connectionsCount"`
	// Stats
	// Streak
	// LevelRewards
	Bux               int       `json:"bux"`
	Gems              int       `json:"gems"`
	CreatedAt         time.Time `json:"createdAt"`
	AccountKind       string    `json:"accountKind"`
	Banned            bool      `json:"banned"`
	IsFollowing       bool      `json:"isFollowing"`
	IsFriend          bool      `json:"isFriend"`
	HasPendingRequest bool      `json:"hasPendingRequest"`
	IsBlocked         bool      `json:"isBlocked"`
	// Pass
	Email     string    `json:"email"`
	LastLogin time.Time `json:"lastLogin"`
}

type Principal struct {
	AccessToken     string `json:"accessToken"`
	AccountKind     string `json:"accountKind"`
	GamePlaytimeSec int    `json:"gamePlaytimeSec"`
	Identities      []Identity
	// Principal
	User User `json:"user"`
}

type Identity struct {
	DisplayName   string    `json:"displayName"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"emailVerified"`
	LinkedAt      time.Time `json:"linkedAt"`
	Provider      string    `json:"provider"`
}

type BootstrapData struct {
	Principal Principal
	Session   string
}

func Bootstrap(ctx Context) (BootstrapData, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/api/identity/bootstrap", nil)
	if err != nil {
		return BootstrapData{}, err
	}

	ctx.addContext(req)

	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/jxl,image/avif,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("accept-language", "en-US,en;q=0.8")
	req.Header.Set("cache-control", "no-cache")
	req.Header.Set("pragma", "no-cache")
	req.Header.Set("priority", "u=0, i")
	req.Header.Set("sec-ch-ua", "\"Chromium\";v=\"158\", \"Not.A/Brand\";v=\"24\", \"Brave\";v=\"158\"")
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", "\"Linux\"")
	req.Header.Set("sec-fetch-dest", "document")
	req.Header.Set("sec-fetch-mode", "navigate")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-fetch-user", "?1")
	req.Header.Set("upgrade-insecure-requests", "1")
	req.Header.Set("user-agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36")

	monitor := func(resp *http.Response) bool {
		data, err := parse[errorData](resp)
		if err != nil {
			return false
		}

		if data.Code == "BOOTSTRAP_CHALLENGE_REQUIRED" {
			return true
		}

		return false
	}

	resp, err := doWithBackoffWithMonitor(req, monitor)
	if err != nil {
		return BootstrapData{}, err
	}
	defer resp.Body.Close()

	principal, err := parse[Principal](resp)
	if err != nil {
		return BootstrapData{}, err
	}

	data := BootstrapData{
		Principal: principal,
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "__Host-bloxity_session" {
			data.Session = cookie.Value
			break
		}
	}

	return data, nil
}
