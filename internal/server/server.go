package server

import (
	"bufio"
	"fmt"
	"net"
	"net-cat/internal/session"
	"strings"
	"sync"
)

// Server manages connection capacity and name entry before session handoff.
// Construct it with NewServer to supply the session starter and room.
type Server struct {
	// mu protects the count, which includes clients still entering their names.
	activeConnections int
	mu                sync.Mutex
	sessionStart      session.Starter
	room              session.Room
}

// HandleConnection reserves a slot, sends the welcome, and validates a name.
// Admission owns closure and release until the session starter succeeds.
func (s *Server) HandleConnection(conn net.Conn) {
	// Check and reserve under one lock so simultaneous arrivals cannot exceed ten.
	s.mu.Lock()

	if s.activeConnections >= 10 {
		// Release the lock before network I/O, which can wait on the client.
		s.mu.Unlock()
		defer conn.Close()
		_, err := fmt.Fprint(conn, "Chat is full\n")
		if err != nil {
			return
		}
		return
	}
	s.activeConnections++
	s.mu.Unlock()

	// Admission and session cleanup may both call release; decrement only once.
	var once sync.Once
	release := func() {
		once.Do(func() {
			s.mu.Lock()
			s.activeConnections--
			s.mu.Unlock()
		})
	}
	// Every early return closes the socket and restores capacity before handoff.
	handedOff := false
	defer func() {
		if !handedOff {
			conn.Close()
			release()
		}
	}()

	// Preserve the welcome fixture, including the trailing space in the prompt.
	_, err := fmt.Fprintln(conn, "Welcome to TCP-Chat!")
	if err != nil {
		return
	}
	_, err = fmt.Fprint(conn,
		"         _nnnn_\n"+
			"        dGGGGMMb\n"+
			"       @p~qp~~qMb\n"+
			"       M|@||@) M|\n"+
			"       @,----.JM|\n"+
			"      JS^\\__/  qKL\n"+
			"     dZP        qKRb\n"+
			"    dZP          qKKb\n"+
			"   fZP            SMMb\n"+
			"   HZM            MMMM\n"+
			"   FqM            MMMM\n"+
			" __| \".        |\\dS\"qML\n"+
			" |    `.       | `' \\Zq\n"+
			"_)      \\.___.,|     .'\n"+
			"\\____   )MMMMMP|   .'\n"+
			"     `-'       `--'\n"+
			"[ENTER YOUR NAME]: ",
	)
	if err != nil {
		return
	}
	// Keep this reader for handoff: it may already hold the first chat message
	// when the client sends its name and message in the same TCP write.
	reader := bufio.NewReader(conn)
	var name string
	tooLong := false
	// Invalid names retry on the same connection and keep their reserved slot.
	for {
		name, tooLong, err = readName(reader)
		if err != nil {
			return
		}

		if name == "" {
			_, err = fmt.Fprintln(conn, "Invalid name. Please enter a non-empty name.")

			if err != nil {
				return
			}

			_, err = fmt.Fprint(conn, "[ENTER YOUR NAME]: ")

			if err != nil {
				return
			}
			continue
		}
		if tooLong {
			_, err = fmt.Fprintln(conn, "Name too long. Maximum is 64 bytes.")

			if err != nil {
				return
			}

			_, err = fmt.Fprint(conn, "[ENTER YOUR NAME]: ")

			if err != nil {
				return
			}
			continue
		}
		break
	}
	// Duplicate display names are allowed; the room assigns distinct client IDs.
	// A nil error transfers socket and capacity cleanup to the session.
	err = s.sessionStart(conn, name, reader, release, s.room)
	if err != nil {
		return
	}
	handedOff = true
}

// NewServer supplies the handoff dependencies; tests can inject a fake starter.
func NewServer(starter session.Starter, room session.Room) *Server {
	srv := Server{sessionStart: starter, room: room}
	return &srv
}

// readName consumes one newline-terminated name and reports whether its
// trimmed length exceeds 64 bytes. It stores at most 64 bytes while draining
// the rest of the line, leaving subsequent messages in the buffered reader.
// EOF before a newline is an admission failure, even after partial input.
func readName(r *bufio.Reader) (string, bool, error) {
	var name []byte
	tooLong := false
	byteCount := 0
	for {

		ch, size, err := r.ReadRune()

		if err != nil {
			return "", false, err
		}

		if ch == '\n' {
			break
		}
		// Leading whitespace does not count toward the trimmed name limit.
		isSpace := isNameSpace(ch)
		if len(name) == 0 && isSpace {
			continue
		}

		// ReadRune reports input bytes, so multibyte characters count by byte size.
		// Stop increasing the count after the limit to keep oversized input bounded.
		if byteCount <= 64 {
			byteCount += size
		}

		// Excess trailing whitespace is trimmed; a later non-space makes it
		// internal whitespace and proves the trimmed name is too long.
		if byteCount > 64 && !isSpace {
			tooLong = true
		}

		if byteCount <= 64 {
			// Preserve an invalid UTF-8 byte instead of storing the three-byte
			// replacement rune returned by ReadRune.
			if ch == '\uFFFD' && size == 1 {
				err = r.UnreadRune()
				if err != nil {
					return "", false, err
				}

				b, err := r.ReadByte()
				if err != nil {
					return "", false, err
				}
				name = append(name, b)
			} else {
				name = append(name, string(ch)...)
			}
		}

	}

	return strings.TrimSpace(string(name)), tooLong, nil
}

// isNameSpace uses the same whitespace rules as the final strings.TrimSpace.
func isNameSpace(ch rune) bool {
	trimmed := strings.TrimSpace(string(ch))
	if trimmed == "" {
		return true
	}
	return false
}
