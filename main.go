package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func main() {
	timeout := flag.Duration("timeout", 10*time.Second, "таймаут соединения")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Использование: telnet-client [--timeout=<duration>] <host> <port>")
		os.Exit(1)
	}

	host := args[0]
	port := args[1]
	address := net.JoinHostPort(host, port)

	conn, err := net.DialTimeout("tcp", address, *timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка подключения к %s: %v\n", address, err)
		os.Exit(1)
	}
	defer conn.Close()

	// Горутина: STDIN -> сокет. При Ctrl+D (EOF) или ошибке — закрываем запись/соединение.
	go func() {
		_, _ = io.Copy(conn, os.Stdin)
		conn.Close()
	}()

	// Основная горутина: сокет -> STDOUT. При закрытии сервером — возврат и выход.
	_, _ = io.Copy(os.Stdout, conn)
}
