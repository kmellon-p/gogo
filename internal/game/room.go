package game

import (
	"bufio"
	"encoding/json"
	"net"
	"regexp"
	"time"

	"github.com/kmellon-p/gogo/tokenmeter"
)

type hello struct {
	Name, Code  string
	Auto, Watch bool
}
type packet struct {
	ID    int
	Race  state
	Error string
}
type player struct {
	hello
	id  int
	out chan packet
}
type command struct {
	p      *player
	action input
	leave  bool
}
type room struct {
	joins   chan *player
	actions chan command
	code    string
}

var validName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,12}$")

func send(conn net.Conn, v any) error {
	conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	return json.NewEncoder(conn).Encode(v)
}

func (r room) handle(conn net.Conn) {
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	scan := bufio.NewScanner(conn)
	p := &player{out: make(chan packet, 2)}
	if !scan.Scan() || json.Unmarshal(scan.Bytes(), &p.hello) != nil || p.Code != r.code || !validName.MatchString(p.Name) {
		send(conn, packet{Error: "Check room code and driver name"})
		return
	}
	conn.SetReadDeadline(time.Time{})
	r.joins <- p
	defer func() { r.actions <- command{p: p, leave: true} }()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for scan.Scan() {
			var in input
			if json.Unmarshal(scan.Bytes(), &in) != nil {
				return
			}
			if !p.Watch {
				r.actions <- command{p: p, action: in}
			}
		}
	}()
	for {
		select {
		case msg := <-p.out:
			if send(conn, msg) != nil || msg.Error != "" {
				return
			}
		case <-done:
			return
		}
	}
}
func (s state) canStart() bool {
	if len(s.Cars) < 2 {
		return false
	}
	for _, c := range s.Cars {
		if c.ID != 1 && !c.Ready {
			return false
		}
	}
	return true
}

// Five half-second steps, with a final half-second hold at all red.
func startLights(remaining time.Duration) int {
	if remaining <= 0 {
		return 0
	}
	return min(5, 1+int((3*time.Second-remaining)/(500*time.Millisecond)))
}

func (r room) run(host *player, duration time.Duration, solo bool) {
	s := state{Lobby: true, Left: int((duration + time.Second - 1) / time.Second)}
	host.id = 1
	s.add(1, host.Name, host.Auto, false)
	var bots [2]replay
	if solo {
		m := tokenmeter.New()
		bots[0].events, bots[1].events = m.History()
		for i, name := range []string{"CLAUDE", "CODEX"} {
			if len(bots[i].events) == 0 {
				name = []string{"APEX", "NOVA"}[i]
			}
			s.add(i+2, name, true, true)
			s.Cars[i+1].Replay = len(bots[i].events) > 0
		}
	}
	players := map[*player]bool{host: true}
	next := 2
	ticker := time.NewTicker(frame)
	defer ticker.Stop()
	var start time.Time
	begin := func() {
		start = time.Now().Add(3 * time.Second)
		s.Lights = 1
	}
	if solo {
		begin()
	}
	for {
		select {
		case p := <-r.joins:
			if s.Left == 0 || (!p.Watch && len(s.Cars) >= 8) {
				p.out <- packet{Error: "Race finished or full"}
				continue
			}
			if !p.Watch && (!s.Lobby || s.Lights > 0) {
				p.out <- packet{Error: "Race already starting. Join as a spectator with gogo watch."}
				continue
			}
			if !p.Watch {
				p.id = next
				next++
				s.add(p.id, p.Name, p.Auto, false)
			}
			players[p] = true
		case cmd := <-r.actions:
			if s.Left == 0 {
				if cmd.leave {
					delete(players, cmd.p)
				}
				continue
			}
			for i := range s.Cars {
				if s.Cars[i].ID != cmd.p.id {
					continue
				}
				if cmd.leave {
					s.Cars = append(s.Cars[:i], s.Cars[i+1:]...)
					if s.Lobby {
						s.Lights = 0
					}
				} else if s.Lobby {
					if s.Lights == 0 {
						switch {
						case cmd.p == host && cmd.action.Key == "s" && s.canStart():
							begin()
						case cmd.p != host && cmd.action.Key == "r":
							s.Cars[i].Ready = !s.Cars[i].Ready
						}
					}
				} else {
					s.Cars[i].control(cmd.action)
				}
				break
			}
			if cmd.leave {
				delete(players, cmd.p)
			}
		case now := <-ticker.C:
			if s.Lobby && s.Lights > 0 {
				s.Lights = startLights(start.Sub(now))
				s.Lobby = s.Lights > 0
			}
			if !s.Lobby && s.Left > 0 {
				elapsed := now.Sub(start)
				s.GoSignal = elapsed < time.Second
				if solo {
					for i := range bots {
						bots[i].advance(&s.Cars[i+1], elapsed)
					}
				}
				s.Left = max(0, int((duration-elapsed+time.Second-1)/time.Second))
				s.step(frame.Seconds())
			}
			snapshot := s
			snapshot.Cars = append([]car(nil), s.Cars...)
			for p := range players {
				select {
				case p.out <- packet{ID: p.id, Race: snapshot}:
				default:
				}
			}
		}
	}
}
