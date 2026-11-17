package getters

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func bar() string {
	return GetFuncNameWithCaller()
}

func foo() string {
	return bar()
}

func baz() string {
	return GetFuncName()
}

func TestGetFuncName(t *testing.T) {
	t.Parallel()

	t.Run("GetFuncNameWithCaller", func(t *testing.T) {
		t.Parallel()

		name := foo()
		require.Equal(t, name, "getters.foo->getters.bar")
	})

	t.Run("GetFuncName", func(t *testing.T) {
		t.Parallel()

		name := baz()
		require.Equal(t, name, "getters.baz")
	})
}
