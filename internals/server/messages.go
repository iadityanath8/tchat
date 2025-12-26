package server

type MessageType uint

const (
	CLIENT_CONNECTED MessageType = iota + 1
	CLIENT_DISCONNECTED
	BRD_TEXT_MESSAGE
	PRV_TEXT_MESSAGE
)

type Message struct {
	Type MessageType
	conn *Client // which connection is triggering the
	txt  string
}

func Emit(msg_chan chan<- Message, Type MessageType, conn *Client, msg string) {
	msg_chan <- Message{
		conn: conn,
		Type: Type,
		txt:  msg,
	}
}
