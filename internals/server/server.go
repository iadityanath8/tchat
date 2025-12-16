package server

import (
	"log"
	"net"
	"tchat/internals/protocol"
	"time"
)

// Server represents the TCP chat server
type Server struct {
	lns      net.Listener
	clients  map[string]*Client
	banned   map[string]time.Time
	Messages chan Message
}

func NewChatServer(port string) *Server {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("cannot listen to the port %s", port)
	}
	return &Server{
		lns:      ln,
		clients:  make(map[string]*Client),
		banned:   make(map[string]time.Time),
		Messages: make(chan Message),
	}
}

func (srv *Server) handleServerMessages() {
	for {
		log.Println("running")
		msg := <-srv.Messages

		switch msg.Type {
		case CLIENT_CONNECTED:
			b := msg.conn.CheckBan(srv.banned)
			if b {
				continue
			}
			srv.clients[msg.conn.Name()] = msg.conn
			log.Printf("client %s connected\n", msg.conn.Name())

		case CLIENT_DISCONNECTED:
			log.Printf("client %s disconnected\n", msg.conn.Name())
			delete(srv.clients, msg.conn.Name())

		case TEXT_MESSAGE:
			author := msg.conn
			now := time.Now()

			if author.LastMessage.IsZero() {
				author.LastMessage = now
			}

			for _, client := range srv.clients {
				if author.Name() == client.Name() {
					continue
				}

				frm := &protocol.Frame{
					Version: protocol.Version1,
					Type:    protocol.MsgText,
					Data:    []byte(msg.txt),
				}
				err := protocol.WriteFrame(client.conn, frm)
				if err != nil {
					log.Printf("failed to send message to %s: %v\n", client.Name(), err)
				}
			}

			// u have send the message in here
			author.Ban(srv.banned)
			author.LastMessage = now
		}
	}
}

func (srv *Server) handleClientMessages(conn *Client) {
	// read the message from the client and emit
	defer conn.conn.Close()
	for {
		frame, err := protocol.ReadFrame(conn.conn)
		if err != nil {
			Emit(srv.Messages, CLIENT_DISCONNECTED, conn, "")
			return
		}
		switch frame.Type {
		case protocol.MsgText:
			Emit(srv.Messages,
				TEXT_MESSAGE,
				conn,
				string(frame.Data),
			)
		case protocol.MsgPing:
			pong := &protocol.Frame{
				Version: protocol.Version1,
				Type:    protocol.MsgPong,
			}
			_ = protocol.WriteFrame(conn.conn, pong)
		default:
			return
		}
	}
}

func (srv *Server) Run() {
	go srv.handleServerMessages()
	for {
		conn, err := srv.lns.Accept()
		if err != nil {
			log.Printf("cannot accept the connection from the ip %s", conn.RemoteAddr())
			continue
		}
		log.Println("client connected")
		client := &Client{conn: conn}
		Emit(srv.Messages, CLIENT_CONNECTED, client, "")
		go srv.handleClientMessages(client)
	}
}
