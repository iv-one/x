package tenancy

import (
	"context"
	"crypto/sha256"
	"errors"

	"github.com/iv-one/x/entity"
	"github.com/iv-one/x/errorsx"
	"github.com/iv-one/x/errorsx/raise"
)

var (
	// ErrNoTenant is an error that occurs when no tenant information is available in the provided context.
	ErrNoTenant = errorsx.ErrUnauthorized.WithReason("No tenant information available in the provided context. Please ensure the context is initialized with tenant data.")

	// ErrInvalidTenant is an error that occurs when the tenant information is invalid.
	ErrInvalidTenant = errors.New("invalid tenant format")
)

type tenantIDKeyType string

// TenantIDKey is the key for the tenant ID in the context.
const TenantIDKey tenantIDKeyType = "tenant"

// ContextWithTenant clone a new context with tenant information.
func ContextWithTenant(ctx context.Context, id entity.ID) context.Context {
	return context.WithValue(ctx, TenantIDKey, id)
}

// TenantFromContext gets the tenant ID from the context.
func TenantFromContext(ctx context.Context) (entity.ID, error) {
	tenantValue := ctx.Value(TenantIDKey)
	if tenantValue == nil {
		return nil, raise.Error(ErrNoTenant)
	}
	if res, ok := tenantValue.(entity.ID); ok {
		return res, nil
	}
	return nil, raise.Error(ErrInvalidTenant)
}

// TenantFromContextTyped gets the tenant ID from the context.
func TenantFromContextTyped[T entity.ID](ctx context.Context) (T, error) {
	var v T
	tenantID, err := TenantFromContext(ctx)
	if err != nil {
		return v, err
	}
	if res, ok := tenantID.(T); ok {
		return res, nil
	}
	return v, raise.Error(ErrInvalidTenant)
}

// IsTenantPresented checks if the tenant ID is presented in the context.
func IsTenantPresented(ctx context.Context) bool {
	_, err := TenantFromContext(ctx)
	return err == nil
}

// TestContext returns the test's context carrying a tenant derived from id,
// such as t.Name(): the first 4 bytes of id's SHA-256, as an [entity.RawID].
// A protodb tenant is 4 bytes, and protodb refuses one of another length, so
// the tenant is not id itself. The same id gives the same tenant, and two ids
// share one only by a hash collision, about 1 in 2^32 for a pair. The tenant
// is never all zeros, which is protodb's space for types without tenants and
// its own records: a hash of zeros becomes 0x00000001.
func TestContext(t interface{ Context() context.Context }, id string) context.Context {
	return ContextWithTenant(t.Context(), TestTenant(id))
}

// TestTenant is the tenant TestContext puts in its context for id.
func TestTenant(id string) entity.RawID {
	sum := sha256.Sum256([]byte(id))
	return nonZeroTenant([4]byte(sum[:4]))
}

// nonZeroTenant returns b as a tenant, with 0x00000001 in place of zeros.
func nonZeroTenant(b [4]byte) entity.RawID {
	if b == [4]byte{} {
		b[3] = 1
	}
	return entity.RawID(b[:])
}
