package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"math"
	"math/rand"
	"net"
	"strings"
	"sync"
)

type Header struct{
	version uint8
	messageType uint8
	correlationID uint32 // Big Endian
	payloadLength uint16	// Big Endian
}

var rightEchoCount int = 0 

func main(){
	// createConnectionAndSendPayloadinParallel(1, 1)
	// createConnectionAndSendPayloadinParallel(1, 3)
	// testLocalEncodeDecode()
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

	// var payload string = fmt.Sprintf("this is sample payload")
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

	log.Printf("TCP packet: %x", tcpPacket)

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

func testLocalEncodeDecode(){
	var temp int64 = -1
	fmt.Printf("%d", ^temp) 
	h := Header{
		version: math.MaxUint8,
		messageType: math.MaxUint8,
		correlationID: math.MaxUint32,
		payloadLength: math.MaxUint16,
	}
	var original_num uint64 = 0x80001213141517A1
	varBuf := make([]byte,10)
	encodeUvar(varBuf, original_num)
	num, _ := binary.Uvarint(varBuf)
	if num == original_num{
		log.Printf("Both numbers are equal: %d", original_num)
	} else {
		log.Printf("Both are different %d:%d", original_num, num)
	}
	
	binary.PutUvarint(varBuf, original_num)
	num, _ = decodeUvar(varBuf)

	if num == original_num{
		log.Printf("Both numbers are equal: %d", original_num)
	} else {
		log.Printf("Both are different %d:%d", original_num, num)
	}

	// var x int64 = -50
	var x int64 = int64(0x08001213141517A1)
	xBuf := make([]byte,10)
	encodeVar(xBuf, x)
	libx, _ := binary.Varint(xBuf)
	if x == libx{
		log.Printf("Both numbers are equal: %d", x)
	} else {
		log.Printf("Both are different %d:%d", x, libx)
	}

	binary.PutVarint(xBuf, x)
	libx = decodeVar(xBuf)
	if x == libx{
		log.Printf("Both numbers are equal: %d", x)
	} else {
		log.Printf("Both are different %d:%d", x, libx)
	}


	localPacket := Encode(h)

	for i:=0; i<=8; i++{
		original, err := Decode(localPacket[:i]); if err != nil {
			log.Printf("error : %v", err)
			continue
		}
		log.Printf("decoded to %v", original)
	}

	libraryPacket := make([]byte, 1+1+4+2)
	libraryPacket[0] = h.version
	libraryPacket[1] = h.messageType
	binary.BigEndian.PutUint32(libraryPacket[2:],h.correlationID)
	binary.BigEndian.PutUint16(libraryPacket[6:],h.payloadLength)

	if bytes.Equal(localPacket, libraryPacket) {
		log.Printf("Both are equal %x:%x", localPacket, libraryPacket)
	} else {
		log.Printf("Both are different %x:%x", localPacket, libraryPacket)
	}

	original, err := Decode(Encode(h)); if err != nil {
		log.Printf("error : %v", err)
	}

	log.Printf("decoded to %v", original)
}

func Encode(h Header) ([]byte) {
	packet := make([]byte, 1+1+4+2)
	packet[0] = byte(h.version)
	packet[1] = byte(h.messageType)
	packet[2] = byte(h.correlationID>>24)
	packet[3] = byte((h.correlationID>>16)&(0xFF))
	packet[4] = byte((h.correlationID>>8)&(0xFF))
	packet[5] = byte(h.correlationID&(0xFF))
	packet[6] = byte((h.payloadLength>>8)&(0xFF))
	packet[7] = byte(h.payloadLength&(0xFF))
	// log.Printf("Raw Packet: %x", packet)
	return packet
}

func Decode(packet []byte) (Header, error) {
	if(len(packet)<1+1+4+2){
		return Header{} , fmt.Errorf("length of packet is not correct: %d", len(packet))
	}

	version := uint8(packet[0])
	messageType := uint8(packet[1])
	var correlationID uint32 = uint32(packet[2])
	for i:=3; i<=5; i++ {
		correlationID = (correlationID<<8) | uint32(packet[i])
	}

	payloadLength := uint16(packet[6])<<8 | uint16(packet[7])

	return Header{
		version: version,
		messageType: messageType,
		correlationID: correlationID,
		payloadLength: payloadLength,
	}, nil
}

func encodeUvar(buff []byte, x uint64) int {
	i := 0
	for x >= 0x80 {
		buff[i] = byte(x) | 0x80
		x >>= 7
		i++
	}

	buff[i] = byte(x)
	return i + 1
}

func decodeUvar(buff []byte) (uint64, int) {
	var x uint64
	var shifts uint = 0
	for i, b := range(buff){
		if i == 10 {
			return 0, -(i + 1)
		}

		if b < 0x80 {
			if i == 9 && b > 1 {
				return 0, -(i + 1)
			}

			return x | uint64(b)<<shifts , i + 1
		}

		x = x | uint64(b&0x7f)<<shifts

		// log.Printf("%x", x)

		shifts+=7

	}

	return 0, 0
}

func encodeVar(buff []byte, x int64) int {
	ux := uint64(x) << 1 // Store 2*x if +ve which discards the -ve bit in case of -ve's
	if x<0 {
		// NOT operator makes leading 1's as 0 so it can be compressed and makes the shifted bit above 1 so
		// +ve are 2x hence even while -ve will always be odd
		ux= ^ux 
	}

	return encodeUvar(buff, ux)
}

func decodeVar(buff []byte) int64{
	ux, _ := decodeUvar(buff)
	var x int64 = int64(ux >> 1)

	if ux & 1 == 1{
		return ^x
	}
	return x
}
