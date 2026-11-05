package util

import (
	"log"
	"net/netip"
)

func MustFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func MustFatalWithReturn[T any](data T, err error) T {
	MustFatal(err)
	return data
}

func ClientNetwork(ip string) string {
	address, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	address = address.Unmap()
	if address.Is4() {
		return address.String()
	}
	return netip.PrefixFrom(address, 64).Masked().String()
}
