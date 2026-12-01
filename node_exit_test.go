package pgs

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"
	descriptor "google.golang.org/protobuf/types/descriptorpb"
)

// exitRecorder is a Visitor that also implements every Exiter interface and
// records the order of the calls it receives.
type exitRecorder struct {
	Visitor

	label string
	log   *[]string

	// next, if set, is returned from VisitMessage instead of the recorder itself
	next Visitor
	// pruneMessage makes VisitMessage return a nil Visitor
	pruneMessage bool
	// fieldErr, if set, is returned from VisitField
	fieldErr error
	// exitErr, if set, is returned from ExitMessage
	exitErr error
}

func newExitRecorder(label string, log *[]string) *exitRecorder {
	r := &exitRecorder{label: label, log: log}
	r.Visitor = PassThroughVisitor(r)
	return r
}

func (r *exitRecorder) rec(s string) { *r.log = append(*r.log, r.label+": "+s) }

func (r *exitRecorder) VisitPackage(Package) (Visitor, error) {
	r.rec("visit package")
	return r, nil
}

func (r *exitRecorder) VisitFile(File) (Visitor, error) {
	r.rec("visit file")
	return r, nil
}

func (r *exitRecorder) VisitEnumValue(EnumValue) (Visitor, error) {
	r.rec("visit enum value")
	return r, nil
}

func (r *exitRecorder) VisitMethod(m Method) (Visitor, error) {
	r.rec("visit method " + m.Name().String())
	return r, nil
}

func (r *exitRecorder) VisitEnum(e Enum) (Visitor, error) {
	r.rec("visit enum " + e.Name().String())
	return r, nil
}

func (r *exitRecorder) VisitService(s Service) (Visitor, error) {
	r.rec("visit service " + s.Name().String())
	return r, nil
}

func (r *exitRecorder) VisitField(Field) (Visitor, error) {
	r.rec("visit field")
	return r, r.fieldErr
}

func (r *exitRecorder) VisitMessage(m Message) (Visitor, error) {
	r.rec("visit message " + m.Name().String())
	switch {
	case r.pruneMessage:
		return nil, nil
	case r.next != nil:
		return r.next, nil
	}
	return r, nil
}

func (r *exitRecorder) ExitPackage(Package) error {
	r.rec("exit package")
	return nil
}

func (r *exitRecorder) ExitFile(File) error {
	r.rec("exit file")
	return nil
}

func (r *exitRecorder) ExitEnum(e Enum) error {
	r.rec("exit enum " + e.Name().String())
	return nil
}

func (r *exitRecorder) ExitService(s Service) error {
	r.rec("exit service " + s.Name().String())
	return nil
}

func (r *exitRecorder) ExitMessage(m Message) error {
	r.rec("exit message " + m.Name().String())
	return r.exitErr
}

var (
	_ PackageExiter = (*exitRecorder)(nil)
	_ FileExiter    = (*exitRecorder)(nil)
	_ MessageExiter = (*exitRecorder)(nil)
	_ EnumExiter    = (*exitRecorder)(nil)
	_ ServiceExiter = (*exitRecorder)(nil)
)

func namedMsg(name string) *msg {
	return &msg{desc: &descriptor.DescriptorProto{Name: proto.String(name)}}
}

func TestExit_Order(t *testing.T) {
	t.Parallel()

	// package
	// └── file
	//     ├── enum E
	//     │   └── value
	//     ├── message Outer
	//     │   └── message Inner
	//     └── service S
	//         └── method M

	e := &enum{desc: &descriptor.EnumDescriptorProto{Name: proto.String("E")}}
	e.addValue(&enumVal{})

	outer := namedMsg("Outer")
	outer.addMessage(namedMsg("Inner"))

	s := &service{desc: &descriptor.ServiceDescriptorProto{Name: proto.String("S")}}
	s.addMethod(&method{desc: &descriptor.MethodDescriptorProto{Name: proto.String("M")}})

	f := &file{}
	f.addEnum(e)
	f.addMessage(outer)
	f.addService(s)

	p := &pkg{}
	p.addFile(f)

	var log []string
	assert.NoError(t, Walk(newExitRecorder("v", &log), p))

	// note: enum value and method are not container types without an exit
	assert.Equal(t, []string{
		"v: visit package",
		"v: visit file",
		"v: visit enum E",
		"v: visit enum value",
		"v: exit enum E",
		"v: visit message Outer",
		"v: visit message Inner",
		"v: exit message Inner",
		"v: exit message Outer",
		"v: visit service S",
		"v: visit method M",
		"v: exit service S",
		"v: exit file",
		"v: exit package",
	}, log)
}

func TestExit_CalledOnDescentVisitor(t *testing.T) {
	t.Parallel()

	var log []string
	parent := newExitRecorder("parent", &log)
	child := newExitRecorder("child", &log)
	parent.next = child

	m := namedMsg("M")
	m.addField(&field{})

	assert.NoError(t, m.accept(parent))

	// ExitMessage goes to the visitor returned by VisitMessage (the one used to
	// descend into the children), not the one that was originally passed in.
	assert.Equal(t, []string{
		"parent: visit message M",
		"child: visit field",
		"child: exit message M",
	}, log)
}

func TestExit_SkippedWhenChildrenSkipped(t *testing.T) {
	t.Parallel()

	var log []string
	v := newExitRecorder("v", &log)
	v.pruneMessage = true

	m := namedMsg("M")
	m.addField(&field{})

	assert.NoError(t, m.accept(v))
	assert.Equal(t, []string{"v: visit message M"}, log)
}

func TestExit_SkippedOnChildError(t *testing.T) {
	t.Parallel()

	var log []string
	v := newExitRecorder("v", &log)
	v.fieldErr = errors.New("TestExit_SkippedOnChildError")

	m := namedMsg("M")
	m.addField(&field{})

	assert.Equal(t, v.fieldErr, m.accept(v))
	assert.Equal(t, []string{"v: visit message M", "v: visit field"}, log)
}

func TestExit_ErrorPropagates(t *testing.T) {
	t.Parallel()

	var log []string
	v := newExitRecorder("v", &log)
	v.exitErr = errors.New("TestExit_ErrorPropagates")

	f := &file{}
	f.addMessage(namedMsg("M"))
	p := &pkg{}
	p.addFile(f)

	// the error halts the walk, so the enclosing exits never run
	assert.Equal(t, v.exitErr, Walk(v, p))
	assert.Equal(t, []string{
		"v: visit package",
		"v: visit file",
		"v: visit message M",
		"v: exit message M",
	}, log)
}

// Visitors that predate the Exiter interfaces must keep working unchanged.
func TestExit_OptionalForExistingVisitors(t *testing.T) {
	t.Parallel()

	m := namedMsg("M")
	m.addField(&field{})
	f := &file{}
	f.addMessage(m)
	p := &pkg{}
	p.addFile(f)

	_, isExiter := PassThroughVisitor(NilVisitor()).(MessageExiter)
	assert.False(t, isExiter)

	assert.NoError(t, Walk(PassThroughVisitor(PassThroughVisitor(nil)), p))
}
