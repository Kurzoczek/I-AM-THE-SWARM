package main

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
)

// Serwer DNS po TCP odpowiadający zawsze adresem 10.1.2.3 – pierwszy serwer na liście nie działa,
// rozwiązywanie ma przejść do następnego.
func TestDNSResolverFallback(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				for {
					var n uint16
					if binary.Read(c, binary.BigEndian, &n) != nil {
						return
					}
					q := make([]byte, n)
					if _, err := io.ReadFull(c, q); err != nil {
						return
					}
					end := 12
					for q[end] != 0 {
						end += int(q[end]) + 1
					}
					question := q[12 : end+5]
					qtype := binary.BigEndian.Uint16(q[end+1:])
					resp := append([]byte{q[0], q[1], 0x81, 0x80, 0, 1, 0, 0, 0, 0, 0, 0}, question...)
					if qtype == 1 { // A
						resp[7] = 1
						resp = append(resp, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 10, 1, 2, 3)
					}
					binary.Write(c, binary.BigEndian, uint16(len(resp)))
					c.Write(resp)
				}
			}(c)
		}
	}()
	dead, _ := net.Listen("tcp", "127.0.0.1:0")
	deadAddr := dead.Addr().String()
	dead.Close()
	r := dnsResolver([]string{deadAddr, ln.Addr().String()})
	ips, err := r.LookupIP(context.Background(), "ip4", "github.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 1 || ips[0].String() != "10.1.2.3" {
		t.Fatalf("zły wynik: %v", ips)
	}
}
