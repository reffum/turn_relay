package main

//
// Check that the given TURN is avialable
//

import (
	"fmt"
	"log"
	"net"

	"github.com/pion/turn/v2"
)

const TurnServer = "155.212.197.11:19302"
const TurnUsername = "1775619133:590526191373"
const TurnPassword = "CHOetIaNGAvwY4nF5Zny7bI8AQQ="

func createTurnConnection(turnAddress string, username string, password string) (net.PacketConn, error) {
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

func main() {
	_, err := createTurnConnection(TurnServer, TurnUsername, TurnPassword)
	if err != nil {
		log.Fatalf("Failed to create turn relay connection: %v", err)
	}

	fmt.Printf("Connecting to turn relay connection successful\n")
}
