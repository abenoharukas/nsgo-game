package gameserver

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"time"
)

// SignedReservation is a portable, signed seat claim for a room.
type SignedReservation struct {
	Reservation Reservation `json:"reservation"`
	Signature   []byte      `json:"signature"`
}

// SignReservation encodes and signs a reservation with Ed25519.
func SignReservation(res Reservation, key ed25519.PrivateKey) (SignedReservation, error) {
	if len(key) != ed25519.PrivateKeySize || res.Account == "" || res.Room == 0 || res.Expires.IsZero() {
		return SignedReservation{}, errors.New("gameserver: invalid reservation signing input")
	}
	data, err := json.Marshal(res)
	if err != nil {
		return SignedReservation{}, err
	}
	return SignedReservation{Reservation: res, Signature: ed25519.Sign(key, data)}, nil
}

// Verify checks a signed reservation's signature and expiry at now.
func (s SignedReservation) Verify(key ed25519.PublicKey, now time.Time) error {
	if len(key) != ed25519.PublicKeySize || len(s.Signature) != ed25519.SignatureSize || s.Reservation.Account == "" || s.Reservation.Room == 0 {
		return errors.New("gameserver: invalid reservation")
	}
	data, err := json.Marshal(s.Reservation)
	if err != nil || !ed25519.Verify(key, data, s.Signature) {
		return errors.New("gameserver: invalid reservation signature")
	}
	if !now.Before(s.Reservation.Expires) {
		return errors.New("gameserver: reservation expired")
	}
	return nil
}
