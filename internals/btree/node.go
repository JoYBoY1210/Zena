package btree

import (
	"bytes"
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
	//first we will find the proper position to insert the key and also check if the key already exists
	//no duplicate keys allowed right now
	index, found := n.FindKey(key)
	if found {
		return fmt.Errorf("duplicate key insertion attempted")
	}
	neededSpace := KEY_SIZE_LEN + len(key) + VAL_SIZE_LEN + len(value)
	numCells := n.GetNumberCells()
	ptrAreaEnd := HEADER_SIZE + (numCells * 2)
	heapTop := n.GetHeapTop()

	if heapTop < uint16(ptrAreaEnd) {
		return fmt.Errorf("data is corrupted heap top is less than pointer area end")
	}

	freeSpace := heapTop - uint16(ptrAreaEnd)
	if freeSpace < uint16(neededSpace) {
		return fmt.Errorf("not enough space in the node to add the new cell")
	}

	totalCellSize := KEY_SIZE_LEN + len(key) + VAL_SIZE_LEN + len(value)
	newHeapTop := heapTop - uint16(totalCellSize)

	cursor := newHeapTop

	//writing the key size
	binary.LittleEndian.PutUint16(n.data[cursor:], uint16(len(key)))
	cursor += KEY_SIZE_LEN

	//writing the key
	copy(n.data[cursor:], key)
	cursor += uint16(len(key))

	//writing the value size
	binary.LittleEndian.PutUint16(n.data[cursor:], uint16(len(value)))
	cursor += VAL_SIZE_LEN

	//writing the value
	copy(n.data[cursor:], value)

	//updating the heap top
	n.SetHeapTop(newHeapTop)

	//shifting the cell pointers to make space for the new cell pointer
	if index < numCells {
		start := HEADER_SIZE + (index * 2)
		end := HEADER_SIZE + (numCells * 2)

		data := n.data[start:end]

		shiftStart := HEADER_SIZE + ((index + 1) * 2)
		copy(n.data[shiftStart:], data)
	}

	//setting the new cell pointer
	n.setCellOffset(index, newHeapTop)

	//updating the number of cells
	n.SetNumberCells(numCells + 1)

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

// this function implements the binary search to find the key in the leaf node
func (n *Node) FindKey(key []byte) (uint16, bool) {
	numCells := n.GetNumberCells()
	low := uint16(0)
	high := numCells

	for low < high {
		mid := (low + high) / 2
		cellOffsset := n.GetCellOffset(mid)

		//reading the key size from the cell
		keySize := binary.LittleEndian.Uint16(n.data[cellOffsset:])

		//reading the key
		midKey := n.data[cellOffsset+KEY_SIZE_LEN : cellOffsset+KEY_SIZE_LEN+keySize]

		//comparing the keys
		cmp := bytes.Compare(midKey, key)
		if cmp == 0 {
			return mid, true
		} else if cmp < 0 {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low, false //if exact key is not found then return low and false where low is the correct position for the insertion of that key
}

//the 2 functions below are to get the key and value at a particular index
//these are just helper functions

func (n *Node) GetKey(idx uint16) []byte {
	if idx >= n.GetNumberCells() {
		return nil
	}
	cellOffset := n.GetCellOffset(idx)
	keySize := binary.LittleEndian.Uint16(n.data[cellOffset:])
	key := n.data[cellOffset+KEY_SIZE_LEN : cellOffset+KEY_SIZE_LEN+keySize]
	return key
}

func (n *Node) GetValue(idx uint16) []byte {
	if idx >= n.GetNumberCells() {
		return nil
	}
	offset := n.GetCellOffset(idx)
	keySize := binary.LittleEndian.Uint16(n.data[offset:])
	valueSizeOffset := offset + KEY_SIZE_LEN + keySize
	valueSize := binary.LittleEndian.Uint16(n.data[valueSizeOffset:])
	valueOffset := valueSizeOffset + VAL_SIZE_LEN
	value := n.data[valueOffset : valueOffset+valueSize]
	return value
}

func copyCells(src, dest *Node, startIdx, endIdx uint16) error {
	for i := startIdx; i < endIdx; i++ {
		key := src.GetKey(i)
		value := src.GetValue(i)

		if err := dest.AddLeafCell(key, value); err != nil {
			return err
		}
	}
	return nil
}

func (n *Node) SplitLeafNode(newKey, newValue []byte) (*Node, []byte, error) {
	leftRaw := make([]byte, 4096)
	leftNode := NewNode(leftRaw)
	leftNode.SetType(NODE_LEAF)
	leftNode.SetHeapTop(4096)

	rightRaw := make([]byte, 4096)
	rightNode := NewNode(rightRaw)
	rightNode.SetType(NODE_LEAF)
	rightNode.SetHeapTop(4096)

	numCells := n.GetNumberCells()
	splitIdx := numCells / 2

	if err := copyCells(n, leftNode, 0, splitIdx); err != nil {
		return nil, nil, err
	}
	if err := copyCells(n, rightNode, splitIdx, numCells); err != nil {
		return nil, nil, err
	}

	var splitKey []byte
	if rightNode.GetNumberCells() > 0 {
		splitKey = rightNode.GetKey(0)
	} else {
		splitKey = newKey
	}

	if bytes.Compare(newKey, splitKey) < 0 {
		if err := leftNode.AddLeafCell(newKey, newValue); err != nil {
			return nil, nil, fmt.Errorf("split failed on insertion into left node:%v", err)
		}

	} else {
		if err := rightNode.AddLeafCell(newKey, newValue); err != nil {
			return nil, nil, fmt.Errorf("split failed on insertion into right node:%v", err)
		}
		splitKey = rightNode.GetKey(0)
	}

	copy(n.data, leftNode.data)
	
	return rightNode, splitKey, nil 

}
