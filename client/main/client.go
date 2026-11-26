package main

import (
	"encoding/binary"
	"log"
	"net"
)

func main(){
	conn, err := net.Dial("tcp", ":8080"); if err != nil {
		log.Fatalf("Couldn't connect to server, %v \n", err)
	}

	var payload string = "This is the actual payload"
	payloadLength := len(payload)
	// Checking the payload length limits 
	// payloadLength = 55_000
	// payloadLength = 1_10_000

	log.Printf("payload length %d \n", payloadLength)

	tcpPacket := make([]byte, 2 + payloadLength)
	binary.BigEndian.PutUint16(tcpPacket[:2], uint16(payloadLength))
	copy(tcpPacket[2:2 + payloadLength], payload)
	conn.Write(tcpPacket)
}