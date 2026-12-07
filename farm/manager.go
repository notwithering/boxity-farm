package farm

import "context"

type Manager struct {
	ctx     context.Context
	Workers []*Worker
}

func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx: ctx,
	}
}

func (m *Manager) NewWorker() *Worker {
	w := NewWorker(len(m.Workers), m.ctx)
	m.Workers = append(m.Workers, w)
	go w.run()
	return w
}

func (m *Manager) Transfer(src, dst, amount int) error {
	srcWorker := m.Workers[src]
	srcUser := srcWorker.User()

	dstWorker := m.Workers[dst]
	dstUser := dstWorker.User()

	if amount > srcUser.Bux {
		amount = srcUser.Bux
	}

	trade, err := srcWorker.SendBux(dstUser.Username, amount)
	if err != nil {
		return err
	}

	if err := dstWorker.AcceptTrade(trade.ID); err != nil {
		return err
	}

	srcWorker.mu.Lock()
	srcWorker.user.Bux -= amount
	srcWorker.mu.Unlock()

	return nil
}
