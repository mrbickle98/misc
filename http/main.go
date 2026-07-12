package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Version string
	Headers map[string]string
}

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
		handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	req, err := ParseRequest(r)
	if err != nil {
		log.Printf("parse error :%v", err)
		fmt.Fprintf(conn, "HTTP/1.1 400 Bad Request\r\n Content-Length: 0\r\n\r\n")
		return
	}
	log.Printf("%s %s %s headers=%d", req.Method, req.Path, req.Version, len(req.Headers))
	for k, v := range req.Headers {
		log.Printf(" %s %s", k, v)
	}
	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nContent-Length:2\r\n\r\nhi")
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
