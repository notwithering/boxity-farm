package farm

import (
	"context"
	"fmt"
	"main/api"
	"sync"
	"time"
)

type Worker struct {
	ID int

	mu       sync.RWMutex
	ctx      api.Context
	user     api.User
	loggedIn bool

	adFarmStatus      uint8
	missionFarmStatus uint8
}

func NewWorker(id int, ctx context.Context) *Worker {
	return &Worker{
		ID: id,
		ctx: api.Context{
			Context: ctx,
		},
	}
}

func (w *Worker) run() {
	for {
		select {
		case <-w.Context().Context.Done():
			return
		case <-time.Tick(13 * time.Minute):
			w.mu.RLock()
			loggedIn := w.loggedIn
			w.mu.RUnlock()

			if !loggedIn {
				continue
			}

			if err := w.Login(); err != nil {
				w.log(err)
			}
		}
	}
}

func (w *Worker) Context() api.Context {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.ctx
}

func (w *Worker) User() api.User {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.user
}

func (w *Worker) LoggedIn() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.loggedIn
}

func (w *Worker) sleep(d time.Duration) bool {
	select {
	case <-w.Context().Context.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (w *Worker) log(a ...any) {
	fmt.Printf("[worker %d] ", w.ID)
	fmt.Println(a...)
}

func (w *Worker) Login() error {
	data, err := api.Bootstrap(w.Context())
	if err != nil {
		return err
	}

	w.mu.Lock()
	if data.Session != "" {
		w.ctx.Session = data.Session
	}
	w.ctx.AccessToken = data.Principal.AccessToken
	w.user.CreatedAt = data.Principal.User.CreatedAt
	w.user.DisplayName = data.Principal.User.DisplayName
	w.user.Email = data.Principal.User.Email
	w.user.LastLogin = data.Principal.User.LastLogin
	w.user.ProfilePicture = data.Principal.User.ProfilePicture
	w.user.Username = data.Principal.User.Username
	w.user.ID = data.Principal.User.ID
	w.loggedIn = true
	w.mu.Unlock()

	return nil
}

func (w *Worker) Reward() (api.RewardClaimData, error) {
	startData, err := api.RewardStart(w.Context())
	if err != nil {
		return api.RewardClaimData{}, err
	}

	if w.sleep(time.Duration(startData.MinWatchSec)*time.Second + 500*time.Millisecond) {
		return api.RewardClaimData{}, context.Canceled
	}

	claimData, err := api.RewardClaim(w.Context(), startData.Ticket)
	if err != nil {
		return api.RewardClaimData{}, err
	}

	w.mu.Lock()
	w.user.Bux = claimData.Bux
	w.mu.Unlock()

	return claimData, nil
}

func (w *Worker) SendBux(username string, amount int) (api.Trade, error) {
	return api.MakeTrade(w.Context(), api.TradeRequest{
		RecieverUsername: username,
		SenderBux:        amount,
	})
}

func (w *Worker) AcceptTrade(id string) error {
	trade, err := api.RespondTrade(w.Context(), id, true)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.user.Bux = w.user.Bux + trade.SenderBux - trade.ReceiverBux
	w.mu.Unlock()

	return nil
}

func (w *Worker) Update() error {
	user, err := api.GetUserMe(w.Context())
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.user.ID = user.ID
	w.user.Username = user.Username
	w.user.DisplayName = user.DisplayName
	w.user.ProfilePicture = user.ProfilePicture
	w.user.ClanTag = user.ClanTag
	w.user.ClanColor = user.ClanColor
	w.user.Country = user.Country
	w.user.HideFlag = user.HideFlag
	w.user.About = user.About
	w.user.FollowersCount = user.FollowersCount
	w.user.FollowingCount = user.FollowingCount
	w.user.ConnectionsCount = user.ConnectionsCount
	w.user.Bux = user.Bux
	w.user.Gems = user.Gems
	w.user.CreatedAt = user.CreatedAt
	w.mu.Unlock()

	return nil
}

func (w *Worker) FollowUser(userId string) error {
	err := api.FollowUser(w.Context(), userId)
	if err != nil {
		return err
	}

	return nil
}

func (w *Worker) GetConnectionRequests() (api.ConnectionRequestList, error) {
	reqs, err := api.GetConnectionRequests(w.Context())
	if err != nil {
		return api.ConnectionRequestList{}, err
	}

	return reqs, nil
}

func (w *Worker) ConnectionRequestUser(userId string) error {
	err := api.ConnectionRequestUser(w.Context(), userId)
	if err != nil {
		return err
	}

	return nil
}

func (w *Worker) ConnectionAccept(requestID string) error {
	err := api.ConnectionAccept(w.Context(), requestID)
	if err != nil {
		return err
	}

	return nil
}

func (w *Worker) ClaimMission(missionId string) (api.ClaimMissionData, error) {
	claim, err := api.ClaimMission(w.Context(), missionId)
	if err != nil {
		return api.ClaimMissionData{}, err
	}

	w.mu.Lock()
	w.user.Bux = claim.NewBux
	w.mu.Unlock()

	return claim, nil
}

func (w *Worker) GetMissions() (api.Missions, error) {
	missions, err := api.GetMissions(w.Context())
	if err != nil {
		return api.Missions{}, err
	}

	return missions, nil
}

func (w *Worker) NewMessage(conversationID, content string) (api.Message, error) {
	return api.MakeMessage(w.Context(), conversationID, content)
}
