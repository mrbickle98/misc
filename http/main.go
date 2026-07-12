package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Version string
	Headers map[string]string
}

const root = "/tmp/www"

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		// if we cant bind to the port, we cant do anything
		// this qualifies for panic
		// although I am not a fan of panic :/
		log.Panic("listen %v", err)
	}

	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept %v", err)
			continue
		}
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	req, err := ParseRequest(r)
	if err != nil {
		log.Printf("parse error :%v", err)
		writeResponse(conn, 400, "text/plain", []byte("Bad Request"))
		return
	}
	if req.Method != "GET" {
		writeResponse(conn, 405, "text/plain", []byte("Method Not Allowed"))
	}
	serveFile(conn, req)
}

func ParseRequest(r *bufio.Reader) (*Request, error) {
	line, err := readLine(r)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("malformed request line: %q", line)
	}

	req := &Request{
		Method:  parts[0],
		Path:    parts[1],
		Version: parts[2],
		Headers: map[string]string{},
	}

	for {
		line, err := readLine(r)
		if err != nil {
			return nil, err
		}

		// this is the condition for us to step out of
		// infinite loop
		// at the end readLine will return "" and we break
		if line == "" {
			break
		}

		colon := strings.IndexByte(line, ':')
		if colon < 0 {
			return nil, fmt.Errorf("malformed header: %q", line)
		}
		name := strings.ToLower(strings.TrimSpace(line[:colon]))
		value := strings.ToLower(strings.TrimSpace(line[colon+1:]))
		req.Headers[name] = value
	}
	return req, nil
}

func readLine(r *bufio.Reader) (string, error) {
	s, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(s, "\r\n"), nil
}

func serveFile(w io.Writer, req *Request) {
	filename := strings.TrimPrefix(req.Path, "/")
	if filename == "" || strings.Contains(filename, "/") || strings.Contains(filename, "..") {
		writeResponse(w, 403, "text/plain", []byte("Forbidden"))
		return
	}

	if strings.ToLower(filepath.Ext(filename)) != ".txt" {

		writeResponse(w, 403, "text/plain", []byte("Forbidden"))
		return
	}

	resolved := filepath.Join(root, filename)
	f, err := os.Open(resolved)
	if os.IsNotExist(err) {
		writeResponse(w, 404, "text/plain", []byte("Not Found"))
		return
	}

	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeResponse(w, 500, "text/plain", []byte("Internal Server Error"))
	}

	fmt.Fprintf(w, "HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=utf=8\r\bContent-Length%d\r\nConnection: close\r\n\r\n", info.Size())
	if _, err := io.Copy(w, f); err != nil {
		log.Printf("io.copy %v", err)
	}
}

func writeResponse(w io.Writer, code int, contentType string, body []byte) {
	statusText := map[int]string{
		200: "OK",
		400: "Bad Request",
		403: "Forbidden",
		404: "Not Found",
		405: "Method Not Found",
		500: "Internal Server Error",
	}
	fmt.Fprintf(w, "HTTP/1.1 %d %s\r\n", code, statusText[code])
	fmt.Fprintf(w, "Content-Type: %s\r\n", contentType)
	fmt.Fprintf(w, "Content-Length: %d\r\n", len(body))
	fmt.Fprintf(w, "Connection: close\r\n\r\n")
	w.Write(body)
}
