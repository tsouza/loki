package layout

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/grafana/loki/v3/pkg/columnar"
	"github.com/grafana/loki/v3/pkg/memory"
)

func TestDatumToMaskClearsNullValues(t *testing.T) {
	var alloc memory.Allocator

	values := memory.NewBitmap(&alloc, 3)
	values.AppendValues(true, true, true)

	validity := memory.NewBitmap(&alloc, 3)
	validity.AppendValues(true, false, true)

	mask, err := datumToMask(&alloc, columnar.NewBool(values, validity), 3)
	require.NoError(t, err)
	require.True(t, mask.Get(0))
	require.False(t, mask.Get(1))
	require.True(t, mask.Get(2))
}
