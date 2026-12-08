package storage

import (
	"encoding/binary"
	"fmt"
	"log"
	"os"
	"sync"
)

type Store struct {
	nextOffset   uint64 // Defines offset where next message needs to be appended
	currPosition uint32 // Defines number of messages in the file currently
	file         *os.File // File which stores the messages
	indexFile 	 *os.File // File that stores the index of the corresponding message file
	dir  		 string // Location where to look for the message file and its index file
	lock 		 *sync.RWMutex
}

func NewStorage(dir string) (*Store, error){
	err := os.MkdirAll(dir, 0755); if err!=nil{
		log.Fatalf("Can't initialize storage: %v", err)
	}

	nameFormat := "000000"
	fileName := fmt.Sprintf("%s/%s.txt",dir,nameFormat)
	indexFileName := fmt.Sprintf("%s/%s.index",dir,nameFormat)

	file, err := os.OpenFile(fileName,os.O_RDWR | os.O_CREATE, 0666); if err!=nil {
		return nil, fmt.Errorf("Unable to open %s: %v", fileName ,err)
	}

	indexFile, err := os.OpenFile(indexFileName,os.O_RDWR | os.O_CREATE, 0666); if err!=nil {
		return nil, fmt.Errorf("Unable to open %s: %v", indexFileName, err)
	}

	store := &Store{
		nextOffset: 0,
		currPosition: 0,
		file: file,
		indexFile: indexFile,
		dir: dir,
		lock: &sync.RWMutex{},
	}

	err = store.recoverStore(); if err != nil {
		return nil , fmt.Errorf("Unable to recover the state of storage: %v", err)
	}

	return store, nil
}

func (s *Store) Append(payload []byte) (error){
	len := len(payload)
	payloadLenBuffer := make([]byte,4)
	binary.BigEndian.PutUint32(payloadLenBuffer,uint32(len))
	
	s.lock.Lock()
	defer s.lock.Unlock()

	offset := s.nextOffset
	
	_, err := s.file.WriteAt(payloadLenBuffer, int64(s.nextOffset)); if err != nil {
		return fmt.Errorf("Couldn't write the payload into the file: %v", err)
	}

	s.nextOffset=s.nextOffset+4
	
	_, err = s.file.WriteAt(payload, int64(s.nextOffset)); if err != nil {
		return fmt.Errorf("Couldn't write the payload into the file: %v", err)
	}
	
	s.file.Sync()

	s.nextOffset=s.nextOffset+uint64(len)
	
	indexBuffer := make([]byte,8)
	
	binary.BigEndian.PutUint64(indexBuffer, offset)
	
	s.indexFile.WriteAt(indexBuffer , int64(8*s.currPosition))
	s.indexFile.Sync()
	
	s.currPosition++
	
	return nil
}

func (s *Store) Read(pos uint32) ([]byte, error){
	s.lock.RLock()
	defer s.lock.RUnlock()

	if pos>s.currPosition{
		return []byte{}, fmt.Errorf("pos is greater than the number of messages in store \n")
	}

	indexBuffer := make([]byte, 8)

	_, err := s.indexFile.ReadAt(indexBuffer, int64(8*(pos-1))); if err != nil {
		return []byte{}, fmt.Errorf("Error reading the index of message: %v \n", err)
	}

	offset := binary.BigEndian.Uint64(indexBuffer)
	log.Printf("offset %d", offset)
	
	messageLenBuffer := make([]byte, 4)
	_, err = s.file.ReadAt(messageLenBuffer, int64(offset)); if err != nil {
		return []byte{}, fmt.Errorf("Error reading the message length: %v \n", err)
	}
	
	offset=offset+4
	
	messageLen := binary.BigEndian.Uint32(messageLenBuffer)

	message := make([]byte, messageLen)
	_, err = s.file.ReadAt(message, int64(offset)); if err != nil {
		return []byte{}, fmt.Errorf("Error reading the message: %v \n", err)
	}

	offset = offset + uint64(messageLen)

	return message, nil
}

func (s *Store) recoverStore() error{
	s.lock.Lock()
	defer s.lock.Unlock()

	info, err := s.file.Stat(); if err != nil {
		return err
	}
	
	s.nextOffset=uint64(info.Size())
	
	info, err = s.indexFile.Stat(); if err != nil {
		return err
	}

	s.currPosition=uint32(info.Size()/8)

	log.Printf("next offset: %d, curr pos: %d \n", s.nextOffset, s.currPosition)

	return nil
}

