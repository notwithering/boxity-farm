package farm

import (
	"context"
	"fmt"
	"main/boxity"
	"sync"
	"time"
)

type Worker struct {
	ID   int
	ctx  context.Context
	user *boxity.User

	mu                sync.RWMutex
	adFarmStatus      uint8
	missionFarmStatus uint8
}

func NewWorker(id int, ctx context.Context) *Worker {
	return &Worker{
		ID:   id,
		ctx:  ctx,
		user: boxity.NewUser(ctx),
	}
}

func (w *Worker) run() {
	for {
		select {
		case <-w.ctx.Done():
			return
		case <-time.Tick(13 * time.Minute):
			if !w.user.LoggedIn() {
				continue
			}

			if err := w.User().Login(); err != nil {
				w.log(err)
			}
		}
	}
}

func (w *Worker) User() *boxity.User {
	return w.user
}

func (w *Worker) sleep(d time.Duration) bool {
	select {
	case <-w.ctx.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (w *Worker) log(a ...any) {
	fmt.Printf("[worker %d] ", w.ID)
	fmt.Println(a...)
}
