package network

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
)

type IPAM struct {
	subnet    net.IPNet
	allocated map[string]bool
	mu        sync.Mutex
}

func NewIPAM(subnet string) (*IPAM, error) {
	_, ipNet, err := net.ParseCIDR(subnet)
	if err != nil {
		return nil, fmt.Errorf("parsing CIDR %q: %w", subnet, err)
	}

	return &IPAM{
		subnet:    *ipNet,
		allocated: make(map[string]bool),
	}, nil
}

func (m *IPAM) Allocate() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	ip := make(net.IP, len(m.subnet.IP))
	copy(ip, m.subnet.IP)

	// Start from .1 (skip network address .0)
	start := ipToUint32(ip) + 1
	broadcast := broadcastAddr(m.subnet)
	end := ipToUint32(broadcast)

	for addr := start; addr < end; addr++ {
		candidate := uint32ToIP(addr)
		candidateStr := candidate.String()

		if !m.allocated[candidateStr] {
			m.allocated[candidateStr] = true
			return candidateStr, nil
		}
	}

	return "", fmt.Errorf("no available IPs in subnet %s", m.subnet.String())
}

func (m *IPAM) Release(ip string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.allocated, ip)
}

func (m *IPAM) IsAllocated(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.allocated[ip]
}

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return binary.BigEndian.Uint32(ip)
}

func uint32ToIP(n uint32) net.IP {
	ip := make(net.IP, 4)
	binary.BigEndian.PutUint32(ip, n)
	return ip
}

func broadcastAddr(subnet net.IPNet) net.IP {
	ip := subnet.IP.To4()
	mask := subnet.Mask

	broadcast := make(net.IP, 4)
	for i := range ip {
		broadcast[i] = ip[i] | ^mask[i]
	}
	return broadcast
}
