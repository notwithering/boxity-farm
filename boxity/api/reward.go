package api

import (
	"net/http"
	"time"
)

type RewardStartData struct {
	MinWatchSec int    `json:"minWatchSec"`
	RewardBux   int    `json:"rewardBux"`
	Ticket      string `json:"ticket"`
}

func RewardStart(ctx Context) (RewardStartData, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/ads/reward/start", []byte("{\"mode\":\"managed\"}"))
	if err != nil {
		return RewardStartData{}, err
	}

	ctx.addContext(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := doWithBackoff(req)
	if err != nil {
		return RewardStartData{}, err
	}
	defer resp.Body.Close()

	return parse[RewardStartData](resp)
}

type RewardClaimData struct {
	Granted        int       `json:"granted"`
	Bux            int       `json:"bux"`
	NextAt         time.Time `json:"nextAt"`
	RemainingToday int       `json:"remainingToday"`
}

func RewardClaim(ctx Context, ticket string) (RewardClaimData, error) {
	reqBody := []byte("{\"ticket\":\"" + ticket + "\"}")
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/ads/reward/claim", reqBody)
	if err != nil {
		return RewardClaimData{}, err
	}

	ctx.addContext(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := doWithBackoff(req)
	if err != nil {
		return RewardClaimData{}, err
	}
	defer resp.Body.Close()

	return parse[RewardClaimData](resp)
}
