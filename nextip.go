package nextip

import (
	"bytes"
	"errors"
	"fmt"
	"net"
)

var ErrOutOfSubnet = errors.New("next IP is out of subnet")

func NextIPs(cidr string, count int) ([]net.IP, error) {
	return NextIPsWithStep(cidr, count, 1)
}

func NextIPsWithStep(cidr string, count int, step int) ([]net.IP, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be greater than 0")
	}
	if step <= 0 {
		return nil, fmt.Errorf("step must be greater than 0")
	}

	ip, subnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("%w (use an address with a prefix, such as 192.0.2.12/24)", err)
	}

	current := cloneIP(ip)
	result := make([]net.IP, 0, count)

	for range count {
		current = incrementIP(current, step)
		// An IPv6 /0 contains every address, including a wrapped result.
		if !subnet.Contains(current) || bytes.Compare(current, ip) <= 0 {
			return nil, fmt.Errorf("%w %s", ErrOutOfSubnet, subnet)
		}
		result = append(result, cloneIP(current))
	}

	return result, nil
}

func incrementIP(ip net.IP, step int) net.IP {
	next := cloneIP(ip)
	for range step {
		for i := len(next) - 1; i >= 0; i-- {
			next[i]++
			if next[i] != 0 {
				break
			}
		}
	}
	return next
}

func cloneIP(ip net.IP) net.IP {
	cloned := make(net.IP, len(ip))
	copy(cloned, ip)
	return cloned
}
