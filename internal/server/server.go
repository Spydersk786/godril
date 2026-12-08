package server

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/Spydersk786/godril/internal/storage"
)

type server struct{
	port string
	storage *storage.Store
}

func NewServer(port string, store *storage.Store) *server{
	return &server{port: port, storage: store}
}

func (s *server) Start() error{
	fmt.Printf("Starting server on port %s \n", s.port)
	listener, err := net.Listen("tcp", s.port); if err != nil {
		return fmt.Errorf("Error while trying to start the server: %v \n", err)
	}

	for {
		conn, err := listener.Accept(); if err != nil {
			log.Printf("Error making connection to client: %v \n", err)
			continue
		}

		fmt.Printf("Listening to client: %s \n", conn.RemoteAddr())

		go s.handleConnection(conn)  // For each connection we start a goroutine to handle it
	}
}

func (s *server)handleConnection(conn net.Conn){
	defer conn.Close()
	defer log.Print("Connection closed with client")
	
	// conn.Read() implement the Reader interface as its have a 
	// Read(p []byte) (n int,err error)
	// hence it can be passed as a reader to ReadFull
	for{
		cmd := make([]byte, 1);

		_, err := io.ReadFull(conn, cmd);  if err != nil {
			if err == io.EOF {
				log.Print("No more bytes to be recieved from client")
				return
			}
			log.Printf("Error reading payload length from client %s: %v \n", conn.RemoteAddr() , err)
			return
		}

		payloadLengthBuffer := make([]byte, 4) // To store the length of payload

		_, err = io.ReadFull(conn, payloadLengthBuffer);  if err != nil {
			log.Printf("Error reading payload length from client %s: %v \n", conn.RemoteAddr() , err)
			return
		}
	
		payloadLength := binary.BigEndian.Uint32(payloadLengthBuffer)
	
		payloadBuff := make([]byte, payloadLength)
	
		_, err = io.ReadFull(conn, payloadBuff); if err != nil {
			log.Printf("Error reading payload from client: %v \n", err)
			return
		}

		var responseLength uint32 = 1
		responsePayload := []byte{1}
		if (cmd[0]==1){
			err = s.storage.Append(payloadBuff); if err != nil{
				log.Printf("Error appending payload: %v \n", err)
				return
			}
		}else{
				if(payloadLength!=4){
					log.Printf("Wrong offset length: %v \n", err)
					return
				}

				responsePayload, err = s.storage.Read(binary.BigEndian.Uint32(payloadBuff)); if err != nil{
					log.Printf("Error reading message: %v \n", err)
					return
				}

				responseLength = uint32(len(responsePayload))
		}

		responseBuff := make([]byte,4+responseLength)

		binary.BigEndian.PutUint32(responseBuff[:4], responseLength)
		copy(responseBuff[4:], responsePayload)

		_, err = conn.Write(responseBuff); if err != nil {
			log.Printf("Error echoing back payload to client")
			return
		}
	}
}