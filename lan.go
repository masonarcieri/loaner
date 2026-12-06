package main

import (
	"net"
	"sort"
	"strings"
)

var skippedAdapters = []string{"vethernet", "virtualbox", "vmware", "wsl", "hyper-v", "loopback", "bluetooth", "tailscale", "zerotier", "docker"}

func lanAddrs() []net.IP {
	var found []net.IP
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || skipped(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if ip := ipnet.IP.To4(); ip != nil && ip.IsPrivate() {
				found = append(found, ip)
			}
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return rank(found[i]) < rank(found[j]) })
	return found
}

func bestLanAddr() net.IP {
	if conn, err := net.Dial("udp", "192.0.2.1:9"); err == nil {
		defer conn.Close()
		if ip := conn.LocalAddr().(*net.UDPAddr).IP.To4(); ip != nil && ip.IsPrivate() {
			return ip
		}
	}
	if addrs := lanAddrs(); len(addrs) > 0 {
		return addrs[0]
	}
	return net.IPv4(127, 0, 0, 1)
}

func skipped(name string) bool {
	name = strings.ToLower(name)
	for _, s := range skippedAdapters {
		if strings.Contains(name, s) {
			return true
		}
	}
	return false
}

func rank(ip net.IP) int {
	switch {
	case ip[0] == 192 && ip[1] == 168:
		return 0
	case ip[0] == 10:
		return 1
	default:
		return 2
	}
}
