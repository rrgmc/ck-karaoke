// Command fakeunit runs the karaoke unit of the tests by itself, for an app in
// an emulator or a simulator. It listens on this computer only:
//
//	go run ./internal/cmd/fakeunit
//
// It prints each change in the number of open sessions. The same port answers
// over TCP with one line, "<open> <opened>": the sessions that are open now, and
// how many were ever opened. A test on the device reads it there.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rrgmc/ck-karaoke/internal/fakeunit"
)

func main() {
	port := flag.Int("port", 19510, "the port on 127.0.0.1")
	flag.Parse()
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	if err := run(fmt.Sprintf("127.0.0.1:%d", *port)); err != nil {
		log.Fatal(err)
	}
}

func run(addr string) error {
	answers, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer answers.Close()
	unit, err := fakeunit.Listen(addr)
	if err != nil {
		return err
	}
	defer unit.Stop()
	log.Println("listening", unit.Addr)
	go answer(answers, unit)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for last := ""; ; {
		if now := state(unit); now != last {
			last = now
			log.Println("sessions", now)
		}
		select {
		case <-quit:
			return nil
		case <-tick.C:
		}
	}
}

func state(unit *fakeunit.Unit) string {
	return fmt.Sprintf("%d %d", unit.Sessions(), unit.Opened())
}

func answer(l net.Listener, unit *fakeunit.Unit) {
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		_, _ = fmt.Fprintln(c, state(unit))
		_ = c.Close()
	}
}
