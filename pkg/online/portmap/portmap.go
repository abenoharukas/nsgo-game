package portmap

import (
	"context"
	"errors"
	"net/netip"
	"time"
)

var (
	ErrNoGateway = errors.New("portmap: no gateway")
	ErrRefused   = errors.New("portmap: mapping refused")
	ErrDoubleNAT = errors.New("portmap: external address is private")
)

type Protocol uint8

const (
	UDP Protocol = iota + 1
	TCP
)

type Request struct {
	Protocol     Protocol
	InternalPort uint16
	Description  string
	Lifetime     time.Duration
}
type Mapping struct {
	external netip.AddrPort
	close    func() error
}

func Open(ctx context.Context, r Request) (*Mapping, error) {
	if r.InternalPort == 0 {
		return nil, ErrRefused
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	return nil, ErrNoGateway
}
func (m *Mapping) External() netip.AddrPort {
	if m == nil {
		return netip.AddrPort{}
	}
	return m.external
}
func (m *Mapping) Close() error {
	if m == nil || m.close == nil {
		return nil
	}
	return m.close()
}
