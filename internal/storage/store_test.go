package storage

import (
	"log"
	"testing"
)

func TestAppend(t *testing.T) {
	store, _ := NewStorage("./dir")
	payload := "this is the payload"
	store.Append([]byte(payload))
}

func TestRead(t *testing.T) {
	store, _ := NewStorage("../../dir")
	payload := "message from the client 1 1164032899"
	store.Append([]byte(payload))
	read, err := store.Read(1); if err != nil {
		t.Errorf("%v", err)
	}

	log.Printf("%s,%s", payload, string(read))
	if payload != string(read){
		t.Errorf("Appended string is not equal to the read string")
	}
}