package mailer

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"strings"
	"testing"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

// smtpServer accepts one email and returns its envelope and data.
func smtpServer(t *testing.T, rcptReply string) (config.SMTP, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { l.Close() })
	received := make(chan string, 1)
	go func() {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var all strings.Builder
		fmt.Fprint(conn, "220 test\r\n")
		data := false
		for s := bufio.NewScanner(conn); s.Scan(); {
			line := s.Text()
			all.WriteString(line + "\r\n")
			switch {
			case data && line == ".":
				data = false
				fmt.Fprint(conn, "250 ok\r\n")
				received <- all.String()
			case data:
			case strings.HasPrefix(line, "RCPT"):
				fmt.Fprint(conn, rcptReply+"\r\n")
			case line == "DATA":
				data = true
				fmt.Fprint(conn, "354 go\r\n")
			default:
				fmt.Fprint(conn, "250 ok\r\n")
			}
		}
	}()
	addr := l.Addr().(*net.TCPAddr)
	return config.SMTP{Host: "127.0.0.1", Port: addr.Port, From: "no-reply@serpinedu.local"}, received
}

func TestSendDeliversRussianText(t *testing.T) {
	cfg, received := smtpServer(t, "250 ok")
	msg := Message{
		To:      "student@example.com",
		Subject: "Подтвердите email в SerpinEdu",
		Text:    "Здравствуйте!\n\nhttp://localhost:3000/ru/confirm-email?token=" + strings.Repeat("a", 60) + "\n",
	}
	if err := New(cfg).Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}

	envelope, data, _ := strings.Cut(<-received, "DATA\r\n")
	if !strings.Contains(envelope, "MAIL FROM:<no-reply@serpinedu.local>") || !strings.Contains(envelope, "RCPT TO:<student@example.com>") {
		t.Errorf("envelope %q", envelope)
	}
	got, err := mail.ReadMessage(strings.NewReader(strings.TrimSuffix(data, ".\r\n")))
	if err != nil {
		t.Fatalf("read the email: %v", err)
	}
	subject, err := (&mime.WordDecoder{}).DecodeHeader(got.Header.Get("Subject"))
	if err != nil || subject != msg.Subject {
		t.Errorf("subject %q, %v", subject, err)
	}
	text, err := io.ReadAll(quotedprintable.NewReader(got.Body))
	if err != nil || strings.ReplaceAll(string(text), "\r\n", "\n") != msg.Text {
		t.Errorf("text %q, %v", text, err)
	}
	if _, err := got.Header.Date(); err != nil || got.Header.Get("Message-Id") == "" {
		t.Errorf("headers %v, %v", got.Header, err)
	}
}

func TestSendReportsErrors(t *testing.T) {
	refused, _ := smtpServer(t, "550 no such user")
	msg := Message{To: "student@example.com", Subject: "s", Text: "t"}
	if err := New(refused).Send(context.Background(), msg); err == nil || !strings.Contains(err.Error(), "550") {
		t.Errorf("refused recipient: %v", err)
	}
	if err := New(config.SMTP{Host: "127.0.0.1", Port: 1, From: "a@example.com"}).Send(context.Background(), msg); err == nil {
		t.Error("no server: expected an error")
	}
}

func TestSendRefusesHeaderInjection(t *testing.T) {
	m := New(config.SMTP{Host: "127.0.0.1", Port: 1, From: "a@example.com"})
	for _, to := range []string{"", "b@example.com\r\nBcc: c@example.com", "Name <b@example.com>"} {
		if err := m.Send(context.Background(), Message{To: to}); err == nil || !strings.Contains(err.Error(), "invalid address") {
			t.Errorf("to %q: %v", to, err)
		}
	}
}
