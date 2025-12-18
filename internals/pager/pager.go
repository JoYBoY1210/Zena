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

// this func GetPage is responsible for getting the page from the memory if its prestn otherwise
// it will get it from the disk and return it. also it will store it in memory after fetching it form the disk.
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

//this function writes data to the page which is currently in memory

func (p *Pager) WritePage(pageId int, data []byte) error {
	//checking if the data size exceeds the page size
	if len(data) > PageSize {
		return fmt.Errorf("data size exceeds page size")
	}

	//init a new page and marking it as a dirty page as this page hs some changes in it
	page := &Page{
		IsDirty: true,
	}

	//copying ther data to the page
	copy(page.Data[:], data)

	//updating the page in the memory map using the pageId
	p.pageMem[pageId] = page
	return nil
}

// this function flushes all the dirty pages from memory to the disk
func (p *Pager) Flush() error {

	//extra check just to be safe
	flushNeeded := false

	//looping through all the pages in memory
	for pageId, page := range p.pageMem {
		//if the page is not dirty meaning there is no change in it so there is no
		//need to flush it to disk
		if !page.IsDirty {
			continue
		}
		flushNeeded = true
		//calculating the offset where this page needs to be written on the disk
		offset := int64(pageId * PageSize)

		//wrting the page data at the offset in the file
		_, err := p.file.WriteAt(page.Data[:], offset)
		if err != nil {
			return fmt.Errorf("cannot write page %d to disk,error:%w", pageId, err)
		}

		//changing the page status to not dirty as it has been flushed to disk
		page.IsDirty = false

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
