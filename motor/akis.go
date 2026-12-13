package main

// Yerel WebSocket istemcisi (RFC 6455). tiktok.go tarayıcıya bununla bağlanır.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	enBuyukIleti = 32 << 20
	sessizlik    = 25 * time.Second
)

type hat struct {
	c net.Conn
	o *bufio.Reader
	k sync.Mutex
}

func hatAc(adres, yol string) (*hat, error) {
	c, err := net.DialTimeout("tcp", adres, 1200*time.Millisecond)
	if err != nil {
		return nil, err
	}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	ham := make([]byte, 16)
	rand.Read(ham)
	anahtar := base64.StdEncoding.EncodeToString(ham)
	fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", yol, adres, anahtar)
	o := bufio.NewReader(c)
	y, err := http.ReadResponse(o, nil)
	if err != nil {
		c.Close()
		return nil, err
	}
	z := sha1.Sum([]byte(anahtar + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if y.StatusCode != 101 || !strings.EqualFold(y.Header.Get("Sec-WebSocket-Accept"), base64.StdEncoding.EncodeToString(z[:])) {
		c.Close()
		return nil, errors.New("bu kapıda olay akışı yok")
	}
	return &hat{c: c, o: o}, nil
}

// yolla: istemciden giden çerçeve her zaman maskelidir.
func (h *hat) yolla(tur byte, veri []byte) error {
	b := []byte{0x80 | tur}
	switch n := len(veri); {
	case n < 126:
		b = append(b, 0x80|byte(n))
	case n < 1<<16:
		b = binary.BigEndian.AppendUint16(append(b, 0x80|126), uint16(n))
	default:
		b = binary.BigEndian.AppendUint64(append(b, 0x80|127), uint64(n))
	}
	var maske [4]byte
	rand.Read(maske[:])
	b = append(b, maske[:]...)
	for i, v := range veri {
		b = append(b, v^maske[i%4])
	}
	h.k.Lock()
	defer h.k.Unlock()
	h.c.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := h.c.Write(b)
	return err
}

// oku: bir sonraki bütün metin iletisi. Uzun sessizlikte ping atar; yanıt yoksa hat kopmuş sayılır.
func (h *hat) oku() ([]byte, error) {
	var ileti []byte
	var bas [8]byte
	bekleyen := false
	for {
		h.c.SetReadDeadline(time.Now().Add(sessizlik))
		ilk, err := h.o.Peek(1)
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() && !bekleyen {
				bekleyen = true
				if err := h.yolla(0x9, []byte("beqo")); err != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		bekleyen = false
		h.c.SetReadDeadline(time.Now().Add(15 * time.Second))
		_ = ilk
		if _, err := io.ReadFull(h.o, bas[:2]); err != nil {
			return nil, err
		}
		son, tur, maskeli, boy := bas[0]&0x80 != 0, bas[0]&0x0f, bas[1]&0x80 != 0, uint64(bas[1]&0x7f)
		if bas[0]&0x70 != 0 || maskeli {
			return nil, errors.New("bozuk çerçeve")
		}
		if boy == 126 {
			if _, err := io.ReadFull(h.o, bas[:2]); err != nil {
				return nil, err
			}
			boy = uint64(binary.BigEndian.Uint16(bas[:2]))
		} else if boy == 127 {
			if _, err := io.ReadFull(h.o, bas[:8]); err != nil {
				return nil, err
			}
			boy = binary.BigEndian.Uint64(bas[:8])
		}
		if boy > enBuyukIleti || uint64(len(ileti))+boy > enBuyukIleti {
			return nil, errors.New("ileti çok büyük")
		}
		g := make([]byte, boy)
		if _, err := io.ReadFull(h.o, g); err != nil {
			return nil, err
		}
		switch tur {
		case 0x0, 0x1, 0x2:
			ileti = append(ileti, g...)
			if son {
				return ileti, nil
			}
		case 0x8:
			h.yolla(0x8, nil)
			return nil, io.EOF
		case 0x9:
			if err := h.yolla(0xA, g); err != nil {
				return nil, err
			}
		}
	}
}
