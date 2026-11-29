// Package portmap defines the gateway port-mapping contract used by
// player-hosted servers. Native protocol providers can implement OpenProvider
// without coupling games to UPnP, NAT-PMP, or PCP wire details.
package portmap

import (
	"context"
	"errors"
	"net/netip"
	"time"
)

type Protocol uint8

const (
	UDP Protocol = iota
	TCP
)

var (
	ErrUnsupported = errors.New("portmap: unsupported on this target")
	ErrNoGateway   = errors.New("portmap: no gateway found")
	ErrRefused     = errors.New("portmap: gateway refused mapping")
	ErrDoubleNAT   = errors.New("portmap: gateway external address is private")
)

type Request struct {
	Protocol     Protocol
	InternalPort uint16
	ExternalPort uint16
	Description  string
	Lifetime     time.Duration
}

func (r Request) Validate() error {
	if r.InternalPort == 0 {
		return errors.New("portmap: internal port must be non-zero")
	}
	if r.Protocol != UDP && r.Protocol != TCP {
		return errors.New("portmap: unknown protocol")
	}
	if r.Lifetime <= 0 {
		return errors.New("portmap: lifetime must be positive")
	}
	return nil
}

type Mapping interface {
	External() netip.AddrPort
	Protocol() Protocol
	InternalPort() uint16
	Renew(context.Context) error
	Close() error
}

type Provider interface {
	Open(context.Context, Request) (Mapping, error)
}

var defaultProvider Provider = unsupportedProvider{}

func SetProvider(p Provider) {
	if p == nil {
		defaultProvider = unsupportedProvider{}
		return
	}
	defaultProvider = p
}

func Open(ctx context.Context, req Request) (Mapping, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return defaultProvider.Open(ctx, req)
}

type unsupportedProvider struct{}

func (unsupportedProvider) Open(context.Context, Request) (Mapping, error) {
	return nil, ErrUnsupported
}
