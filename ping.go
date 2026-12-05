package main

// Consulta de estado de un server de Minecraft (protocolo "Server List Ping").

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

type EstadoServer struct {
	EnLinea   bool `json:"enLinea"`
	Jugadores int  `json:"jugadores"`
	Maximo    int  `json:"maximo"`
}

func escribirVarInt(w *bytes.Buffer, v int) {
	u := uint32(v)
	for {
		if u&^0x7F == 0 {
			w.WriteByte(byte(u))
			return
		}
		w.WriteByte(byte(u&0x7F | 0x80))
		u >>= 7
	}
}

func leerVarInt(r io.ByteReader) (int, error) {
	var v uint32
	for i := 0; i < 5; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		v |= uint32(b&0x7F) << (7 * i)
		if b&0x80 == 0 {
			return int(int32(v)), nil
		}
	}
	return 0, fmt.Errorf("varint muy largo")
}

func consultarServer(direccion string) EstadoServer {
	var e EstadoServer
	if direccion == "" {
		return e
	}
	host, puerto := direccion, 25565
	if h, p, err := net.SplitHostPort(direccion); err == nil {
		host = h
		puerto, _ = strconv.Atoi(p)
	} else if _, srvs, err := net.LookupSRV("minecraft", "tcp", direccion); err == nil && len(srvs) > 0 {
		host = strings.TrimSuffix(srvs[0].Target, ".")
		puerto = int(srvs[0].Port)
	}
	con, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(puerto)), 4*time.Second)
	if err != nil {
		return e
	}
	defer con.Close()
	con.SetDeadline(time.Now().Add(5 * time.Second))

	var p bytes.Buffer
	escribirVarInt(&p, 0)  // paquete handshake
	escribirVarInt(&p, -1) // versión de protocolo: cualquiera
	escribirVarInt(&p, len(host))
	p.WriteString(host)
	binary.Write(&p, binary.BigEndian, uint16(puerto))
	escribirVarInt(&p, 1) // siguiente estado: status
	var paquete bytes.Buffer
	escribirVarInt(&paquete, p.Len())
	paquete.Write(p.Bytes())
	paquete.Write([]byte{1, 0}) // status request
	if _, err := con.Write(paquete.Bytes()); err != nil {
		return e
	}
	r := bufio.NewReader(con)
	if _, err := leerVarInt(r); err != nil {
		return e
	}
	if id, err := leerVarInt(r); err != nil || id != 0 {
		return e
	}
	n, err := leerVarInt(r)
	if err != nil || n <= 0 || n > 1<<21 {
		return e
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return e
	}
	var s struct {
		Players struct {
			Online int `json:"online"`
			Max    int `json:"max"`
		} `json:"players"`
	}
	json.Unmarshal(b, &s)
	return EstadoServer{EnLinea: true, Jugadores: s.Players.Online, Maximo: s.Players.Max}
}
