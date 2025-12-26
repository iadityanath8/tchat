package server

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"tchat/internals/models"
	"tchat/internals/protocol"
	"tchat/internals/repository"
	"tchat/internals/utils"
	"time"
)

// Server represents the TCP chat server
type Server struct {
	lns      net.Listener
	clients  map[uint]*Client
	banned   map[string]time.Time // IP and timing
	Messages chan Message

	// presistive data
	usersRepo       repository.UserRepository
	roomsRepo       repository.RoomRepository
	roomMembersRepo repository.RoomMemberRepository
	messagesRepo    repository.MessageRepository
}

func NewChatServer(port string,
	users repository.UserRepository,
	rooms repository.RoomRepository,
	roomMembers repository.RoomMemberRepository,
	messages repository.MessageRepository,
) *Server {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("cannot listen to the port %s", port)
	}
	return &Server{
		lns:      ln,
		clients:  make(map[uint]*Client),
		banned:   make(map[string]time.Time),
		Messages: make(chan Message, 100),

		usersRepo:       users,
		roomsRepo:       rooms,
		messagesRepo:    messages,
		roomMembersRepo: roomMembers,
	}
}

func (srv *Server) authenticateClient(cl *Client) error {
	cl.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	defer cl.conn.SetReadDeadline(time.Time{})

	frame, err := protocol.ReadFrame(cl.conn)
	log.Println("tjisis te error o jere ===", err)
	if err != nil {
		return errors.New("failed to read auth frame")
	}

	switch frame.Type {
	case protocol.MsgAuthLogin:
		return srv.authenticateWithPassword(cl, frame.Data)
	case protocol.MsgAuthToken:
		return srv.authenticateWithToken(cl, frame.Data)
	case protocol.MsgSignup:
		return srv.handleSignup(cl, frame.Data)
	default:
		return errors.New("expected auth message")
	}
}

func parseAuthData(data []byte) (string, string, error) {
	parts := bytes.SplitN(data, []byte(":"), 2)
	if len(parts) != 2 {
		return "", "", errors.New("invalid auth format")
	}
	return string(parts[0]), string(parts[1]), nil
}

func (srv *Server) authenticateWithPassword(cl *Client, authData []byte) error {
	username, password, err := parseAuthData(authData)
	if err != nil {
		authFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthFailure,
			Data:    []byte("invalid credential format"),
		}
		protocol.WriteFrame(cl.conn, authFail)
		return err
	}
	user, err := srv.usersRepo.GetUserByUserName(username)
	if err != nil {
		authFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthFailure,
			Data:    []byte("authentication failed"),
		}
		protocol.WriteFrame(cl.conn, authFail)
		return errors.New("authentication failed")
	}

	if !utils.VerifyPassword(user.PasswordHash, password) {
		authFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthFailure,
			Data:    []byte("authetication failed"),
		}
		protocol.WriteFrame(cl.conn, authFail)
		return errors.New("authentication failed")
	}

	newtoken := utils.GenerateSimpleToken(user.ID)
	cl.UserID = user.ID
	cl.UserName = user.UserName
	authSuccess := &protocol.Frame{
		Version: protocol.Version1,
		Type:    protocol.MsgAuthSuccess,
		Data:    []byte(newtoken),
	}
	return protocol.WriteFrame(cl.conn, authSuccess)
}

func (srv *Server) authenticateWithToken(cl *Client, tokenData []byte) error {
	token := string(tokenData)
	userID, valid := utils.VerifySimpleToken(token)
	if !valid {
		authFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthFailure,
			Data:    []byte("invalid or expired token"),
		}
		protocol.WriteFrame(cl.conn, authFail)
		return errors.New("invalid token")
	}
	user, err := srv.usersRepo.GetUserByID(userID)
	if err != nil {
		authFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthFailure,
			Data:    []byte("user not found"),
		}
		protocol.WriteFrame(cl.conn, authFail)
		return errors.New("user not found")
	}

	cl.UserID = user.ID
	cl.UserName = user.UserName

	authSuccess := &protocol.Frame{
		Version: protocol.Version1,
		Type:    protocol.MsgAuthSuccess,
		Data:    []byte("authenticated"),
	}
	return protocol.WriteFrame(cl.conn, authSuccess)
}

func (srv *Server) handleSignup(cl *Client, signupData []byte) error {
	username, password, err := parseAuthData(signupData)
	if err != nil {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("invalid credentials format"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return err
	}

	if len(username) < 3 || len(username) > 30 {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("username must be 3-30 characters"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return errors.New("invalid username length")
	}

	if len(password) < 6 {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("password must be at least 6 characters"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return errors.New("password too short")
	}

	existingUser, _ := srv.usersRepo.GetUserByUserName(username)
	if existingUser != nil {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("username already taken"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return errors.New("username exists")
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("failed to process password"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return err
	}

	user := &models.User{
		UserName:     username,
		PasswordHash: hashedPassword,
	}

	err = srv.usersRepo.Create(user)
	if err != nil {
		signupFail := &protocol.Frame{
			Version: protocol.Version1,
			Type:    protocol.MsgAuthSignupFailure,
			Data:    []byte("failed to create user"),
		}
		protocol.WriteFrame(cl.conn, signupFail)
		return err
	}

	newToken := utils.GenerateSimpleToken(user.ID)

	cl.UserID = user.ID
	cl.UserName = user.UserName

	signupSuccess := &protocol.Frame{
		Version: protocol.Version1,
		Type:    protocol.MsgAuthSignupSuccess,
		Data:    []byte(newToken),
	}
	return protocol.WriteFrame(cl.conn, signupSuccess)
}

func (srv *Server) handleServerMessages() {
	for {
		msg := <-srv.Messages

		switch msg.Type {
		case CLIENT_CONNECTED:

			b := msg.conn.CheckBan(srv.banned)
			if b {
				continue
			}

			srv.clients[msg.conn.UserID] = msg.conn
			log.Printf("client %s connected\n", msg.conn.Name())

		case CLIENT_DISCONNECTED:
			log.Printf("client %s disconnected\n", msg.conn.Name())
			delete(srv.clients, msg.conn.UserID)

		case BRD_TEXT_MESSAGE:
			author := msg.conn
			now := time.Now()

			if author.LastMessage.IsZero() {
				author.LastMessage = now
			}

			for _, client := range srv.clients {
				if author.Name() == client.Name() {
					continue
				}

				err := protocol.SendMessage(author.conn, msg.txt)
				if err != nil {
					log.Printf("failed to send message to %s: %v\n", client.Name(), err)
				}
			}

			// u have send the message in here
			author.Ban(srv.banned)
			author.LastMessage = now

		case PRV_TEXT_MESSAGE:
			author := msg.conn
			now := time.Now()

			if author.LastMessage.IsZero() {
				author.LastMessage = now
			}

			parts := strings.SplitN(msg.txt, "!", 2)
			if len(parts) != 2 {
				log.Println("invalid format")
				protocol.SendMessage(author.conn, "❌ Invalid private message format")
				continue
			}

			receiverID, err := strconv.Atoi(parts[0])
			if err != nil {
				log.Println("receiver id is not a valid integer: ", err)
				protocol.SendMessage(author.conn, "❌ Invalid user ID")
				continue
			}

			usr, err := srv.usersRepo.GetUserByID(uint(receiverID))
			if err != nil {
				log.Println("invalid userID user does not exist")
				protocol.SendMessage(author.conn, "❌ User not found")
				continue
			}

			rms, err := srv.roomsRepo.FindPrivateRoom(author.UserName, usr.UserName)

			var rm *models.Room

			if err != nil {
				rm = &models.Room{
					Name:      author.UserName + "_" + usr.UserName,
					IsPrivate: true,
				}
				err = srv.roomsRepo.Create(rm)
				if err != nil {
					log.Println("cannot create the room: ", err)
					protocol.SendMessage(author.conn, "❌ Failed to create room")
					continue
				}

				err = srv.roomMembersRepo.AddMany([]uint{uint(receiverID), author.UserID}, rm.ID)
				if err != nil {
					log.Println("cannot add users to the room: ", err)
					protocol.SendMessage(author.conn, "❌ Failed to add users to room")
					continue
				}
			} else {
				rm = rms
			}

			uid, err := srv.roomMembersRepo.Members(rm.ID)
			if err != nil {
				log.Println("member does not exist for messaging: ", err)
				protocol.SendMessage(author.conn, "❌ Failed to get room members")
				continue
			}

			ms := parts[1]
			formattedMsg := fmt.Sprintf("[%s → %s] %s", author.UserName, usr.UserName, ms)

			for _, memberID := range uid {
				cli, exists := srv.clients[memberID]
				if !exists {
					log.Printf("client %d not connected", memberID)
					continue
				}

				privateFrame := &protocol.Frame{
					Version: protocol.Version1,
					Type:    protocol.MsgPrivate,
					Data:    []byte(formattedMsg),
				}

				err := protocol.WriteFrame(cli.conn, privateFrame)
				if err != nil {
					log.Printf("failed to send private message to %s: %v\n", cli.Name(), err)
				}
			}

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
		case protocol.MsgBroadCast:
			Emit(srv.Messages,
				BRD_TEXT_MESSAGE,
				conn,
				string(frame.Data),
			)
		case protocol.MsgPrivate:
			Emit(srv.Messages,
				PRV_TEXT_MESSAGE,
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
			log.Println("accept error:", err)
			continue
		}

		client := &Client{conn: conn}

		if err := srv.authenticateClient(client); err != nil {
			log.Printf("authentication failed for %s: %v",
				conn.RemoteAddr(), err)
			conn.Close()
			continue
		}

		Emit(srv.Messages, CLIENT_CONNECTED, client, "")
		go srv.handleClientMessages(client)
	}
}
