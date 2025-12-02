package ingest

import (
	"encoding/hex"
	"log"
	"net"
)

func StartGT06Server() {
	ln, _ := net.Listen("tcp", ":45678")
	log.Println("GT06 server running on :45678")

	for {
		conn, _ := ln.Accept()
		buf := make([]byte, 2048)
		n, _ := conn.Read(buf)
		log.Println("HEX:", hex.EncodeToString(buf[:n]))
	}
}
