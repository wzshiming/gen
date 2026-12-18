package parser

import (
	"testing"

	"github.com/wzshiming/gen/spec"
)

func TestRecursiveStruct(t *testing.T) {
	p := NewParser(nil)
	err := p.Import("github.com/wzshiming/gen/parser/testdata/recursive", "")
	if err != nil {
		t.Fatal(err)
	}
	api := p.API()

	node := api.Types["Node"]
	if node == nil {
		t.Fatal("type Node is not registered")
	}
	if node.Kind != spec.Struct || len(node.Fields) != 3 {
		t.Fatalf("type Node is not complete: kind %s, %d fields", node.Kind, len(node.Fields))
	}

	// Children []*Node
	children := node.Fields[1].Type
	if children.Kind != spec.Slice || children.Elem.Kind != spec.Ptr || children.Elem.Elem.Ref != "Node" {
		t.Errorf("field Node.Children should refer to Node, got %+v", children)
	}

	// Parent *Node
	parent := node.Fields[2].Type
	if parent.Kind != spec.Ptr || parent.Elem.Ref != "Node" {
		t.Errorf("field Node.Parent should refer to Node, got %+v", parent)
	}

	a := api.Types["A"]
	b := api.Types["B"]
	if a == nil || b == nil {
		t.Fatal("type A or B is not registered")
	}

	// A.B *B
	if typ := a.Fields[0].Type; typ.Kind != spec.Ptr || typ.Elem.Ref != "B" {
		t.Errorf("field A.B should refer to B, got %+v", typ)
	}

	// B.A []A
	if typ := b.Fields[0].Type; typ.Kind != spec.Slice || typ.Elem.Ref != "A" {
		t.Errorf("field B.A should refer to A, got %+v", typ)
	}
}
