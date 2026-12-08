package api

import (
	"net/http"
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

	return parse[User](resp)
}

func FollowUser(ctx Context, userID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/follow/"+userID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	_, err = doWithBackoff(req)
	if err != nil {
		return err
	}

	return nil
}

func FriendRequestUser(ctx Context, userID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/connections/request/"+userID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	_, err = doWithBackoff(req)
	if err != nil {
		return err
	}

	return nil
}

func FriendAcceptUser(ctx Context, userID string) error {
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/social/connections/accept/"+userID, nil)
	if err != nil {
		return err
	}

	ctx.addContext(req)

	_, err = doWithBackoff(req)
	if err != nil {
		return err
	}

	return nil
}
