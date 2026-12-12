package api

import (
	"net/http"
)

type ClaimMissionData struct {
	NewBux int `json:"newBux"`
}

func ClaimMission(ctx Context, missionID string) (ClaimMissionData, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/missions/"+missionID+"/claim", nil)
	if err != nil {
		return ClaimMissionData{}, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return ClaimMissionData{}, err
	}
	defer resp.Body.Close()

	return parse[ClaimMissionData](resp)
}

type Mission struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Target      int    `json:"target"`
	Progress    int    `json:"progress"`
	Completed   bool   `json:"completed"`
	Claimed     bool   `json:"claimed"`
	XPReward    int    `json:"xpReward"`
	BuxReward   int    `json:"buxReward"`
}

type Missions struct {
	Daily    []Mission `json:"daily"`
	Weekly   []Mission `json:"weekly"`
	Seasonal []Mission `json:"seasonal"`
	// NextResets []Mission `json:"nextResets"`
}

func GetMissions(ctx Context) (Missions, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/missions", nil)
	if err != nil {
		return Missions{}, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return Missions{}, err
	}
	defer resp.Body.Close()

	return parse[Missions](resp)
}
