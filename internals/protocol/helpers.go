package protocol

import "net"

func SendMessage(conn net.Conn, msg string) error {
	frm := &Frame{
		Version: Version1,
		Type:    MsgBroadCast,
		Data:    []byte(msg),
	}
	return WriteFrame(conn, frm)
}

func SendToMessage(author net.Conn, roomID uint) {

}
