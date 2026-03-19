// Vendor lookup backed by the macvendors.com API.
// Results are cached in memory and outgoing requests are serialised
// with a short delay to stay within the free-tier rate limit.
package scanner

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type VendorLookup struct {
	cache  sync.Map
	client *http.Client
	mu     sync.Mutex
}

func NewVendorLookup() *VendorLookup {
	return &VendorLookup{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (vl *VendorLookup) Lookup(mac string) string {
	mac = strings.TrimSpace(mac)
	if mac == "" {
		return "Unknown"
	}

	key := strings.ToUpper(mac)

	if cached, ok := vl.cache.Load(key); ok {
		return cached.(string)
	}

	vl.mu.Lock()

	if cached, ok := vl.cache.Load(key); ok {
		vl.mu.Unlock()
		return cached.(string)
	}

	vendor := vl.fetchVendor(mac)
	vl.cache.Store(key, vendor)

	time.Sleep(500 * time.Millisecond)
	vl.mu.Unlock()

	return vendor
}

func (vl *VendorLookup) fetchVendor(mac string) string {
	url := fmt.Sprintf("https://api.macvendors.com/%s", mac)

	resp, err := vl.client.Get(url)
	if err != nil {
		return "Unknown"
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "Unknown"
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Unknown"
	}

	vendor := strings.TrimSpace(string(body))
	if vendor == "" {
		return "Unknown"
	}
	return vendor
}
