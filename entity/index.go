package entity

import (
	"encoding/binary"
	"strings"
)

// IndexKind is the type of an index's values, which sets how they are encoded.
type IndexKind uint8

const (
	// IndexKindString is a string field, encoded by [EncodeIndexString].
	IndexKindString IndexKind = iota + 1
	// IndexKindUint is an unsigned integer field, encoded by [EncodeIndexUint].
	IndexKindUint
	// IndexKindInt is a signed integer or enum field, encoded by
	// [EncodeIndexInt].
	IndexKindInt
	// IndexKindTimestamp is a google.protobuf.Timestamp field, encoded by
	// [EncodeIndexTimestamp].
	IndexKindTimestamp
)

// String returns the kind's name, or "unknown".
func (k IndexKind) String() string {
	switch k {
	case IndexKindString:
		return "string"
	case IndexKindUint:
		return "uint"
	case IndexKindInt:
		return "int"
	case IndexKindTimestamp:
		return "timestamp"
	default:
		return "unknown"
	}
}

// IndexSpec is one secondary index of an entity type, as declared by the
// (x.entity.index) option on one of its fields.
type IndexSpec struct {
	// Name names the index within its type.
	Name string
	// Namespace prefixes every key of the index, in place of the type's.
	Namespace uint16
	// Unique keeps one key per value.
	Unique bool
	// Kind is the type of the index's values.
	Kind IndexKind
	// FoldLower stores a string value as [FoldLower] returns it.
	FoldLower bool
}

// IndexValue is the encoded value of one index for one record.
type IndexValue struct {
	// Namespace is the index's, as in its IndexSpec.
	Namespace uint16
	// Value is the value, encoded by the Encode functions of its kind.
	Value []byte
}

// IndexedEntity is an entity with secondary indexes. protoc-gen-go-protodb
// generates IndexValues for every entity with an (x.entity.index) field;
// storage finds it by type assertion, so Entity does not change.
type IndexedEntity interface {
	// IndexValues returns the encoded value of every index the record has a
	// value for, in the order the fields are declared. An index without a
	// value (an empty string, an unset message on the path, an unset optional
	// scalar) is left out.
	IndexValues() []IndexValue
}

// IndexedScheme reports the secondary indexes of each entity type. [Scheme]
// implements it; storage finds it by type assertion, so a scheme interface
// that predates indexes does not change.
type IndexedScheme interface {
	// Indexes returns the indexes of kind, or nil when it has none.
	Indexes(kind EntityType) []IndexSpec
}

// FoldLower is the fold FOLD_LOWER applies to a string value before it is
// encoded: strings.ToLower, which maps each rune with unicode.ToLower. It is
// the simple Unicode case mapping, without locale or special casing, from the
// tables of the Unicode version Go's unicode package carries
// (unicode.Version), and it turns invalid UTF-8 into U+FFFD. The same string
// folds to the same bytes for one Unicode version.
func FoldLower(s string) string {
	return strings.ToLower(s)
}

// EncodeIndexString encodes a string value: its UTF-8 bytes, after
// [FoldLower] when foldLower is set. Bytes compare as the strings do.
func EncodeIndexString(s string, foldLower bool) []byte {
	if foldLower {
		s = FoldLower(s)
	}
	return []byte(s)
}

// EncodeIndexUint encodes an unsigned integer value as 8 bytes, big-endian.
// Bytes compare as the integers do.
func EncodeIndexUint(v uint64) []byte {
	return binary.BigEndian.AppendUint64(make([]byte, 0, 8), v)
}

// EncodeIndexInt encodes a signed integer or enum value as 8 bytes,
// big-endian, with the sign bit flipped, so that negative values come before
// zero and bytes compare as the integers do.
func EncodeIndexInt(v int64) []byte {
	return binary.BigEndian.AppendUint64(make([]byte, 0, 8), flipSign(v))
}

// EncodeIndexTimestamp encodes a google.protobuf.Timestamp value as 12 bytes:
// seconds as [EncodeIndexInt] does, then nanos as 4 bytes big-endian. Bytes
// compare as the instants do for a valid Timestamp, whose nanos are in
// [0, 999999999]; nothing is checked.
func EncodeIndexTimestamp(seconds int64, nanos int32) []byte {
	b := make([]byte, 0, 12)
	b = binary.BigEndian.AppendUint64(b, flipSign(seconds))
	return binary.BigEndian.AppendUint32(b, uint32(nanos))
}

func flipSign(v int64) uint64 {
	return uint64(v) ^ (1 << 63)
}
