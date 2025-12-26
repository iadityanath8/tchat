package protocol

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"log"
	"net"
	"tchat/internals/config"
)

type FrameType uint8

const (
	Version1        = 1
	FlagsCompressed = 1 << 0
	FlagsEncrypted  = 1 << 1
	FLagsUrgent     = 1 << 2
)

const (
	MsgBroadCast FrameType = iota + 1
	MsgPrivate

	MsgCreateRoom
	MsgRoom

	MsgPing
	MsgPong
	MsgAuthToken
	MsgAuthLogin
	MsgAuthSuccess
	MsgAuthFailure
	MsgSignup
	MsgAuthSignupSuccess
	MsgAuthSignupFailure
)

type Frame struct {
	Version uint8
	Flags   uint8
	Type    FrameType
	Data    []byte
}

func compress(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)

	if _, err := w.Write(data); err != nil {
		return nil, err
	}

	if err := w.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func decompress(data []byte) ([]byte, error) {
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)
		if err != nil {
			return err
		}
		data = data[n:] // FIX
	}
	return nil
}

func WriteFrame(conn net.Conn, f *Frame) error {
	payload := f.Data
	if f.Flags&uint8(FlagsCompressed) != 0 {
		var err error
		payload, err = compress(payload)
		if err != nil {
			return nil
		}
	}

	length := uint32(len(payload))

	if err := writeAll(conn, []byte{
		f.Version,
		f.Flags,
		byte(f.Type),
	}); err != nil {
		return err
	}

	if err := binary.Write(conn, binary.BigEndian, length); err != nil {
		return err
	}

	return writeAll(conn, payload)
}

func ReadFrame(conn net.Conn) (*Frame, error) {
	header := make([]byte, 3)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}

	var length uint32
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	log.Printf("DEBUG: Received frame - Version: %d, Flags: %d, Type: %d, Length: %d, MaxAllowed: %d",
		header[0], header[1], header[2], length, config.Cfg.MAXFRAMESIZE)
	if length > uint32(config.Cfg.MAXFRAMESIZE) {
		return nil, errors.New("frame too large")
	}

	payload := make([]byte, length)
	if _, err := io.ReadFull(conn, payload); err != nil {
		return nil, err
	}

	flags := header[1]
	if flags&byte(FlagsCompressed) != 0 {
		var err error
		payload, err = decompress(payload)
		if err != nil {
			return nil, err
		}
	}

	return &Frame{
		Version: header[0],
		Flags:   flags,
		Type:    FrameType(header[2]),
		Data:    payload,
	}, nil
}
