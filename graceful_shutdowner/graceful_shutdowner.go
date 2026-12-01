package gracefulshutdowner

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type ClosingFunc func(context.Context) error

type Shutdowner struct {
	mtx   sync.Mutex
	vault []ClosingFunc
}

func NewShutdowner() *Shutdowner {
	return &Shutdowner{}
}

func (s *Shutdowner) Add(f ClosingFunc) {
	if f == nil {
		return
	}

	s.mtx.Lock()
	defer s.mtx.Unlock()

	s.vault = append(s.vault, f)
}

func (s *Shutdowner) Stop(ctx context.Context) error {
	s.mtx.Lock()

	copyVault := s.vault
	s.vault = nil

	s.mtx.Unlock()

	errs := []error{}

	for i := len(copyVault) - 1; i >= 0; i-- {
		if err := s.runSafe(ctx, copyVault[i]); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (m *Shutdowner) runSafe(ctx context.Context, fn ClosingFunc) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic during shutdown: %v", r)
		}
	}()

	return fn(ctx)
}
