package monitor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"time"
)

const discoveryPrefix = "ScriptBoard-Monitor/1 "

type announcement struct {
	Nonce string `json:"nonce"`
	Name  string `json:"name"`
	Port  int    `json:"port"`
}

func advertise(config Config) (*net.UDPConn, error) {
	return advertiseOn(config, &net.UDPAddr{Port: DefaultPort})
}

func advertiseOn(config Config, address *net.UDPAddr) (*net.UDPConn, error) {
	socket, err := net.ListenUDP("udp4", address)
	if err != nil {
		return nil, err
	}
	go func() {
		buffer := make([]byte, 128)
		for {
			count, sender, err := socket.ReadFromUDP(buffer)
			if err != nil {
				return
			}
			if !sender.IP.IsPrivate() && !sender.IP.IsLoopback() {
				continue
			}
			nonce, ok := strings.CutPrefix(string(buffer[:count]), discoveryPrefix)
			if !ok || len(nonce) != 32 || !validID.MatchString(nonce) {
				continue
			}
			raw, _ := json.Marshal(announcement{Nonce: nonce, Name: config.Name, Port: config.Port})
			socket.WriteToUDP(raw, sender)
		}
	}()
	return socket, nil
}

func Discover(ctx context.Context) ([]Device, error) {
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	destinations := []net.IP{net.IPv4bcast, net.IPv4(127, 0, 0, 1)}
	for _, address := range addresses {
		network, ok := address.(*net.IPNet)
		if !ok || !network.IP.IsPrivate() || network.IP.To4() == nil || len(network.Mask) != 4 {
			continue
		}
		ones, _ := network.Mask.Size()
		if ones < 8 || ones > 30 {
			continue
		}
		broadcast := slices.Clone(network.IP.To4())
		for index := range broadcast {
			broadcast[index] |= ^network.Mask[index]
		}
		if broadcast.IsPrivate() {
			destinations = append(destinations, broadcast)
		}
	}
	return discover(ctx, destinations, DefaultPort)
}

func discover(ctx context.Context, destinations []net.IP, port int) ([]Device, error) {
	socket, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return nil, err
	}
	defer socket.Close()
	stop := context.AfterFunc(ctx, func() { socket.Close() })
	defer stop()
	socket.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	nonce := Key()[:32]
	sent := false
	for _, destination := range destinations {
		_, err = socket.WriteToUDP([]byte(discoveryPrefix+nonce), &net.UDPAddr{IP: destination, Port: port})
		sent = sent || err == nil
	}
	if !sent {
		return nil, errors.New("monitor discovery unavailable")
	}
	devices := []Device{}
	seen := make(map[string]bool)
	buffer := make([]byte, 1024)
	for len(devices) < maxShares {
		count, sender, err := socket.ReadFromUDP(buffer)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
				break
			}
			return nil, err
		}
		var reply announcement
		if sender.Port != port || !sender.IP.IsPrivate() && !sender.IP.IsLoopback() ||
			json.Unmarshal(buffer[:count], &reply) != nil || reply.Nonce != nonce || len(reply.Name) > 128 ||
			reply.Name == "" || reply.Port <= 0 || reply.Port > 65535 {
			continue
		}
		address := fmt.Sprintf("http://%s:%d/monitor", sender.IP, reply.Port)
		if !seen[address] {
			devices = append(devices, Device{ID: deviceID(address), Address: address, Name: reply.Name})
			seen[address] = true
		}
	}
	return devices, nil
}
