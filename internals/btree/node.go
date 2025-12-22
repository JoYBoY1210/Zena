package btree

import (
	"encoding/binary"
	"fmt"
)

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

// offset and size of heap top pointer
const (
	OFFSET_HEAP_TOP = 8
	SIZE_HEAP_TOP   = 2
)

// so the total header size will be 1+1+4+2+2=10 bytes
const (
	HEADER_SIZE = 10
)

// sizes of key and value length fields
const (
	KEY_SIZE_LEN = 2
	VAL_SIZE_LEN = 2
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

func (n *Node) GetCellOffset(cellIdx uint16) uint16 {
	//Header is 8bytes
	//each cell pointer is 2 bytes
	ptrOffset := HEADER_SIZE + (cellIdx * 2)

	//the cell offset is stored at the ptrOffset location
	cellOffset := binary.LittleEndian.Uint16(n.data[ptrOffset:])
	return cellOffset
}

// sets the cell offset at the ptrOffset location
func (n *Node) setCellOffset(cellIdx, offset uint16) {
	ptrOffset := HEADER_SIZE + (cellIdx * 2)
	binary.LittleEndian.PutUint16(n.data[ptrOffset:], offset)
}

func (n *Node) AddLeafCell(key, value []byte) error {
	//checking if we have the space to add the new cell
	//so we need space for the ptr(2bytes)+key size(2bytes)+key+value size(2bytes)+value
	neededSpace := 2 + KEY_SIZE_LEN + len(key) + VAL_SIZE_LEN + len(value)
	numCells := n.GetNumberCells()

	//calculating where the ptr area ends
	ptrAreaEnd := HEADER_SIZE + (numCells * 2)

	heapTop := n.GetHeapTop()
	if heapTop < ptrAreaEnd {
		return fmt.Errorf("file is corrupted as data is overlapping")
	}

	//so net freespace will be difference between the start of the Cells and end of ptr area
	freeSpace := int(heapTop) - int(ptrAreaEnd)

	//if spcae is not enough then for now we just return an error(baad mai dekhunga lol)
	if freeSpace < neededSpace {
		return fmt.Errorf("not enough space to add cell")
	}

	totalCellSize := KEY_SIZE_LEN + len(key) + VAL_SIZE_LEN + len(value)
	newCellOffset := heapTop - uint16(totalCellSize)

	cursor := newCellOffset

	//writing key size
	binary.LittleEndian.PutUint16(n.data[cursor:], uint16(len(key)))
	cursor += KEY_SIZE_LEN

	//writing key
	copy(n.data[cursor:], key)
	cursor += uint16(len(key))

	//writing value size
	binary.LittleEndian.PutUint16(n.data[cursor:], uint16(len(value)))
	cursor += VAL_SIZE_LEN

	//writing value
	copy(n.data[cursor:], value)

	//setting the cell offset in the ptr area
	n.setCellOffset(numCells, newCellOffset)
	n.SetNumberCells(numCells + 1)
	n.SetHeapTop(newCellOffset)
	return nil
}

func (n *Node) GetHeapTop() uint16 {
	offset := binary.LittleEndian.Uint16(n.data[OFFSET_HEAP_TOP:])
	if offset == 0 {
		return uint16(len(n.data))
	}
	return offset
}

func (n *Node) SetHeapTop(top uint16) {
	binary.LittleEndian.PutUint16(n.data[OFFSET_HEAP_TOP:], top)
}
