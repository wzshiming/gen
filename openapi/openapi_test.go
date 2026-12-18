package openapi

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wzshiming/gen/spec"
)

func TestRecursiveStruct(t *testing.T) {
	api := spec.NewAPI()

	// type Node struct {
	// 	Children []*Node `json:"children"`
	// 	Parent   *Node   `json:"parent"`
	// }
	api.Types["Node"] = &spec.Type{
		Ident:       "Node",
		Name:        "Node",
		Kind:        spec.Struct,
		Description: "Node refers to itself",
		Fields: []*spec.Field{
			{
				Name: "Children",
				Tag:  `json:"children"`,
				Type: &spec.Type{
					Kind: spec.Slice,
					Elem: &spec.Type{
						Kind: spec.Ptr,
						Elem: &spec.Type{Ref: "Node"},
					},
				},
			},
			{
				Name: "Parent",
				Tag:  `json:"parent"`,
				Type: &spec.Type{
					Kind: spec.Ptr,
					Elem: &spec.Type{Ref: "Node"},
				},
			},
		},
	}

	// type A struct {
	// 	B *B `json:"b"`
	// }
	api.Types["A"] = &spec.Type{
		Ident: "A",
		Name:  "A",
		Kind:  spec.Struct,
		Fields: []*spec.Field{
			{
				Name: "B",
				Tag:  `json:"b"`,
				Type: &spec.Type{
					Kind: spec.Ptr,
					Elem: &spec.Type{Ref: "B"},
				},
			},
		},
	}

	// type B struct {
	// 	A []A `json:"a"`
	// }
	api.Types["B"] = &spec.Type{
		Ident: "B",
		Name:  "B",
		Kind:  spec.Struct,
		Fields: []*spec.Field{
			{
				Name: "A",
				Tag:  `json:"a"`,
				Type: &spec.Type{
					Kind: spec.Slice,
					Elem: &spec.Type{Ref: "A"},
				},
			},
		},
	}

	api.Responses["node_body"] = &spec.Response{
		Ident:   "node_body",
		In:      "body",
		Name:    "node",
		Code:    "200",
		Content: "json",
		Type:    &spec.Type{Ref: "Node"},
	}
	api.Responses["a_body"] = &spec.Response{
		Ident:   "a_body",
		In:      "body",
		Name:    "a",
		Code:    "200",
		Content: "json",
		Type:    &spec.Type{Ref: "A"},
	}

	oa, err := NewGenOpenAPI(api).Generate()
	if err != nil {
		t.Fatal(err)
	}

	data, err := json.Marshal(oa.Components.Schemas)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]interface{}
	err = json.Unmarshal(data, &got)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]interface{}{
		"Node": map[string]interface{}{
			"type":        "object",
			"description": "Node refers to itself\n",
			"required":    []interface{}{"children", "parent"},
			"properties": map[string]interface{}{
				"children": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/Node",
					},
				},
				"parent": map[string]interface{}{
					"description": "Node refers to itself\n",
					"allOf": []interface{}{
						map[string]interface{}{
							"$ref": "#/components/schemas/Node",
						},
					},
				},
			},
		},
		"A": map[string]interface{}{
			"type":     "object",
			"required": []interface{}{"b"},
			"properties": map[string]interface{}{
				"b": map[string]interface{}{
					"allOf": []interface{}{
						map[string]interface{}{
							"$ref": "#/components/schemas/B",
						},
					},
				},
			},
		},
		"B": map[string]interface{}{
			"type":     "object",
			"required": []interface{}{"a"},
			"properties": map[string]interface{}{
				"a": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"$ref": "#/components/schemas/A",
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.MarshalIndent(got, "", "  ")
		wantJSON, _ := json.MarshalIndent(want, "", "  ")
		t.Errorf("unexpected schemas\ngot:\n%s\nwant:\n%s", gotJSON, wantJSON)
	}
}
