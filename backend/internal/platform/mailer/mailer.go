// Package mailer sends plain text emails over SMTP.
package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/Adiilkwz/SerpinEdu/backend/internal/platform/config"
)

const sendTimeout = 20 * time.Second

type Message struct {
	To      string
	Subject string
	Text    string
}

// Mailer sends emails without a login and without TLS, which is enough for Mailpit. A real
// mail service needs both before the system is deployed.
type Mailer struct {
	host string
	addr string
	from string
	now  func() time.Time
}

func New(cfg config.SMTP) *Mailer {
	return &Mailer{host: cfg.Host, addr: net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)), from: cfg.From, now: time.Now}
}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	data, err := m.encode(msg)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", m.addr)
	if err != nil {
		return fmt.Errorf("mailer: connect: %w", err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("mailer: set the deadline: %w", err)
	}

	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return fmt.Errorf("mailer: greeting: %w", err)
	}
	if err := client.Mail(m.from); err != nil {
		return fmt.Errorf("mailer: sender: %w", err)
	}
	if err := client.Rcpt(msg.To); err != nil {
		return fmt.Errorf("mailer: recipient: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	// The server has accepted the email. An error of QUIT must not send it again.
	_ = client.Quit()
	return nil
}

func (m *Mailer) encode(msg Message) ([]byte, error) {
	// A line break in an address would let its owner add headers to the email.
	for _, address := range []string{m.from, msg.To} {
		if a, err := mail.ParseAddress(address); err != nil || a.Address != address {
			return nil, fmt.Errorf("mailer: invalid address")
		}
	}

	var b bytes.Buffer
	_, domain, _ := strings.Cut(m.from, "@")
	for _, h := range [][2]string{
		{"From", m.from},
		{"To", msg.To},
		{"Subject", mime.BEncoding.Encode("utf-8", msg.Subject)},
		{"Date", m.now().Format(time.RFC1123Z)},
		{"Message-ID", "<" + rand.Text() + "@" + domain + ">"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		fmt.Fprintf(&b, "%s: %s\r\n", h[0], h[1])
	}
	b.WriteString("\r\n")
	w := quotedprintable.NewWriter(&b)
	if _, err := w.Write([]byte(msg.Text)); err != nil {
		return nil, fmt.Errorf("mailer: text: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("mailer: text: %w", err)
	}
	return b.Bytes(), nil
}
