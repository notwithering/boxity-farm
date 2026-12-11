package api

import (
	"context"
	"net/http"
)

type Context struct {
	AccessToken string
	Session     string
	Context     context.Context
}

func (c *Context) addContext(req *http.Request) {
	req.Header.Set("authorization", "Bearer "+c.AccessToken)
	req.AddCookie(&http.Cookie{
		Name:  "__Host-bloxity_session",
		Value: c.Session,
	})
}
