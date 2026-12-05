package main

// NBT mínimo (sin comprimir), suficiente para leer y escribir servers.dat
// sin perder los servers que el jugador ya tenga.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"

	"os"
)

type nbtEtiqueta struct {
	Tipo  byte
	Valor any
}

// nbtCompuesto guarda el orden de las llaves para reescribir igual.
type nbtCompuesto struct {
	Llaves  []string
	Valores map[string]nbtEtiqueta
}

type nbtLista struct {
	Tipo  byte
	Items []any
}

func nuevoCompuesto() *nbtCompuesto { return &nbtCompuesto{Valores: map[string]nbtEtiqueta{}} }

func (c *nbtCompuesto) Poner(k string, tipo byte, v any) {
	if _, ok := c.Valores[k]; !ok {
		c.Llaves = append(c.Llaves, k)
	}
	c.Valores[k] = nbtEtiqueta{tipo, v}
}

func leerNBT(r io.Reader) (*nbtCompuesto, error) {
	var t byte
	if err := binary.Read(r, binary.BigEndian, &t); err != nil {
		return nil, err
	}
	if t != 10 {
		return nil, fmt.Errorf("nbt: raíz no es compuesto")
	}
	if _, err := leerTexto(r); err != nil {
		return nil, err
	}
	v, err := leerValor(r, 10)
	if err != nil {
		return nil, err
	}
	return v.(*nbtCompuesto), nil
}

func leerTexto(r io.Reader) (string, error) {
	var n uint16
	if err := binary.Read(r, binary.BigEndian, &n); err != nil {
		return "", err
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return string(b), err
}

func leerValor(r io.Reader, t byte) (any, error) {
	be := binary.BigEndian
	switch t {
	case 1:
		var v int8
		err := binary.Read(r, be, &v)
		return v, err
	case 2:
		var v int16
		err := binary.Read(r, be, &v)
		return v, err
	case 3:
		var v int32
		err := binary.Read(r, be, &v)
		return v, err
	case 4:
		var v int64
		err := binary.Read(r, be, &v)
		return v, err
	case 5:
		var v float32
		err := binary.Read(r, be, &v)
		return v, err
	case 6:
		var v float64
		err := binary.Read(r, be, &v)
		return v, err
	case 7, 11, 12:
		var n int32
		if err := binary.Read(r, be, &n); err != nil {
			return nil, err
		}
		if n < 0 || n > 1<<24 {
			return nil, fmt.Errorf("nbt: arreglo inválido")
		}
		switch t {
		case 7:
			b := make([]byte, n)
			_, err := io.ReadFull(r, b)
			return b, err
		case 11:
			v := make([]int32, n)
			err := binary.Read(r, be, v)
			return v, err
		default:
			v := make([]int64, n)
			err := binary.Read(r, be, v)
			return v, err
		}
	case 8:
		return leerTexto(r)
	case 9:
		var et byte
		var n int32
		if err := binary.Read(r, be, &et); err != nil {
			return nil, err
		}
		if err := binary.Read(r, be, &n); err != nil {
			return nil, err
		}
		if n < 0 || n > 1<<20 {
			return nil, fmt.Errorf("nbt: lista inválida")
		}
		l := &nbtLista{Tipo: et}
		for i := int32(0); i < n; i++ {
			v, err := leerValor(r, et)
			if err != nil {
				return nil, err
			}
			l.Items = append(l.Items, v)
		}
		return l, nil
	case 10:
		c := nuevoCompuesto()
		for {
			var ht byte
			if err := binary.Read(r, be, &ht); err != nil {
				return nil, err
			}
			if ht == 0 {
				return c, nil
			}
			k, err := leerTexto(r)
			if err != nil {
				return nil, err
			}
			v, err := leerValor(r, ht)
			if err != nil {
				return nil, err
			}
			c.Poner(k, ht, v)
		}
	}
	return nil, fmt.Errorf("nbt: tipo %d desconocido", t)
}

func escribirNBT(w io.Writer, c *nbtCompuesto) error {
	w.Write([]byte{10, 0, 0})
	return escribirValor(w, 10, c)
}

func escribirTexto(w io.Writer, s string) {
	binary.Write(w, binary.BigEndian, uint16(len(s)))
	io.WriteString(w, s)
}

func escribirValor(w io.Writer, t byte, v any) error {
	be := binary.BigEndian
	switch t {
	case 1, 2, 3, 4, 5, 6:
		return binary.Write(w, be, v)
	case 7:
		b := v.([]byte)
		binary.Write(w, be, int32(len(b)))
		_, err := w.Write(b)
		return err
	case 11:
		a := v.([]int32)
		binary.Write(w, be, int32(len(a)))
		return binary.Write(w, be, a)
	case 12:
		a := v.([]int64)
		binary.Write(w, be, int32(len(a)))
		return binary.Write(w, be, a)
	case 8:
		escribirTexto(w, v.(string))
		return nil
	case 9:
		l := v.(*nbtLista)
		w.Write([]byte{l.Tipo})
		binary.Write(w, be, int32(len(l.Items)))
		for _, it := range l.Items {
			if err := escribirValor(w, l.Tipo, it); err != nil {
				return err
			}
		}
		return nil
	case 10:
		c := v.(*nbtCompuesto)
		for _, k := range c.Llaves {
			e := c.Valores[k]
			w.Write([]byte{e.Tipo})
			escribirTexto(w, k)
			if err := escribirValor(w, e.Tipo, e.Valor); err != nil {
				return err
			}
		}
		_, err := w.Write([]byte{0})
		return err
	}
	return fmt.Errorf("nbt: tipo %d desconocido", t)
}

// agregarServidor deja el server de primero en servers.dat sin borrar los demás.
func agregarServidor(ruta, nombre, direccion string) error {
	raiz := nuevoCompuesto()
	if b, err := os.ReadFile(ruta); err == nil {
		if c, err := leerNBT(bytes.NewReader(b)); err == nil {
			raiz = c
		}
	}
	lista := &nbtLista{Tipo: 10}
	if e, ok := raiz.Valores["servers"]; ok && e.Tipo == 9 {
		if l := e.Valor.(*nbtLista); l.Tipo == 10 {
			lista = l
		}
	}
	nuevo := nuevoCompuesto()
	nuevo.Poner("name", 8, nombre)
	nuevo.Poner("ip", 8, direccion)
	nuevo.Poner("acceptTextures", 1, int8(1))
	items := []any{nuevo}
	for _, it := range lista.Items {
		s := it.(*nbtCompuesto)
		if ip, ok := s.Valores["ip"]; ok && ip.Valor == direccion {
			continue
		}
		items = append(items, s)
	}
	lista.Items = items
	raiz.Poner("servers", 9, lista)
	var buf bytes.Buffer
	if err := escribirNBT(&buf, raiz); err != nil {
		return err
	}
	return escribirSeguro(ruta, buf.Bytes())
}
