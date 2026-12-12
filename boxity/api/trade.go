package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Trade struct {
	ID            string     `json:"_id"`
	Sender        User       `json:"sender"`
	Receiver      User       `json:"receiver"`
	SenderItems   []string   `json:"senderItems"`
	SenderBux     int        `json:"senderBux"`
	ReceiverItems []string   `json:"receiverItems"`
	ReceiverBux   int        `json:"receiverBux"`
	Status        string     `json:"status"`
	ExpiresAt     time.Time  `json:"expiresAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	CompletedAt   *time.Time `json:"completedAt"`
}

type TradeRequest struct {
	RecieverUsername string   `json:"receiverUsername"`
	RecieverBux      int      `json:"receiverBux"`
	RecieverItems    []string `json:"receiverItems,omitempty"`

	SenderBux   int      `json:"senderBux"`
	SenderItems []string `json:"senderItems,omitempty"`
}

func MakeTrade(ctx Context, trade TradeRequest) (Trade, error) {
	reqBody, err := json.Marshal(trade)
	if err != nil {
		return Trade{}, err
	}

	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/trade", reqBody)
	if err != nil {
		return Trade{}, err
	}

	ctx.addContext(req)
	req.Header.Set("content-type", "application/json")

	resp, err := doWithBackoff(req)
	if err != nil {
		return Trade{}, err
	}
	defer resp.Body.Close()

	return parse[Trade](resp)
}

func GetTrades(ctx Context) ([]Trade, error) {
	req, err := newRequestWithContext(ctx.Context, http.MethodGet, "/v1/trade", nil)
	if err != nil {
		return nil, err
	}

	ctx.addContext(req)

	resp, err := doWithBackoff(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := parse[struct {
		Trades []Trade `json:"trades"`
	}](resp)
	if err != nil {
		return nil, err
	}

	return data.Trades, nil
}

func RespondTrade(ctx Context, tradeId string, accept bool) (Trade, error) {
	reqBody := fmt.Sprintf("{\"accept\": %v}", accept)
	req, err := newRequestWithContext(ctx.Context, http.MethodPost, "/v1/trade/"+tradeId+"/respond", []byte(reqBody))
	if err != nil {
		return Trade{}, err
	}

	ctx.addContext(req)
	req.Header.Set("content-type", "application/json")

	resp, err := doWithBackoff(req)
	if err != nil {
		return Trade{}, err
	}
	defer resp.Body.Close()

	return parse[Trade](resp)
}
