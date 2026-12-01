package gracefulshutdowner

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGracefulShutdowner(t *testing.T) {
	t.Parallel()

	t.Run("Simple shutdown", func(t *testing.T) {
		t.Parallel()

		sd := NewShutdowner()

		arr := []int{}
		sd.Add(func(context.Context) error {
			arr = append(arr, 1)
			return nil
		})

		sd.Add(func(context.Context) error {
			arr = append(arr, 2)
			return nil
		})

		sd.Add(func(context.Context) error {
			arr = append(arr, 3)
			return nil
		})

		ctx := context.Background()
		err := sd.Stop(ctx)

		require.Nil(t, err)
		require.Equal(t, len(arr), int(3))
		require.Equal(t, arr[0], int(3))
		require.Equal(t, arr[1], int(2))
		require.Equal(t, arr[2], int(1))

		require.NotPanics(t, func() {
			sd.Stop(ctx)
		})
	})

	t.Run("Concurent Add", func(t *testing.T) {
		t.Parallel()

		sd := NewShutdowner()

		wg := sync.WaitGroup{}

		f := func() {
			wg.Add(1)
			defer wg.Done()

			for range 10000 {
				sd.Add(func(ctx context.Context) error {
					return nil
				})
			}
		}

		require.NotPanics(t, func() {
			go f()
			go f()
			go f()

			wg.Wait()
		})

	})

}
