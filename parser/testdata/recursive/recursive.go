package recursive

// Node refers to itself
type Node struct {
	Name     string  `json:"name"`
	Children []*Node `json:"children,omitempty"`
	Parent   *Node   `json:"parent,omitempty"`
}

// A refers to B, which refers back to A
type A struct {
	B *B `json:"b,omitempty"`
}

// B refers back to A
type B struct {
	A []A `json:"a,omitempty"`
}

// NodeService #path:"/node/"#
type NodeService struct{}

// Get a Node #route:"GET /{id}"#
func (s *NodeService) Get(id int) (node *Node, err error) { return nil, nil }

// GetA #route:"GET /a"#
func (s *NodeService) GetA() (a *A, err error) { return nil, nil }
