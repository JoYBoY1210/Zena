package btree

import "encoding/binary"

//basically node is a container for the page
//its just to make it easier to link this with the b+ trees

// first byte in the node or page will tell us if this node is an internal node or a leaf node
const (
	OFFSET_TYPE   = 0
	NODE_LEAF     = 1
	NODE_INTERNAL = 2
)

// second byte will tell us if this node is the root node or not
const (
	OFFSET_ROOT = 1
)

// the next 4 bytes will tell us the parent node id
// this will help us in traversing back to the parent node from the child node
const (
	OFFSET_PARENT = 2
)

// next 2 bytes will tell us the number of cells present in the node
const (
	OFFSET_NUMBER_CELLS = 6
	SIZE_NUMBER_CELLS   = 2
)

// so the total header size will be 1+1+4+2=8 bytes
const (
	HEADER_SIZE = 8
)

// this is the node struct just a wrapper aroung the page
type Node struct {
	data []byte
}

//below are the helper functions to get and set various fields in the node

func NewNode(data []byte) *Node {
	return &Node{
		data: data,
	}
}

func (n *Node) GetNumberCells() uint16 {
	return binary.LittleEndian.Uint16(n.data[OFFSET_NUMBER_CELLS:])
}

func (n *Node) SetNumberCells(num uint16) {
	binary.LittleEndian.PutUint16(n.data[OFFSET_NUMBER_CELLS:], num)
}

func (n *Node) GetType() uint8 {
	return uint8(n.data[OFFSET_TYPE])
}

func (n *Node) SetType(t uint8) {
	n.data[OFFSET_TYPE] = byte(t)
}

func (n *Node) IsLeaf() bool {
	return n.GetType() == NODE_LEAF
}
func (n *Node) SetParent(parentId int) {
	binary.LittleEndian.PutUint32(n.data[OFFSET_PARENT:], uint32(parentId))
}

func (n *Node) GetParent() int {
	return int(binary.LittleEndian.Uint32(n.data[OFFSET_PARENT:]))
}
