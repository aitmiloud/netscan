// Packet-level bandwidth monitor. Captures live traffic on a network
// interface using pcap and tracks bytes per IP address over a rolling
// window to compute real-time transfer rates.
package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
)

type BandwidthInfo struct {
	BytesPerSec float64
	TotalBytes  uint64
}

type ipStats struct {
	totalBytes   uint64
	snapBytes    uint64
	snapTime     time.Time
	bytesPerSec  float64
}

type BandwidthMonitor struct {
	handle *pcap.Handle
	stats  sync.Map
}

func New(ifaceName string) (*BandwidthMonitor, error) {
	handle, err := pcap.OpenLive(ifaceName, 262144, true, pcap.BlockForever)
	if err != nil {
		return nil, err
	}

	if err := handle.SetBPFFilter("ip"); err != nil {
		handle.Close()
		return nil, err
	}

	return &BandwidthMonitor{handle: handle}, nil
}

func (bm *BandwidthMonitor) Start(ctx context.Context) {
	src := gopacket.NewPacketSource(bm.handle, bm.handle.LinkType())
	src.NoCopy = true

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			packet, err := src.NextPacket()
			if err != nil {
				continue
			}

			ipLayer := packet.Layer(layers.LayerTypeIPv4)
			if ipLayer == nil {
				continue
			}
			ip, _ := ipLayer.(*layers.IPv4)
			if ip == nil {
				continue
			}

			pktLen := uint64(packet.Metadata().Length)

			bm.addBytes(ip.SrcIP.String(), pktLen)
			bm.addBytes(ip.DstIP.String(), pktLen)
		}
	}()
}

func (bm *BandwidthMonitor) addBytes(ip string, n uint64) {
	now := time.Now()

	val, loaded := bm.stats.Load(ip)
	if !loaded {
		bm.stats.Store(ip, &ipStats{
			totalBytes: n,
			snapBytes:  n,
			snapTime:   now,
		})
		return
	}

	s := val.(*ipStats)
	s.totalBytes += n
	s.snapBytes += n

	elapsed := now.Sub(s.snapTime).Seconds()
	if elapsed >= 2.0 {
		s.bytesPerSec = float64(s.snapBytes) / elapsed
		s.snapBytes = 0
		s.snapTime = now
	}
}

func (bm *BandwidthMonitor) Snapshot() map[string]BandwidthInfo {
	result := make(map[string]BandwidthInfo)
	now := time.Now()

	bm.stats.Range(func(key, val any) bool {
		ip := key.(string)
		s := val.(*ipStats)

		rate := s.bytesPerSec
		elapsed := now.Sub(s.snapTime).Seconds()
		if elapsed >= 2.0 {
			rate = float64(s.snapBytes) / elapsed
		}

		result[ip] = BandwidthInfo{
			BytesPerSec: rate,
			TotalBytes:  s.totalBytes,
		}
		return true
	})

	return result
}

func (bm *BandwidthMonitor) Stop() {
	if bm.handle != nil {
		bm.handle.Close()
	}
}
