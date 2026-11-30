package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"
)

func main(){
	fmt.Printf("Starting server on port 8080 \n")
	listener, err := net.Listen("tcp", ":8080"); if err != nil {
		log.Fatalf("Error while trying to start the server: %v \n", err)
	}

	for {
		conn, err := listener.Accept(); if err != nil {
			log.Printf("Error making connection to client: %v \n", err)
			continue
		}

		fmt.Printf("Listening to client: %s \n", conn.RemoteAddr())

		go handleConnection(conn)  // For each connection we start a goroutine to handle it
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()
	defer log.Print("Connection closed with client")

	payloadLengthBuffer := make([]byte, 2) // To store the length of payload
	
	// conn.Read() implement the Reader interface as its have a 
	// Read(p []byte) (n int,err error)
	// hence it can be passed as a reader to ReadFull
	for{
		_, err := io.ReadFull(conn, payloadLengthBuffer);  if err != nil {
			if err == io.EOF {
				log.Print("No more bytes to be recieved from client")
				return
			}
			log.Printf("Error reading payload length from client %s: %v \n", conn.RemoteAddr() , err)
			return
		}

		log.Printf("Payload length buffer: %x", payloadLengthBuffer)

	
		payloadLength := binary.BigEndian.Uint16(payloadLengthBuffer)
	
		log.Printf("Payload length: %d", payloadLength)
	
		payloadBuff := make([]byte, payloadLength)
	
		_, err = io.ReadFull(conn, payloadBuff); if err != nil {
			log.Printf("Error reading payload from client: %v \n", err)
			return
		}
	
		log.Printf("Payload is: %s \n", string(payloadBuff))

		log.Printf("Payload buffer: %x", payloadBuff)

		log.Printf("Echoing the payload back to client \n")

		_, err = conn.Write(payloadBuff); if err != nil {
			log.Printf("Error echoing back payload to client")
			return
		}
	}
}