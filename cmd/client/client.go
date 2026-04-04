package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"

	"github.com/pion/dtls/v3"
	"github.com/pion/dtls/v3/pkg/crypto/selfsign"
	"github.com/pion/turn/v2"
	"github.com/songgao/water"
	"github.com/vishvananda/netlink"
)

const UdpPort = 40444
const TunName = "tun0"
const TunIP = "10.8.0.2/24"

const TurnUsername = "turnuser"
const TurnPassword = "turnpassword"

func main() {
	iface := setupTunDevice(TunName, TunIP)

	serverAddr := os.Getenv("SERVER_ADDR")
	addressString := fmt.Sprintf("%s:%d", serverAddr, UdpPort)
	TurnServer := os.Getenv("TURN_SERVER")

	fmt.Printf("Connecting to %s\n", addressString)

	turnRelayConnection, err := createTurnConnection(TurnServer, TurnUsername, TurnPassword)
	if err != nil {
		log.Fatalf("Failed to create turn relay connection: %v", err)
	}

	dtlsConn, err := createDtlsConnection(turnRelayConnection, addressString)
	if err != nil {
		log.Fatal("Create DTLS connection error:", err)
	}

	//goland:noinspection GoUnhandledErrorResult
	defer dtlsConn.Close()

	runProxy(iface, dtlsConn)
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

func createTurnConnection(turnAddress string, username string, password string) (net.PacketConn, error) {
	// Connect to the TURN server
	//udpAddr, err := net.ResolveUDPAddr("udp", turnAddress)
	//if err != nil {
	//	return nil, fmt.Errorf("ResolveUDPAddr: %v", err)
	//}
	//
	//conn, err := net.DialUDP("udp", nil, udpAddr)
	//if err != nil {
	//	return nil, fmt.Errorf("connect to the TURN server error: %v", err)
	//}

	conn, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		return nil, fmt.Errorf("create TURN listener error: %v", err)
	}

	config := &turn.ClientConfig{
		STUNServerAddr: turnAddress,
		TURNServerAddr: turnAddress,
		Conn:           conn,
		Username:       username,
		Password:       password,
		Realm:          "internal.local",
	}

	client, err := turn.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("create new TURN client error: %v", err)
	}

	err = client.Listen()
	if err != nil {
		return nil, fmt.Errorf("create new TURN listen error: %v", err)
	}

	relayConn, err := client.Allocate()
	if err != nil {
		return nil, fmt.Errorf("TURN client allocate error: %v", err)
	}

	return relayConn, nil
}

func createDtlsConnection(relayConn net.PacketConn, addrString string) (*dtls.Conn, error) {
	// Generate a self-signed certificate
	certificate, err := selfsign.GenerateSelfSigned()
	if err != nil {
		return nil, fmt.Errorf("certificate generate failed: %w", err)
	}

	addr, err := net.ResolveUDPAddr("udp", addrString)
	if err != nil {
		return nil, fmt.Errorf("resolve udp address failed: %w", err)
	}

	dtlsConn, err := dtls.ClientWithOptions(
		relayConn,
		addr,
		dtls.WithCertificates(certificate),
		dtls.WithInsecureSkipVerify(true),
		dtls.WithExtendedMasterSecret(dtls.RequireExtendedMasterSecret),
	)

	if err != nil {
		return nil, fmt.Errorf("dtls dial failed: %w", err)
	}

	return dtlsConn, nil
}

func runProxy(tun *water.Interface, client net.Conn) {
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
	err := <-errChan
	if err != nil && !errors.Is(err, io.EOF) {
		log.Printf("Proxy error: %v", err)
	}
}
