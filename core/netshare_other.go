//go:build !linux

package main

import "net"

func listenUDPShared(addr string) (net.PacketConn, error) { return net.ListenPacket("udp4", addr) }

func ensureLinger() {}
