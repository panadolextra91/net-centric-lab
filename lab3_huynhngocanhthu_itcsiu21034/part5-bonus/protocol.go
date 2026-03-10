package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
)

const (
	MSG_JOIN        byte = 0x01
	MSG_MOVE        byte = 0x02
	MSG_CHAT        byte = 0x03
	MSG_LEAVE       byte = 0x04
	MSG_PLAYER_LIST byte = 0x05
	MSG_GAME_STATE  byte = 0x06
)

func encodeMessage(msgType byte, payload []byte) []byte {
	out := make([]byte, 1+2+len(payload))
	out[0] = msgType
	binary.BigEndian.PutUint16(out[1:3], uint16(len(payload)))
	copy(out[3:], payload)
	return out
}

func decodeMessage(data []byte) (byte, []byte, error) {
	if len(data) < 3 {
		return 0, nil, errors.New("message too short")
	}
	msgType := data[0]
	n := int(binary.BigEndian.Uint16(data[1:3]))
	if len(data) < 3+n {
		return 0, nil, errors.New("incomplete payload")
	}
	return msgType, data[3 : 3+n], nil
}

func readFrame(r *bufio.Reader) (byte, []byte, error) {
	header := make([]byte, 3)
	if _, err := io.ReadFull(r, header); err != nil {
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint16(header[1:3]))
	body := make([]byte, n)
	if n > 0 {
		if _, err := io.ReadFull(r, body); err != nil {
			return 0, nil, err
		}
	}
	frame := append(header, body...)
	return decodeMessage(frame)
}
