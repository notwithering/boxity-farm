package boxity

import (
	"context"
	"fmt"
	"main/boxity/api"
	"sync"
	"time"
)

type User struct {
	mu   sync.RWMutex
	ctx  api.Context
	user api.User
}

func NewUser(ctx context.Context) *User {
	return &User{
		ctx: api.Context{
			Context: ctx,
		},
	}
}

// TODO
// func (w *User) run() {
// 	for {
// 		select {
// 		case <-w.Context().Context.Done():
// 			return
// 		case <-time.Tick(13 * time.Minute):
// 			w.mu.RLock()
// 			loggedIn := w.loggedIn
// 			w.mu.RUnlock()
//
// 			if !loggedIn {
// 				continue
// 			}
//
// 			if err := w.Login(); err != nil {
// 				w.log(err)
// 			}
// 		}
// 	}
// }

func (u *User) Context() api.Context {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.ctx
}

func (u *User) Data() api.User {
	u.mu.RLock()
	defer u.mu.RUnlock()
	return u.user
}

func (u *User) LoggedIn() bool {
	return u.Context().AccessToken != ""
}

func (u *User) sleep(d time.Duration) bool {
	select {
	case <-u.Context().Context.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (u *User) log(a ...any) {
	fmt.Println(a...)
}

func (u *User) Login() error {
	data, err := api.Bootstrap(u.Context())
	if err != nil {
		return err
	}

	u.mu.Lock()
	if data.Session != "" {
		u.ctx.Session = data.Session
	}
	u.ctx.AccessToken = data.Principal.AccessToken
	u.user.CreatedAt = data.Principal.User.CreatedAt
	u.user.DisplayName = data.Principal.User.DisplayName
	u.user.Email = data.Principal.User.Email
	u.user.LastLogin = data.Principal.User.LastLogin
	u.user.ProfilePicture = data.Principal.User.ProfilePicture
	u.user.Username = data.Principal.User.Username
	u.user.ID = data.Principal.User.ID
	u.mu.Unlock()

	return nil
}

func (u *User) RewardStart() (api.RewardStartData, error) {
	return api.RewardStart(u.Context())
}
func (u *User) RewardClaim(ticket string) (api.RewardClaimData, error) {
	claimData, err := api.RewardClaim(u.Context(), ticket)
	if err != nil {
		return api.RewardClaimData{}, err
	}

	u.mu.Lock()
	u.user.Bux = claimData.Bux
	u.mu.Unlock()

	return claimData, err
}

func (u *User) SendBux(username string, amount int) (api.Trade, error) {
	return api.MakeTrade(u.Context(), api.TradeRequest{
		RecieverUsername: username,
		SenderBux:        amount,
	})
}

func (u *User) AcceptTrade(id string) error {
	trade, err := api.RespondTrade(u.Context(), id, true)
	if err != nil {
		return err
	}

	u.mu.Lock()
	u.user.Bux = u.user.Bux + trade.SenderBux - trade.ReceiverBux
	u.mu.Unlock()

	return nil
}

func (u *User) Update() error {
	user, err := api.GetUserMe(u.Context())
	if err != nil {
		return err
	}

	u.mu.Lock()
	u.user.ID = user.ID
	u.user.Username = user.Username
	u.user.DisplayName = user.DisplayName
	u.user.ProfilePicture = user.ProfilePicture
	u.user.ClanTag = user.ClanTag
	u.user.ClanColor = user.ClanColor
	u.user.Country = user.Country
	u.user.HideFlag = user.HideFlag
	u.user.About = user.About
	u.user.FollowersCount = user.FollowersCount
	u.user.FollowingCount = user.FollowingCount
	u.user.ConnectionsCount = user.ConnectionsCount
	u.user.Bux = user.Bux
	u.user.Gems = user.Gems
	u.user.CreatedAt = user.CreatedAt
	u.mu.Unlock()

	return nil
}

func (u *User) FollowUser(userId string) error {
	return api.FollowUser(u.Context(), userId)
}

func (u *User) GetConnectionRequests() (api.ConnectionRequestList, error) {
	return api.GetConnectionRequests(u.Context())
}

func (u *User) ConnectionRequestUser(userId string) error {
	return api.ConnectionRequestUser(u.Context(), userId)
}

func (u *User) ConnectionAccept(requestID string) error {
	return api.ConnectionAccept(u.Context(), requestID)
}

func (u *User) ClaimMission(missionId string) (api.ClaimMissionData, error) {
	claim, err := api.ClaimMission(u.Context(), missionId)
	if err != nil {
		return api.ClaimMissionData{}, err
	}

	u.mu.Lock()
	u.user.Bux = claim.NewBux
	u.mu.Unlock()

	return claim, nil
}

func (u *User) GetMissions() (api.Missions, error) {
	return api.GetMissions(u.Context())
}

func (u *User) NewMessage(conversationID, content string) (api.Message, error) {
	return api.MakeMessage(u.Context(), conversationID, content)
}

func (u *User) SetBux(bux int) {
	u.mu.Lock()
	u.user.Bux = bux
	u.mu.Unlock()
}
