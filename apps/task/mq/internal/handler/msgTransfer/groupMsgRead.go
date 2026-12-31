package msgTransfer

import (
	"IM/apps/im/ws/ws"
	"context"
	"time"
)

// groupMsgs 和每组的待发送批次统一由 owner.mu 保护，网络调用在锁外进行。
type groupMsgRead struct {
	owner *MsgReadTransfer
	id    string
	wake  chan struct{}
	ready []*ws.Push
	batch *ws.Push
	count int
	first time.Time
}

func (m *MsgReadTransfer) enqueue(p *ws.Push) {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.groupMsgs[p.ConversationId]
	if g == nil {
		g = &groupMsgRead{owner: m, id: p.ConversationId, wake: make(chan struct{}, 1)}
		m.groupMsgs[g.id] = g
		go g.transfer()
	}
	if g.batch == nil {
		p.SendId = "" // 合并后可能有多个读者，推送给全群
		g.batch = p
		g.first = time.Now()
	} else {
		for id, record := range p.ReadRecords {
			g.batch.ReadRecords[id] = record
		}
	}
	g.count++
	if g.count >= m.limit {
		g.ready = append(g.ready, g.batch)
		g.batch, g.count = nil, 0
	}
	select {
	case g.wake <- struct{}{}:
	default:
	}
}

func (g *groupMsgRead) transfer() {
	m := g.owner
	idle := time.Now().Add(2 * m.delay)
	for {
		m.mu.Lock()
		deadline := idle
		var p *ws.Push
		switch {
		case len(g.ready) > 0:
			p = g.ready[0]
			g.ready[0] = nil
			g.ready = g.ready[1:]
		case g.batch != nil:
			deadline = g.first.Add(m.delay)
			if !time.Now().Before(deadline) {
				p = g.batch
				g.batch, g.count = nil, 0
			}
		case !time.Now().Before(idle):
			delete(m.groupMsgs, g.id)
			m.mu.Unlock()
			return
		}
		if p != nil {
			m.mu.Unlock()
			if err := m.Transfer(context.Background(), p); err != nil {
				m.Errorf("group receipt %s: %v", g.id, err)
			}
			idle = time.Now().Add(2 * m.delay)
			continue
		}
		m.mu.Unlock()
		timer := time.NewTimer(time.Until(deadline))
		select {
		case <-g.wake:
			timer.Stop()
		case <-timer.C:
		}
	}
}
