// Wake-on-LAN. Sends a magic packet (6x 0xFF + 16x MAC) via UDP
// broadcast to port 9 to wake a sleeping device on the network.
package scanner

import (
	"encoding/hex"
	"fmt"
	"net"
	"strings"
)

func SendWOL(macAddr string) error {
	mac, err := parseMACAddr(macAddr)
	if err != nil {
		return fmt.Errorf("invalid MAC %q: %w", macAddr, err)
	}

	// Magic packet: 6 bytes of 0xFF followed by the MAC repeated 16 times
	var packet [102]byte
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(packet[6+i*6:], mac)
	}

	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{
		IP:   net.IPv4bcast,
		Port: 9,
	})
	if err != nil {
		return fmt.Errorf("dial broadcast: %w", err)
	}
	defer conn.Close()

	_, err = conn.Write(packet[:])
	if err != nil {
		return fmt.Errorf("send magic packet: %w", err)
	}

	return nil
}

func parseMACAddr(s string) ([]byte, error) {
	s = strings.ReplaceAll(s, ":", "")
	s = strings.ReplaceAll(s, "-", "")
	if len(s) != 12 {
		return nil, fmt.Errorf("expected 12 hex chars, got %d", len(s))
	}
	return hex.DecodeString(s)
}
