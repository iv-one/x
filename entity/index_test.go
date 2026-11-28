package entity

import (
	"bytes"
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertEncodedOrder shuffles want, which is in natural order, sorts it by
// the encoded bytes and checks the result is want again. Equal neighbors
// must encode equally, and distinct ones must not.
func assertEncodedOrder[T any](t *testing.T, want []T, encode func(T) []byte, eq func(T, T) bool) {
	t.Helper()
	got := slices.Clone(want)
	rand.New(rand.NewPCG(1, 2)).Shuffle(len(got), func(i, j int) { got[i], got[j] = got[j], got[i] })
	slices.SortStableFunc(got, func(a, b T) int { return bytes.Compare(encode(a), encode(b)) })
	for i := range want {
		assert.True(t, eq(want[i], got[i]), "position %d: want %v, got %v", i, want[i], got[i])
	}
	for i := 1; i < len(want); i++ {
		c := bytes.Compare(encode(want[i-1]), encode(want[i]))
		if eq(want[i-1], want[i]) {
			assert.Zero(t, c, "%v and %v encode differently", want[i-1], want[i])
		} else {
			assert.Negative(t, c, "%v does not encode before %v", want[i-1], want[i])
		}
	}
}

func same[T comparable](a, b T) bool { return a == b }

func TestEncodeIndexStringOrder(t *testing.T) {
	want := []string{"", "\x01", "A", "Z", "a", "a\x01", "ab", "b", "z", "~", "é", "ö", "ǅ", "日本", "日本語", "\U0001F600"}
	require.True(t, slices.IsSorted(want))
	assertEncodedOrder(t, want, func(s string) []byte { return EncodeIndexString(s, false) }, same[string])
}

func TestEncodeIndexStringFold(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"ascii":       {"Lena", "lena"},
		"already low": {"lena", "lena"},
		"latin":       {"ÉLODIE Ørsted", "élodie ørsted"},
		"greek":       {"ΣΟΦΊΑ", "σοφία"},
		"cyrillic":    {"ИВАН", "иван"},
		"titlecase":   {"ǅ", "ǆ"},
		"no case":     {"日本 123 _-", "日本 123 _-"},
		// Simple case mapping, one rune to one rune: the dotted capital I
		// becomes a plain i, where full case mapping would keep a combining dot.
		"dotted I": {"İ", "i"},
		"empty":    {"", ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, FoldLower(tc.in))
			assert.Equal(t, []byte(tc.want), EncodeIndexString(tc.in, true))
			assert.Equal(t, []byte(tc.in), EncodeIndexString(tc.in, false), "no fold stores the value as it is")
		})
	}

	// Values that differ in case only meet in one key.
	assert.Equal(t, EncodeIndexString("Lena", true), EncodeIndexString("LENA", true))
	// And folded values sort as the lowercased strings do.
	assertEncodedOrder(t, []string{"adam", "Bob", "CAROL", "dave"},
		func(s string) []byte { return EncodeIndexString(s, true) }, same[string])
}

func TestEncodeIndexUintOrder(t *testing.T) {
	want := []uint64{0, 1, 2, 255, 256, 1 << 31, math.MaxUint32, 1 << 32, 1 << 63, math.MaxUint64 - 1, math.MaxUint64}
	require.True(t, slices.IsSorted(want))
	assertEncodedOrder(t, want, EncodeIndexUint, same[uint64])

	assert.Equal(t, []byte{0, 0, 0, 0, 0, 0, 1, 2}, EncodeIndexUint(0x102))
}

func TestEncodeIndexIntOrder(t *testing.T) {
	want := []int64{math.MinInt64, math.MinInt64 + 1, math.MinInt32, -256, -255, -2, -1, 0, 1, 2, 255, math.MaxInt32, math.MaxInt64 - 1, math.MaxInt64}
	require.True(t, slices.IsSorted(want))
	assertEncodedOrder(t, want, EncodeIndexInt, same[int64])

	assert.Equal(t, []byte{0x80, 0, 0, 0, 0, 0, 0, 0}, EncodeIndexInt(0))
	assert.Equal(t, []byte{0x7F, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF}, EncodeIndexInt(-1))
	assert.Equal(t, []byte{0, 0, 0, 0, 0, 0, 0, 0}, EncodeIndexInt(math.MinInt64))
	// An enum is its int32 number, widened.
	assert.Equal(t, EncodeIndexInt(-3), EncodeIndexInt(int64(int32(-3))))
}

type timestamp struct {
	seconds int64
	nanos   int32
}

func (a timestamp) compare(b timestamp) int {
	return cmp.Or(cmp.Compare(a.seconds, b.seconds), cmp.Compare(a.nanos, b.nanos))
}

func TestEncodeIndexTimestampOrder(t *testing.T) {
	at := func(s string) timestamp {
		tm, err := time.Parse(time.RFC3339Nano, s)
		require.NoError(t, err)
		return timestamp{tm.Unix(), int32(tm.Nanosecond())}
	}
	want := []timestamp{
		{math.MinInt64, 0},
		{math.MinInt64, 999_999_999},
		at("0001-01-01T00:00:00Z"), // the earliest valid Timestamp
		at("1900-06-01T12:00:00.5Z"),
		at("1969-12-31T23:59:59Z"),
		at("1969-12-31T23:59:59.000000001Z"),
		at("1969-12-31T23:59:59.5Z"), // seconds -1, nanos 500000000
		at("1969-12-31T23:59:59.999999999Z"),
		at("1970-01-01T00:00:00Z"),
		at("1970-01-01T00:00:00.000000001Z"),
		at("1970-01-01T00:00:00.999999999Z"),
		at("1970-01-01T00:00:01Z"),
		at("2026-11-28T10:00:00Z"),
		at("2026-11-28T10:00:00.000001Z"),
		at("2026-11-28T10:00:00.1Z"),
		at("9999-12-31T23:59:59.999999999Z"), // the latest valid Timestamp
		{math.MaxInt64, 0},
		{math.MaxInt64, 999_999_999},
	}
	require.True(t, slices.IsSortedFunc(want, timestamp.compare))
	assertEncodedOrder(t, want,
		func(ts timestamp) []byte { return EncodeIndexTimestamp(ts.seconds, ts.nanos) },
		func(a, b timestamp) bool { return a.compare(b) == 0 })

	assert.Equal(t, timestamp{-1, 500_000_000}, at("1969-12-31T23:59:59.5Z"))
	b := EncodeIndexTimestamp(-1, 500_000_000)
	require.Len(t, b, 12)
	assert.Equal(t, EncodeIndexInt(-1), b[:8], "seconds come first, as a signed integer")
	assert.Equal(t, []byte{0x1D, 0xCD, 0x65, 0x00}, b[8:], "nanos follow, big-endian")
}

func TestIndexKindString(t *testing.T) {
	assert.Equal(t, "string", IndexKindString.String())
	assert.Equal(t, "uint", IndexKindUint.String())
	assert.Equal(t, "int", IndexKindInt.String())
	assert.Equal(t, "timestamp", IndexKindTimestamp.String())
	assert.Equal(t, "unknown", IndexKind(0).String())
}

func TestSchemeIndexes(t *testing.T) {
	byName := IndexSpec{Name: "name", Namespace: 0x18B, Kind: IndexKindString, FoldLower: true}
	byMail := IndexSpec{Name: "email", Namespace: 0x18C, Kind: IndexKindString, Unique: true}
	var s IndexedScheme = Scheme{
		"user":    {Namespace: 0x8B, Tenant: true, Indexes: []IndexSpec{byName, byMail}},
		"account": {Namespace: 0x8C},
	}

	assert.Equal(t, []IndexSpec{byName, byMail}, s.Indexes("user"))
	assert.Nil(t, s.Indexes("account"), "a type without indexes")
	assert.Nil(t, s.Indexes("missing"), "an unregistered type")
}
