package game

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/kmellon-p/gogo/tokenmeter"
	"golang.org/x/term"
)

func listenKeys(keys chan<- string) {
	reader := bufio.NewReader(os.Stdin)
	read := func() (byte, error) {
		for {
			b, err := reader.ReadByte()
			if !errors.Is(err, syscall.EAGAIN) {
				return b, err
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for {
		b, err := read()
		if err != nil {
			keys <- "q"
			return
		}
		if b == 27 {
			prefix, _ := read()
			if prefix == '[' || prefix == 'O' {
				code, _ := read()
				keys <- map[byte]string{'A': "up", 'B': "down", 'C': "right", 'D': "left"}[code]
			}
			continue
		}
		keys <- strings.ToLower(string(b))
	}
}
func play(updates <-chan packet, submit func(input) error, banner string, watch bool) error {
	fd := int(os.Stdin.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer term.Restore(fd, old)
	screen, err := openDisplay()
	if err != nil {
		return err
	}
	defer screen.close()
	if err := screen.write("\033[?1049h\033[?25l\033[2J"); err != nil {
		return err
	}
	keys := make(chan string, 8)
	go listenKeys(keys)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	var localUsage tokenmeter.Usage
	fuel := make(chan tokenmeter.Usage, 1)
	measuring := false
	done := make(chan struct{})
	defer close(done)
	camera := 0
	for {
		var in input
		select {
		case <-signals:
			return nil
		case key := <-keys:
			if key == "q" || key == "\x03" {
				return nil
			}
			if key == "\t" && watch {
				camera++
				continue
			}
			if watch {
				continue
			}
			in.Key = key
		case localUsage = <-fuel:
			in.Tokens = localUsage.Codex + localUsage.Claude
		case msg, ok := <-updates:
			if !ok {
				return fmt.Errorf("host disconnected")
			}
			if msg.Error != "" {
				return fmt.Errorf("%s", msg.Error)
			}
			if !watch && !measuring && !msg.Race.Lobby && msg.Race.Left > 0 {
				measuring = true
				m := tokenmeter.New()
				go func() {
					for {
						select {
						case fuel <- m.Poll():
						case <-done:
							return
						}
						time.Sleep(time.Second)
					}
				}()
			}
			w, h, _ := term.GetSize(fd)
			if err := screen.write(draw(msg, w, h, camera, banner, localUsage)); err != nil {
				return err
			}
			continue
		}
		if err := submit(in); err != nil {
			return err
		}
	}
}

// Run starts the terminal game with the process arguments.
func Run() error {
	mode := "race"
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		mode = args[0]
		args = args[1:]
	}
	flags := flag.NewFlagSet("gogo [race|auto|host|join|watch]", flag.ContinueOnError)
	name := flags.String("name", "YOU", "driver name (ASCII, 1-12 characters)")
	auto := flags.Bool("auto", mode == "auto", "autopilot")
	duration := flags.Duration("duration", time.Hour, "solo or host race length")
	addr := flags.String("addr", ":7777", "host listen address")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if !validName.MatchString(*name) || *duration < time.Second {
		return fmt.Errorf("check name and duration")
	}
	if !term.IsTerminal(0) || !term.IsTerminal(1) {
		return fmt.Errorf("run gogo in an interactive terminal")
	}
	local := &player{hello: hello{Name: *name, Auto: *auto, Watch: mode == "watch"}, out: make(chan packet, 2)}
	switch mode {
	case "join", "watch":
		if flags.NArg() != 2 {
			return fmt.Errorf("usage: gogo %s [flags] HOST:PORT CODE", mode)
		}
		conn, err := net.DialTimeout("tcp", flags.Arg(0), 5*time.Second)
		if err != nil {
			return err
		}
		defer conn.Close()
		local.Code = flags.Arg(1)
		if err = send(conn, local.hello); err != nil {
			return err
		}
		go func() {
			defer close(local.out)
			scan := bufio.NewScanner(conn)
			for scan.Scan() {
				var msg packet
				if json.Unmarshal(scan.Bytes(), &msg) != nil {
					return
				}
				local.out <- msg
			}
		}()
		return play(local.out, func(in input) error { return send(conn, in) }, strings.ToUpper(mode), local.Watch)
	case "host", "race", "auto":
		if flags.NArg() != 0 {
			return fmt.Errorf("unexpected argument")
		}
		r := room{make(chan *player), make(chan command, 64), rand.Text()[:8]}
		banner := "SOLO + 2 BOTS"
		if mode == "host" {
			listener, err := net.Listen("tcp", *addr)
			if err != nil {
				return err
			}
			defer listener.Close()
			banner = fmt.Sprintf("HOST %d / %s", listener.Addr().(*net.TCPAddr).Port, r.code)
			go func() {
				for {
					conn, err := listener.Accept()
					if err != nil {
						return
					}
					go r.handle(conn)
				}
			}()
		}
		go r.run(local, *duration, mode != "host")
		return play(local.out, func(in input) error { r.actions <- command{p: local, action: in}; return nil }, banner, false)
	default:
		return fmt.Errorf("use gogo race, auto, host, join or watch")
	}
}
