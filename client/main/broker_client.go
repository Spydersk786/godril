package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"sync"
)

func main(){
	payload := "message from the client"
	createConnectionAndSendPayloadinParallel(10,10,payload,[]byte{2})
}

func createConnectionAndSendPayloadinParallel(noOfConnections int, messagePerConnection int, payload string, command []byte){
	var wg sync.WaitGroup
	port := ":8080"

	for i:=1;i<=noOfConnections;i++ {
		randomString := fmt.Sprintf("%d", rand.Int31())
		wg.Go(func(){
			createConnectionAndSendPayload(messagePerConnection, port, i, randomString, payload, command)
		})
	}

	wg.Wait()
}

func createConnectionAndSendPayload(messagePerConnection int, port string, clientNumber int, randomString string, payload string, command []byte){
	conn, err := net.Dial("tcp", port); if err != nil {
		log.Fatalf("Couldn't connect to server, %v \n", err)
	}

	defer conn.Close()

	if(command[0] == 1){
		payload = fmt.Sprintf("%s %d %s",payload, clientNumber, randomString)
	}else{
		payload = "1111"
	}
	
	payloadLength := len(payload)
	
	tcpPacket := make([]byte, 1 + 4 + payloadLength)
	copy(tcpPacket[:1],command)
	binary.BigEndian.PutUint32(tcpPacket[1:5], uint32(payloadLength))
	if(command[0] == 1){
		copy(tcpPacket[5:5 + payloadLength], payload)
	}else{
		binary.BigEndian.PutUint32(tcpPacket[5:5 + payloadLength],uint32(413))
	}
	SendMultipleMessage(messagePerConnection, tcpPacket, conn)
}

func SendMultipleMessage(count int, tcpPacket []byte, conn net.Conn){
	for i:=1;i<=count;i++ {
		conn.Write(tcpPacket)
		recievedBuff := make([]byte, 4)
		io.ReadFull(conn, recievedBuff)
		messageLen := binary.BigEndian.Uint32(recievedBuff)
		message := make([]byte, messageLen)
		io.ReadFull(conn, message)
		log.Printf("Message recieved is: %s \n", message)
	}
}