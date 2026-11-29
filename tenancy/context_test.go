package tenancy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/iv-one/x/entity"
)

func TestTenantFromContext(t *testing.T) {
	_, err := TenantFromContext(context.Background())
	require.ErrorIs(t, err, ErrNoTenant)
	assert.False(t, IsTenantPresented(context.Background()))

	bad := context.WithValue(context.Background(), TenantIDKey, "not an id")
	_, err = TenantFromContext(bad)
	require.ErrorIs(t, err, ErrInvalidTenant)
	assert.False(t, IsTenantPresented(bad))

	ctx := TestContext(t, "t1")
	assert.True(t, IsTenantPresented(ctx))
	id, err := TenantFromContext(ctx)
	require.NoError(t, err)
	assert.Equal(t, TestTenant("t1"), id)
}

// TestContext's tenant is 4 bytes, as protodb requires, the same for the
// same id, apart for other ids, and never zero, whatever the id's length.
func TestTestContextTenant(t *testing.T) {
	seen := map[string]string{}
	for _, name := range []string{"", "t1", "t2", "tenant-1", "tenant-2", t.Name(),
		"TestSomething/a_very_long_subtest_name_well_past_four_bytes"} {
		id, err := TenantFromContextTyped[entity.RawID](TestContext(t, name))
		require.NoError(t, err)
		require.Len(t, id, 4, name)
		assert.NotEqual(t, entity.RawID{0, 0, 0, 0}, id, name)
		assert.Equal(t, TestTenant(name), id, "the same id, the same tenant")

		prev, dup := seen[id.Str()]
		assert.False(t, dup, "%q and %q share a tenant", name, prev)
		seen[id.Str()] = name
	}

	assert.Equal(t, entity.RawID{0, 0, 0, 1}, nonZeroTenant([4]byte{}), "zeros are tenant 1")
	assert.Equal(t, entity.RawID{1, 2, 3, 4}, nonZeroTenant([4]byte{1, 2, 3, 4}))
}

func TestTenantFromContextTyped(t *testing.T) {
	ctx := TestContext(t, "t1")

	raw, err := TenantFromContextTyped[entity.RawID](ctx)
	require.NoError(t, err)
	assert.Equal(t, TestTenant("t1"), raw)

	_, err = TenantFromContextTyped[*otherID](ctx)
	require.ErrorIs(t, err, ErrInvalidTenant, "a tenant of another type is refused")

	_, err = TenantFromContextTyped[entity.RawID](context.Background())
	require.ErrorIs(t, err, ErrNoTenant)
}

type otherID struct{ entity.RawID }
