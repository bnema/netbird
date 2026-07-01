//go:build !windows

package client

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type windowChangeCall struct {
	height int
	width  int
}

type fakeWindowChanger struct {
	calls chan windowChangeCall
}

func (f *fakeWindowChanger) WindowChange(height, width int) error {
	f.calls <- windowChangeCall{height: height, width: width}
	return nil
}

func TestSendTerminalWindowChangeSendsCurrentSize(t *testing.T) {
	session := &fakeWindowChanger{calls: make(chan windowChangeCall, 1)}
	getSize := func(fd int) (width int, height int, err error) {
		require.Equal(t, 7, fd)
		return 132, 43, nil
	}

	require.NoError(t, sendTerminalWindowChange(session, 7, getSize))
	require.Equal(t, windowChangeCall{height: 43, width: 132}, <-session.calls)
}
