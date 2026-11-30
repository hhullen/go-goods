package logger

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type testReader struct {
	data string
}

func (r *testReader) Write(p []byte) (n int, err error) {
	r.data = r.data + string(p)
	return len(p), nil
}

func TestNewLogger(t *testing.T) {
	t.Parallel()

	t.Run("create object", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")
		require.NotNil(t, l)
	})
}

func TestInfoKV(t *testing.T) {
	t.Parallel()

	t.Run("InfoKV no args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.InfoKV("T1")

		require.Contains(t, r.data, "T1")
	})

	t.Run("InfoKV with args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.InfoKV("T1", "T2", "T3")

		require.Contains(t, r.data, "T1")
		require.Contains(t, r.data, fmt.Sprintf("\"%s\":\"%s\"", LevelLabel, infoTag))
		require.Contains(t, r.data, `"T2":"T3"`)
	})
}

func TestWarnKV(t *testing.T) {
	t.Parallel()

	t.Run("WarnKV no args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.WarnKV("T1")

		require.Contains(t, r.data, "T1")
	})

	t.Run("WarnKV with args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.WarnKV("T1", "T2", "T3")

		require.Contains(t, r.data, "T1")
		require.Contains(t, r.data, fmt.Sprintf("\"%s\":\"%s\"", LevelLabel, warnTag))
		require.Contains(t, r.data, `"T2":"T3"`)
	})
}

func TestErrorKV(t *testing.T) {
	t.Parallel()

	t.Run("ErrorKV no args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.ErrorKV("T1")

		require.Contains(t, r.data, "T1")
	})

	t.Run("ErrorKV with args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.ErrorKV("T1", "T2", "T3")

		require.Contains(t, r.data, "T1")
		require.Contains(t, r.data, fmt.Sprintf("\"%s\":\"%s\"", LevelLabel, errorTag))
		require.Contains(t, r.data, `"T2":"T3"`)
	})
}

func TestFatalKV(t *testing.T) {
	t.Parallel()

	t.Run("FatalKV no args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.FatalKV("T1")

		require.Contains(t, r.data, "T1")
	})

	t.Run("FatalKV with args", func(t *testing.T) {
		r := &testReader{}
		l := NewLogger(r, "TEST")

		l.FatalKV("T1", "T2", "T3")

		require.Contains(t, r.data, "T1")
		require.Contains(t, r.data, fmt.Sprintf("\"%s\":\"%s\"", LevelLabel, fatalTag))
		require.Contains(t, r.data, `"T2":"T3"`)
	})
}
