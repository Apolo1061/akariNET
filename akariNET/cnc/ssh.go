package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"os"

	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

func sshpanel(addr string) error {
	config := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == USER && string(pass) == PASS {
				return nil, nil
			}
			return nil, fmt.Errorf("credenciales incorrectas")
		},
	}

	keyBytes, err := os.ReadFile("host_key")
	if err != nil {
		return fmt.Errorf("no se pudo leer host_key: %w", err)
	}
	key, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return fmt.Errorf("host_key invalida: %w", err)
	}
	config.AddHostKey(key)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("no se pudo abrir %s: %w", addr, err)
	}
	defer listener.Close()
	log.Println("Panel SSH escuchando en", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn, config)
	}
}

func handleConn(nConn net.Conn, config *ssh.ServerConfig) {
	defer nConn.Close()

	sconn, chans, reqs, err := ssh.NewServerConn(nConn, config)
	if err != nil {
		return
	}
	defer sconn.Close()
	log.Printf("Login OK: %s desde %s", sconn.User(), sconn.RemoteAddr())

	go ssh.DiscardRequests(reqs)

	for newChan := range chans {
		if newChan.ChannelType() != "session" {
			newChan.Reject(ssh.UnknownChannelType, "solo sesiones")
			continue
		}
		ch, requests, err := newChan.Accept()
		if err != nil {
			continue
		}
		go handleSession(ch, requests, sconn.User())
	}
}

func handleSession(ch ssh.Channel, reqs <-chan *ssh.Request, user string) {
	defer ch.Close()

	t := term.NewTerminal(ch, fmt.Sprintf("%s@panel> ", user))
	ready := make(chan struct{})

	go func() {
		started := false
		for req := range reqs {
			switch req.Type {
			case "pty-req":
				req.Reply(true, nil)
			case "shell":
				req.Reply(true, nil)
				if !started {
					started = true
					close(ready)
				}
			case "window-change":
				if len(req.Payload) >= 8 {
					w := binary.BigEndian.Uint32(req.Payload[0:4])
					h := binary.BigEndian.Uint32(req.Payload[4:8])
					t.SetSize(int(w), int(h))
				}
				req.Reply(true, nil)
			default:
				req.Reply(false, nil)
			}
		}
	}()

	<-ready

	adminLoop(t, user)
}
