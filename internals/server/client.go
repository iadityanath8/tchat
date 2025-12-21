package server

import (
	"fmt"
	"net"
	"tchat/internals/config"
	"tchat/internals/protocol"
	"time"
)

type Client struct {
	conn        net.Conn
	UserName    string
	UserID      uint
	MsgCount    int
	StrikeCount int
	LastMessage time.Time
	BannedUntil time.Time
}

func NewClient(conn net.Conn, username string, userid uint) *Client {
	return &Client{
		conn:     conn,
		UserName: username,
		UserID:   userid,
	}
}

func (c *Client) Name() string {
	return c.conn.RemoteAddr().(*net.TCPAddr).String()
}

func (c *Client) IP() string {
	return c.conn.RemoteAddr().(*net.TCPAddr).IP.String()
}

func (c *Client) Ban(banned map[string]time.Time) {
	elapsed := time.Since(c.LastMessage)
	if elapsed < time.Duration(config.Cfg.PERSECLIMIT)*time.Second {
		c.MsgCount++
		if c.MsgCount >= 10 {
			c.StrikeCount++
		}
		if c.StrikeCount >= 4 {
			banned[c.IP()] = time.Now()
			c.BannedUntil = time.Now().Add(time.Duration(config.Cfg.BANDURATION) * time.Minute)
			c.conn.Close()
		}
	} else {
		c.StrikeCount = 0
		c.MsgCount = 0
	}
}

func (c *Client) CheckBan(banned map[string]time.Time) bool {
	t, bannedBefore := banned[c.IP()]
	if !bannedBefore {
		return false
	}

	now := time.Now()
	banDuration := time.Duration(config.Cfg.BANDURATION) * time.Minute
	elapsed := now.Sub(t)

	// Ban expired
	if elapsed >= banDuration {
		delete(banned, c.IP())
		return false
	}

	remaining := banDuration - elapsed
	msg := fmt.Sprintf(
		"You are banned. Time remaining: %s",
		remaining.Round(time.Second),
	)

	frm := protocol.Frame{
		Version: protocol.Version1,
		Type:    protocol.MsgText,
		Data:    []byte(msg),
	}

	_ = protocol.WriteFrame(c.conn, &frm)
	c.conn.Close()

	return true
}

func (c *Client) CheckAuthentication() bool {
	panic("not implemented yet!!")
}
