package pgs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	descriptor "google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/apipb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/sourcecontextpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/typepb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// allWKTs lists every WellKnownType constant. It is intentionally written out
// by hand: TestWKT_LookupTableMatchesConstants fails if wktLookup and this list
// ever disagree, so adding a WKT in one place but not the other (eg, a missing
// FieldMask) is caught.
var allWKTs = []WellKnownType{
	AnyWKT,
	DurationWKT,
	EmptyWKT,
	StructWKT,
	TimestampWKT,
	ValueWKT,
	ListValueWKT,
	DoubleValueWKT,
	FloatValueWKT,
	Int64ValueWKT,
	UInt64ValueWKT,
	Int32ValueWKT,
	UInt32ValueWKT,
	BoolValueWKT,
	StringValueWKT,
	BytesValueWKT,
	FieldMaskWKT,
}

// wktMessages pairs the real protobuf-go message for each WKT with the
// constant PG* is expected to map it to. Deriving the PG* message from the real
// descriptor guarantees that the names in wktLookup match actual messages in
// the google.protobuf package.
var wktMessages = []struct {
	msg      proto.Message
	expected WellKnownType
}{
	{&anypb.Any{}, AnyWKT},
	{&durationpb.Duration{}, DurationWKT},
	{&emptypb.Empty{}, EmptyWKT},
	{&structpb.Struct{}, StructWKT},
	{&timestamppb.Timestamp{}, TimestampWKT},
	{&structpb.Value{}, ValueWKT},
	{&structpb.ListValue{}, ListValueWKT},
	{&wrapperspb.DoubleValue{}, DoubleValueWKT},
	{&wrapperspb.FloatValue{}, FloatValueWKT},
	{&wrapperspb.Int64Value{}, Int64ValueWKT},
	{&wrapperspb.UInt64Value{}, UInt64ValueWKT},
	{&wrapperspb.Int32Value{}, Int32ValueWKT},
	{&wrapperspb.UInt32Value{}, UInt32ValueWKT},
	{&wrapperspb.BoolValue{}, BoolValueWKT},
	{&wrapperspb.StringValue{}, StringValueWKT},
	{&wrapperspb.BytesValue{}, BytesValueWKT},
	{&fieldmaskpb.FieldMask{}, FieldMaskWKT},
}

// messageFromDescriptor builds a PG* message (and the file and package that
// contain it) from the real descriptor of m.
func messageFromDescriptor(m proto.Message) (*msg, *file) {
	d := m.ProtoReflect().Descriptor()
	fd := protodesc.ToFileDescriptorProto(d.ParentFile())

	pm := &msg{desc: protodesc.ToDescriptorProto(d)}
	f := &file{desc: fd}
	f.addMessage(pm)
	(&pkg{fd: fd}).addFile(f)

	return pm, f
}

func TestLookupWKT(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     Name
		expected WellKnownType
	}{
		{"Any", AnyWKT},
		{"Duration", DurationWKT},
		{"Empty", EmptyWKT},
		{"Foobar", UnknownWKT},
	}

	for _, test := range tests {
		tc := test
		t.Run(tc.name.String(), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, LookupWKT(tc.name))
		})
	}
}

func TestWellKnownType_Name(t *testing.T) {
	t.Parallel()

	wkt := WellKnownType("Foobar")
	assert.Equal(t, Name("Foobar"), wkt.Name())
}

func TestWellKnownType_Valid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		wkt      WellKnownType
		expected bool
	}{
		{AnyWKT, true},
		{Int64ValueWKT, true},
		{UnknownWKT, false},
		{WellKnownType("Foobar"), false},
	}

	for _, test := range tests {
		tc := test
		t.Run(tc.wkt.Name().String(), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, tc.wkt.Valid())
		})
	}
}

func TestWKT_AllConstants(t *testing.T) {
	t.Parallel()

	for _, w := range allWKTs {
		wkt := w
		t.Run(wkt.Name().String(), func(t *testing.T) {
			t.Parallel()

			assert.NotEqual(t, UnknownWKT, wkt)
			assert.True(t, wkt.Valid())
			assert.Equal(t, wkt, LookupWKT(wkt.Name()))
		})
	}
}

func TestWKT_LookupTableMatchesConstants(t *testing.T) {
	t.Parallel()

	// every constant is in the table (checked per-constant above) and the table
	// only contains those constants, preventing drift
	assert.Len(t, wktLookup, len(allWKTs))

	for name, wkt := range wktLookup {
		assert.Equal(t, name, wkt.Name(), "wktLookup key does not match its value")
		assert.Contains(t, allWKTs, wkt, "wktLookup has a value missing from allWKTs")
	}
}

func TestLookupWKT_NotListed(t *testing.T) {
	t.Parallel()

	// real messages from the google.protobuf package that are intentionally not
	// WKTs to PG*: they have no special code generation or JSON handling
	for _, name := range []Name{"Api", "Method", "Mixin", "SourceContext", "Type", "Field", "Enum", "EnumValue", "Option", "FileDescriptorProto"} {
		n := name
		t.Run(n.String(), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, UnknownWKT, LookupWKT(n))
		})
	}
}

func TestMsg_WellKnownType_All(t *testing.T) {
	t.Parallel()

	// guards against the table, the constants, and the real descriptors drifting
	// as every real WKT message must resolve to its constant
	assert.Len(t, wktMessages, len(allWKTs))

	for _, test := range wktMessages {
		tc := test
		d := tc.msg.ProtoReflect().Descriptor()

		t.Run(string(d.Name()), func(t *testing.T) {
			t.Parallel()

			m, f := messageFromDescriptor(tc.msg)

			assert.Equal(t, WellKnownTypePackage.String(), m.Package().ProtoName().String())
			assert.True(t, m.IsWellKnown())
			assert.Equal(t, tc.expected, m.WellKnownType())

			// the same name outside google.protobuf package is not a WKT
			f.desc.Package = proto.String("fizz.buzz")
			assert.False(t, m.IsWellKnown())
			assert.Equal(t, UnknownWKT, m.WellKnownType())
		})
	}
}

func TestMsg_WellKnownType_NotListed(t *testing.T) {
	t.Parallel()

	// google.protobuf messages that exist but are intentionally not WKTs to PG*.
	// If one is ever added, this test (and allWKTs) should be updated with it.
	tests := []proto.Message{
		&apipb.Api{},
		&apipb.Method{},
		&apipb.Mixin{},
		&sourcecontextpb.SourceContext{},
		&typepb.Type{},
		&typepb.Field{},
		&typepb.Enum{},
		&typepb.EnumValue{},
		&typepb.Option{},
		&descriptor.FileDescriptorProto{},
	}

	for _, test := range tests {
		tc := test
		d := tc.ProtoReflect().Descriptor()

		t.Run(string(d.Name()), func(t *testing.T) {
			t.Parallel()

			m, _ := messageFromDescriptor(tc)

			assert.Equal(t, WellKnownTypePackage.String(), m.Package().ProtoName().String())
			assert.False(t, m.IsWellKnown())
			assert.Equal(t, UnknownWKT, m.WellKnownType())
		})
	}
}

// TestGraph_WellKnownTypes checks WKT detection end to end, through a real
// graph built from testdata/graph/wkt: the path plugins actually use when they
// ask a field's embedded message whether it is a well-known type.
func TestGraph_WellKnownTypes(t *testing.T) {
	t.Parallel()

	ast := buildGraph(t, "wkt")

	e, ok := ast.Lookup(".graph.wkt.Wkt")
	require.True(t, ok)

	fields := map[string]Field{}
	for _, f := range e.(Message).Fields() {
		fields[f.Name().String()] = f
	}

	require.Len(t, fields, 5)
	assert.True(t, fields["masks"].Type().IsRepeated())
	assert.True(t, fields["masks_by_name"].Type().IsMap())

	// the message to ask about: the element for repeated and map fields
	embedOf := func(f Field) Message {
		if typ := f.Type(); typ.IsRepeated() || typ.IsMap() {
			return typ.Element().Embed()
		}
		return f.Type().Embed()
	}

	tests := []struct {
		field    string
		fqn      string
		expected WellKnownType
	}{
		{"mask", ".google.protobuf.FieldMask", FieldMaskWKT},
		{"masks", ".google.protobuf.FieldMask", FieldMaskWKT},
		{"masks_by_name", ".google.protobuf.FieldMask", FieldMaskWKT},
		{"updated", ".google.protobuf.Timestamp", TimestampWKT},

		// shares its simple name with the WKT but is in another package
		{"lookalike", ".graph.wkt.FieldMask", UnknownWKT},
	}

	for _, test := range tests {
		tc := test
		t.Run(tc.field, func(t *testing.T) {
			t.Parallel()

			f, ok := fields[tc.field]
			require.True(t, ok)

			m := embedOf(f)
			require.NotNil(t, m)

			assert.Equal(t, tc.fqn, m.FullyQualifiedName())
			assert.Equal(t, tc.expected, m.WellKnownType())
			assert.Equal(t, tc.expected != UnknownWKT, m.IsWellKnown())
		})
	}
}
