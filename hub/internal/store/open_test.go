package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/rayakame/plsremind/hub/internal/store"
	"github.com/rayakame/plsremind/hub/internal/testkit"
)

func TestThePoolHasRoomBeyondTheGatewaysListener(t *testing.T) {
	url := testkit.New(t).DatabaseURL()
	pool, err := store.Open(context.Background(), url, "")
	require.NoError(t, err)
	defer pool.Close()
	require.EqualValues(t, 20, pool.Config().MaxConns)

	pool, err = store.Open(context.Background(), url+"&pool_max_conns=7", "")
	require.NoError(t, err)
	defer pool.Close()
	require.EqualValues(t, 7, pool.Config().MaxConns)
}
