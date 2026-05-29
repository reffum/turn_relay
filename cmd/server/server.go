package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"context"

	"github.com/pion/dtls/v3"
	"github.com/pion/dtls/v3/pkg/crypto/selfsign"
	"github.com/songgao/water"
	"github.com/vishvananda/netlink"
)

const (
	TunName = "tun0"
	TunIP   = "10.8.0.1/24"
	UDPPort = 40444
	MTU     = 1300 // Lowered to account for DTLS/UDP overhead
)

//TODO: make cancellable

func main() {
	fmt.Println("Starting server...")
	// 1. Initialize TUN Device
	iface := setupTunDevice(TunName, TunIP)
	defer iface.Close()

	// 2. Prepare DTLS Security
	cert, err := selfsign.GenerateSelfSigned()
	if err != nil {
		log.Fatalf("Failed to generate cert: %v", err)
	}

	// 3. Bind UDP Listener
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: UDPPort}
	listener, err := dtls.ListenWithOptions(
		"udp",
		addr,
		dtls.WithCertificates(cert),
		dtls.WithExtendedMasterSecret(dtls.RequireExtendedMasterSecret),
		dtls.WithMTU(MTU),
	)

	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	//goland:noinspection GoUnhandledErrorResult
	defer listener.Close()

	fmt.Printf("Server online. Interface: %s (%s), Listening: :%d\n", TunName, TunIP, UDPPort)

	// Catch interrupt for graceful shutdown
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-stopChan
		fmt.Println("\r- Ctrl+C pressed in Terminal")
		_ = listener.Close()
	}()

	for {
		fmt.Println("Waiting for client...")

		// This blocks the entire loop—Accepting only ONE at a time
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				fmt.Println("Connection closed. Exiting...")
				break
			}
			log.Printf("Accept error: %v", err)
			continue
		}

		fmt.Printf("Session started with: %s\n", conn.RemoteAddr())

		// Run the proxy. This blocks here until the connection drops.
		runProxy(iface, conn)

		fmt.Println("Session closed. Returning to idle.")
	}
}

func setupTunDevice(name, cidr string) *water.Interface {
	// Create TUN
	config := water.Config{DeviceType: water.TUN}
	config.Name = name
	iface, err := water.New(config)
	if err != nil {
		log.Fatalf("TUN creation error: %v", err)
	}

	// Configure Link via Netlink
	link, err := netlink.LinkByName(name)
	if err != nil {
		log.Fatalf("Link not found: %v", err)
	}

	addr, err := netlink.ParseAddr(cidr)
	if err != nil {
		log.Fatalf("Invalid IP: %v", err)
	}

	if err := netlink.AddrAdd(link, addr); err != nil {
		log.Fatalf("IP Assignment failed: %v", err)
	}

	if err := netlink.LinkSetUp(link); err != nil {
		log.Fatalf("Failed to lift link: %v", err)
	}

	return iface
}

func runProxy(tun *water.Interface, client net.Conn) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//goland:noinspection GoUnhandledErrorResult
	defer client.Close()

	errChan := make(chan error, 2)

	// Tunnel -> Client (Encapsulate)
	go func() {
		_, err := io.Copy(client, tun)
		errChan <- err
	}()

	// Client -> Tunnel (Decapsulate)
	go func() {
		_, err := io.Copy(tun, client)
		errChan <- err
	}()

	// Wait for either side to fail/disconnect
	select {
	case <-ctx.Done():
		fmt.Printf("Interrupt")
		return
	case err := <-errChan:
		if err != nil && !errors.Is(err, io.EOF) {
			log.Printf("Proxy error: %v", err)
		}
		return
	}
}
