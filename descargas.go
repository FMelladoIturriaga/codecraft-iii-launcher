package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha512"
	_ "embed"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var clienteHTTP = &http.Client{Timeout: 5 * time.Minute}

// hashArchivo devuelve el SHA-512 (o SHA-1) en hex de un archivo en disco.
func hashArchivo(ruta string, h hash.Hash) (string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// archivoBueno dice si el archivo ya está y su hash calza.
func archivoBueno(ruta string, a Archivo) bool {
	if a.SHA512 != "" {
		s, err := hashArchivo(ruta, sha512.New())
		return err == nil && strings.EqualFold(s, a.SHA512)
	}
	if a.SHA1 != "" {
		s, err := hashArchivo(ruta, sha1.New())
		return err == nil && strings.EqualFold(s, a.SHA1)
	}
	_, err := os.Stat(ruta)
	return err == nil
}

func verificarBytes(b []byte, a Archivo) bool {
	if a.SHA512 != "" {
		s := sha512.Sum512(b)
		return strings.EqualFold(hex.EncodeToString(s[:]), a.SHA512)
	}
	if a.SHA1 != "" {
		s := sha1.Sum(b)
		return strings.EqualFold(hex.EncodeToString(s[:]), a.SHA1)
	}
	return true
}

// asegurarArchivo deja el archivo `a` en `carpeta`, bajándolo solo si falta
// o si está dañado. Escribe a un .tmp y luego renombra, así nunca queda a medias.
func asegurarArchivo(carpeta string, a Archivo) error {
	ruta := filepath.Join(carpeta, a.Archivo)
	if archivoBueno(ruta, a) {
		return nil
	}
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return err
	}
	datos, err := bajar(a.URL)
	if err != nil {
		return fmt.Errorf("no se pudo bajar %s: %w", a.Nombre, err)
	}
	if !verificarBytes(datos, a) {
		return fmt.Errorf("%s llegó dañado (el hash no calza)", a.Nombre)
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

// bajar intenta hasta 4 veces con espera creciente.
func bajar(url string) ([]byte, error) {
	var ultimo error
	for i := 0; i < 4; i++ {
		if i > 0 {
			time.Sleep(time.Duration(i*i) * time.Second)
		}
		req, _ := http.NewRequest("GET", url, nil)
		req.Header.Set("User-Agent", agente())
		r, err := clienteHTTP.Do(req)
		if err != nil {
			ultimo = err
			continue
		}
		var buf bytes.Buffer
		_, err = io.Copy(&buf, r.Body)
		r.Body.Close()
		if r.StatusCode != 200 {
			ultimo = fmt.Errorf("HTTP %d", r.StatusCode)
			continue
		}
		if err != nil {
			ultimo = err
			continue
		}
		return buf.Bytes(), nil
	}
	return nil, ultimo
}
