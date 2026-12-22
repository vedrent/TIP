package service

import (
	"errors"
	"github.com/stretchr/testify/require"
	"testing"
)

type stub struct{ err error }

func (s stub) ByEmail(email string) (User, error) {
	if s.err != nil {
		return User{}, s.err
	}
	if email != "a@example.com" {
		return User{}, ErrNotFound
	}
	return User{ID: 7, Email: email}, nil
}
func TestFind(t *testing.T) {
	s := New(stub{})
	id, e := s.FindIDByEmail("a@example.com")
	require.NoError(t, e)
	require.EqualValues(t, 7, id)
	id, e = s.FindIDByEmail("missing")
	require.ErrorIs(t, e, ErrNotFound)
	require.Zero(t, id)
	fail := errors.New("offline")
	_, e = New(stub{fail}).FindIDByEmail("a@example.com")
	require.ErrorIs(t, e, fail)
}
