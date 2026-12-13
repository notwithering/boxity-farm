package api

import (
	"net/http"
	"time"
)

func GetUserMe(ctx Context) (User, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/social/profile", nil) // identical to /v1/social/me
	if err != nil {
		return User{}, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return User{}, err
	}
	defer resp.Body.Close()

	return parse[User](resp)
}

func GetUser(ctx Context, username string) (User, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/social/profile/"+username, nil)
	if err != nil {
		return User{}, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return User{}, err
	}
	defer resp.Body.Close()

	return parse[User](resp)
}

func FollowUser(ctx Context, userID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/follow/"+userID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func GetFollowing(ctx Context) ([]User, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/social/following", nil)
	if err != nil {
		return nil, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return parse[[]User](resp)
}

type ConnectionRequest struct {
	ID        string    `json:"_id"`
	User      User      `json:"user"`
	CreatedAt time.Time `json:"createdAt"`
}

type ConnectionRequestList struct {
	Incoming []ConnectionRequest `json:"incoming"`
	Outgoing []ConnectionRequest `json:"outgoing"`
}

func GetConnections(ctx Context) ([]User, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/social/connections", nil)
	if err != nil {
		return nil, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return parse[[]User](resp)
}

func GetConnectionRequests(ctx Context) (ConnectionRequestList, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/social/connections/requests", nil)
	if err != nil {
		return ConnectionRequestList{}, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return ConnectionRequestList{}, err
	}
	defer resp.Body.Close()

	return parse[ConnectionRequestList](resp)
}

func ConnectionRequestUser(ctx Context, userID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/connections/request/"+userID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func ConnectionAccept(ctx Context, requestID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/connections/accept/"+requestID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

type Message struct {
	SenderID    string `json:"senderId"`
	ReceiverID  string `json:"receiverId"`
	Content     string `json:"content"`
	MessageType string `json:"messageType"`
	// "gameInvite": {
	//   "status": "pending"
	// },
	Mentions  []string  `json:"mentions"`
	Read      bool      `json:"read"`
	ID        string    `json:"_id"`
	CreatedAt time.Time `json:"createdAt"`
	// __v       int    `json:"__v"`
	// replyTo   string    `json:"replyTo"`
}

func MakeMessage(ctx Context, conversationID, content string) (Message, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/messages/"+conversationID, []byte("{\"content\": \""+content+"\"}"))
	if err != nil {
		return Message{}, err
	}

	ctx.addContext(req)
	req.Header.Set("Content-Type", "application/json")

	resp, err := doWithBackoff(req)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close()

	return parse[Message](resp)
}
