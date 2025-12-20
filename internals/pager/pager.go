package pager

import (
	"container/list"
	"fmt"
	"os"
)

const PageSize = 4096

// page here is a single block of 4KB in memory.
// the page struct holds the data and a isdirty flag which will tell us if the page has changed or not
type Page struct {
	id      int
	Data    [PageSize]byte //so this is a array of 4KB
	IsDirty bool
}

// pager is responsible for managing the actual .db file on disk and also the pages which are present in the memory(RAM)
type Pager struct {
	file     *os.File              //this is the pointer to  the actual file in the memory
	fileSize int64                 //this is the size of the file
	pageMem  map[int]*list.Element //this is a map which maps pageId to the nodes int the doubly linked list
	maxPages int                   //this is the maximum number of pages that can be present in memory at a time
	lruList  *list.List            //this is the doubly linked list which will hold the pages in the memory in the lru order

}

// the open function opens the database file and returns a pager object
// if the file does not exist it creates a new file
func Open(fileName string, maxPages int) (*Pager, error) {
	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_CREATE, 0600)
	if err != nil {
		return nil, fmt.Errorf("cannot open file %s: %w", fileName, err) //if error occurs then returning nil and the error
	}

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("cannot stat file %s: %w", fileName, err)
	}

	//soo we init the pager struct here
	pager := &Pager{
		file:     file,
		fileSize: stat.Size(),
		maxPages: maxPages, //setting the max pages
		pageMem:  make(map[int]*list.Element),
		lruList:  list.New(),
	}
	return pager, nil //return the pager object
}

// this func GetPage is responsible for getting the page from the memory if its prestn otherwise
// it will get it from the disk and return it. also it will store it in memory after fetching it form the disk.
func (p *Pager) GetPage(pageId int) (*Page, error) {

	//first we are checking if the page with the given page id is already present in the memoru
	//if yes then we will return it and also move it to the front of the lru list as it is the most recently used page now
	if element, ok := p.pageMem[pageId]; ok {
		p.lruList.MoveToFront(element)
		return element.Value.(*Page), nil
	}

	//page is not present in memory so we need to read it from the disk
	//also checking if the memory is full or not
	if p.lruList.Len() >= p.maxPages {
		if err := p.evictPage(); err != nil {
			return nil, fmt.Errorf("cannot evict page: %w", err)
		}
	}

	//init a new page object
	page := &Page{
		id:      pageId,
		IsDirty: false,
	}

	//calculate the offset in the file where this page is stored
	offset := int64(pageId * PageSize)
	_, err := p.file.ReadAt(page.Data[:], offset) //reading from the disk(the main file where all pages are presnt) into the page data
	if err != nil {
		return nil, fmt.Errorf("cannot read page %d , error: %w", pageId, err)
	}
	element := p.lruList.PushFront(page)
	p.pageMem[pageId] = element
	return page, nil
}

//this function writes data to the page which is currently in memory

func (p *Pager) WritePage(pageId int, data []byte) error {
	//checking if the data size exceeds the page size
	if len(data) > PageSize {
		return fmt.Errorf("data size exceeds page size")
	}

	//checking if the page is already present in memory
	if element, ok := p.pageMem[pageId]; ok {
		p.lruList.MoveToFront(element) //moving the page to the front of the lru list as it is the most recently used page now
		page := element.Value.(*Page)
		copy(page.Data[:], data)
		page.IsDirty = true
		return nil
	}

	//checking if the memory is full or not
	if p.lruList.Len() >= p.maxPages {
		if err := p.evictPage(); err != nil {
			return fmt.Errorf("cannot evict page: %w", err)
		}
	}

	page := &Page{
		id:      pageId,
		IsDirty: true,
	}

	copy(page.Data[:], data)
	element := p.lruList.PushFront(page)

	//updating the page in the memory map using the pageId
	p.pageMem[pageId] = element
	return nil
}

// this function flushes all the dirty pages from memory to the disk
func (p *Pager) Flush() error {

	//extra check just to be safe
	flushNeeded := false

	//looping through all the pages in memory
	for _, element := range p.pageMem {
		page := element.Value.(*Page)
		if !page.IsDirty {
			continue
		}
		offset := int64(page.id * PageSize)
		_, err := p.file.WriteAt(page.Data[:], offset)
		if err != nil {
			return fmt.Errorf("cannot write page %d to disk: %w", page.id, err)
		}
		page.IsDirty = false //marking the page as clean after flushing it to the disk
		flushNeeded = true
	}

	//syncing the file to ensure that the os immediately writes the data to the disk to avoid data loss
	//if the flushNeeded is false then there is no need to sync the file(just a small optimization)
	if flushNeeded {
		err := p.file.Sync()
		if err != nil {
			return fmt.Errorf("cannot sync file to disk,error:%w", err)
		}
	}

	return nil
}

// Close function closes the pager
//it first flushes all the dirty pages to the disk and then closes the file

func (p *Pager) Close() error {
	//flush all the dirty pages to disk
	err := p.Flush()
	if err != nil {
		return fmt.Errorf("cannot flush pages to disk: %w", err)
	}

	//close the file
	err = p.file.Close()
	if err != nil {
		return fmt.Errorf("cannot close file: %w", err)
	}

	p.pageMem = nil //clear the memory map so that the memory can be freed

	return nil
}

// helper function to evict a page from memory based on LRU
func (p *Pager) evictPage() error {
	//getting the last element form the linked list(last element is the least recently used page)
	element := p.lruList.Back()
	if element == nil {
		return fmt.Errorf("no page to evict")
	}
	page := element.Value.(*Page) //typecasting the element value to the page type

	//if the page is dirty then we need to write it back to the disk before evicting it from memory
	if page.IsDirty {
		offset := int64(page.id * PageSize)
		if _, err := p.file.WriteAt(page.Data[:], offset); err != nil {
			return fmt.Errorf("cannot write page %d to disk during eviction: %w", page.id, err)
		}
		if err := p.file.Sync(); err != nil {
			return fmt.Errorf("cannot sync file to disk during eviction: %w", err)
		}

	}

	//removing it from the list and also form the memory map
	p.lruList.Remove(element)
	delete(p.pageMem, page.id)
	return nil
}
