package pager

import (
	"fmt"
	"os"
)

const PageSize = 4096

// page here is a single block of 4KB in memory.
// the page struct holds the data and a isdirty flag which will tell us if the page has changed or not
type Page struct {
	Data    [PageSize]byte //so this is a array of 4KB
	IsDirty bool
}

// pager is responsible for managing the actual .db file on disk and also the pages which are present in the memory(RAM)
type Pager struct {
	file    *os.File      //this is the pointer to  the actual file in the memory
	pageMem map[int]*Page //this is a map which maps pageId to the pages
}

// the open function opens the database file and returns a pager object
// if the file does not exist it creates a new file
func Open(fileName string) (*Pager, error) {
	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, fmt.Errorf("cannot open file %s: %w", fileName, err) //if error occurs then returning nil and the error
	}
	//soo we init the pager struct here
	pager := &Pager{
		file:    file,
		pageMem: make(map[int]*Page),
	}
	return pager, nil //return the pager object
}


//this func GetPage is responsible for getting the page from the memory if its prestn otherwise
//it will get it from the disk and return it. also it will store it in memory after fetching it form the disk.
func (p *Pager) GetPage(pageId int) (*Page, error) {

	//first we are checking if the page with the given page id is already present in the memoru

	if page, ok := p.pageMem[pageId]; ok {
		return page, nil
	}

	//page is not present in memory so we need to read it from the disk

	//init a new page object
	page := &Page{
		IsDirty: false,
	}

	//calculate the offset in the file where this page is stored
	offset := int64(pageId * PageSize)
	_, err := p.file.ReadAt(page.Data[:], offset) //reading from the disk(the main file where all pages are presnt) into the page data
	if err != nil {
		return nil, fmt.Errorf("cannot read page %d , error: %w", pageId, err)
	}
	p.pageMem[pageId] = page //storing the page in memory map
	return page, nil
}
