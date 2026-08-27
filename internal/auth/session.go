package auth

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

type AuthState int

const (
	AuthQR AuthState = iota
	AuthPassword
	AuthAuthorized
	AuthIncorrectPassword
	AuthFailed
)

func (s AuthState) String() string {
	switch s {
	case AuthQR:
		return "scan QR code"
	case AuthPassword:
		return "password required"
	case AuthAuthorized:
		return "authorized"
	case AuthIncorrectPassword:
		return "incorrect password"
	case AuthFailed:
		return "authorization failed"
	default:
		return "unknown state"
	}
}

type passwordRequest struct {
	password string
	result   chan error
}

type AuthSession struct {
	id     uuid.UUID
	mu     sync.Mutex
	Cancel context.CancelFunc
	state  AuthState
	err    error
	qr     string

	ready     chan struct{}
	readyOnce sync.Once

	done     chan struct{}
	doneOnce sync.Once

	passwordCh chan passwordRequest
}

func NewAuthSession(cancel context.CancelFunc) *AuthSession {
	id := uuid.New()
	return &AuthSession{
		id:         id,
		Cancel:     cancel,
		ready:      make(chan struct{}),
		done:       make(chan struct{}),
		passwordCh: make(chan passwordRequest, 1),
	}
}

func (s *AuthSession) Ready() <-chan struct{} {
	return s.ready
}

func (s *AuthSession) notifyReady() {
	s.readyOnce.Do(func() {
		close(s.ready)
	})
}

func (s *AuthSession) Done() <-chan struct{} {
	return s.done
}

func (s *AuthSession) notifyDone() {
	s.doneOnce.Do(func() {
		close(s.done)
	})
}

func (s *AuthSession) Fail(err error) {
	s.mu.Lock()
	s.state = AuthFailed
	s.err = err
	s.mu.Unlock()

	s.notifyReady()
	s.notifyDone()
}

func (s *AuthSession) GetID() uuid.UUID {
	return s.id
}

func (s *AuthSession) GetState() AuthState {
	return s.state
}

func (s *AuthSession) GetError() error {
	return s.err
}

func (s *AuthSession) GetQR() string {
	return s.qr
}

func (s *AuthSession) SetQR(url string) {
	s.mu.Lock()
	s.qr = url
	s.state = AuthQR
	s.mu.Unlock()

	s.notifyReady()
}

func (s *AuthSession) RequirePassword() {
	s.mu.Lock()
	s.state = AuthPassword
	s.mu.Unlock()
}

func (s *AuthSession) SubmitPassword(ctx context.Context, password string) error {
	req := passwordRequest{
		password: password,
		result:   make(chan error, 1),
	}

	select {
	case s.passwordCh <- req:
	case <-s.Done():
		return etgerr.ErrAuthSessionFinished
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-req.result:
		return err
	case <-s.Done():
		return etgerr.ErrAuthSessionFinished
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *AuthSession) WaitPassword(ctx context.Context) (passwordRequest, error) {
	select {
	case req := <-s.passwordCh:
		return req, nil
	case <-ctx.Done():
		return passwordRequest{}, ctx.Err()
	}
}

func (s *AuthSession) IncorrectPassword() {
	s.mu.Lock()
	s.state = AuthIncorrectPassword
	s.mu.Unlock()
}

func (s *AuthSession) Authorized() {
	s.mu.Lock()
	s.state = AuthAuthorized
	s.mu.Unlock()

	s.notifyReady()
	s.notifyDone()
}
