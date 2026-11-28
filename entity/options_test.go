package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/iv-one/x/entity/entitypb"
)

func TestIndexOptionRoundTrip(t *testing.T) {
	want := &entitypb.Index{
		Name:      "name",
		Namespace: 0x18B,
		Path:      "name",
		Fold:      entitypb.Index_FOLD_LOWER,
		Unique:    true,
	}
	opts := &descriptorpb.FieldOptions{}
	proto.SetExtension(opts, entitypb.E_Index, want)

	file := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("test/user.proto"),
		Package: proto.String("test"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: proto.String("User"),
			Field: []*descriptorpb.FieldDescriptorProto{{
				Name:     proto.String("name"),
				Number:   proto.Int32(1),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
				JsonName: proto.String("name"),
				Options:  opts,
			}, {
				Name:     proto.String("email"),
				Number:   proto.Int32(2),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
				JsonName: proto.String("email"),
			}},
		}},
	}

	// Through the wire, as a descriptor embedded in generated code travels.
	b, err := proto.Marshal(file)
	require.NoError(t, err)
	decoded := &descriptorpb.FileDescriptorProto{}
	require.NoError(t, proto.Unmarshal(b, decoded))

	fd, err := protodesc.NewFile(decoded, nil)
	require.NoError(t, err)
	fields := fd.Messages().ByName("User").Fields()

	got, ok := proto.GetExtension(fields.ByName("name").Options(), entitypb.E_Index).(*entitypb.Index)
	require.True(t, ok)
	assert.True(t, proto.Equal(want, got), "got %v", got)

	assert.False(t, proto.HasExtension(fields.ByName("email").Options(), entitypb.E_Index),
		"a field without the option has no index")
}
