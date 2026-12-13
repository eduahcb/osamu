// Package notify avisa interessados de que algo mudou. O aviso não leva dados:
// quem recebe consulta o banco, que é a única fonte da verdade.
package notify

import "sync"

type Broker struct {
	mu   sync.Mutex
	subs map[chan struct{}]struct{}
}

// Subscribe devolve um canal que recebe avisos e a função que encerra a inscrição.
func (b *Broker) Subscribe() (<-chan struct{}, func()) {
	// Capacidade 1: avisos acumulados viram um só, e quem publica nunca espera.
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs == nil {
		b.subs = map[chan struct{}]struct{}{}
	}
	b.subs[ch] = struct{}{}
	return ch, func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subs, ch)
	}
}

func (b *Broker) Publish() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}
