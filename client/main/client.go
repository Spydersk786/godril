package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"strings"
	"sync"
)

var rightEchoCount int = 0 

func main(){
	createConnectionAndSendPayloadinParallel(10, 50)
	// createConnectionAndSendPayloadinParallel(1, 3)
}

func createConnectionAndSendPayloadinParallel(noOfConnections int, messagePerConnection int){
	var wg sync.WaitGroup
	port := ":8080"

	for i:=1;i<=noOfConnections;i++ {
		randomString := fmt.Sprintf("%d", rand.Int31())
		wg.Go(func(){
			createConnectionAndSendPayload(messagePerConnection, port, i, randomString)
		})
	}

	wg.Wait()

	log.Println(rightEchoCount)
}

func createConnectionAndSendPayload(messagePerConnection int, port string, clientNumber int, randomString string){
	conn, err := net.Dial("tcp", port); if err != nil {
		log.Fatalf("Couldn't connect to server, %v \n", err)
	}

	defer conn.Close()

	var payload string = fmt.Sprintf("Payload for client %d appended with %s", clientNumber, randomString)
	// Causing overflow in payload length
	// var payload string = strings.Repeat("1",65531)
	// payload = fmt.Sprintf("%s%s",payload,"right")
	
	payloadLength := len(payload)
	// Checking the payload length limits 
	// payloadLength = 55_000
	// payloadLength = 1_10_000

	log.Printf("payload length %d \n", payloadLength)
	
	// Check if only single Byte is sent
	// tcpPacket := make([]byte, 1)
	// tcpPacket[0] = byte(10) 
	tcpPacket := make([]byte, 2 + payloadLength)
	// Informing the server payload length lesser then it is
	// binary.BigEndian.PutUint16(tcpPacket[:2], uint16(payloadLength-1))
	binary.BigEndian.PutUint16(tcpPacket[:2], uint16(payloadLength))
	copy(tcpPacket[2:2 + payloadLength], payload)

	SendMultipleMessage(messagePerConnection, tcpPacket, uint16(payloadLength), conn, payload)
}

func SendMultipleMessage(count int, tcpPacket []byte, payloadLength uint16, conn net.Conn, payload string){
	for i:=1;i<=count;i++ {
		conn.Write(tcpPacket)
		recievedBuff := make([]byte, payloadLength)
		io.ReadFull(conn, recievedBuff)
		log.Printf("Received: %s \n", string(recievedBuff))
		if strings.Compare(payload,string(recievedBuff)) == 0 {
			rightEchoCount++
		}
	}
}