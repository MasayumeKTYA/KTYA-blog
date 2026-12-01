package mailer

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"strings"

	"main/pkg/config"
)

// SendMail 通过 SMTP 发送 HTML 邮件
// 端口 465 走隐式 SSL，端口 587 走 STARTTLS
func SendMail(to, subject, htmlBody string) error {
	cfg := config.Get().Email
	if cfg.Host == "" || cfg.Username == "" {
		return fmt.Errorf("email config not initialized")
	}

	auth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	msg := buildMessage(cfg.Username, cfg.FromName, to, subject, htmlBody)

	if cfg.Port == 465 {
		return sendOverSSL(addr, cfg.Host, auth, cfg.Username, []string{to}, msg)
	}
	return smtp.SendMail(addr, auth, cfg.Username, []string{to}, msg)
}

func buildMessage(from, fromName, to, subject, htmlBody string) []byte {
	// 中文主题需要 MIME B 编码，否则乱码
	encodedSubject := "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?="
	fromHeader := from
	if fromName != "" {
		encodedName := "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(fromName)) + "?="
		fromHeader = fmt.Sprintf("%s <%s>", encodedName, from)
	}

	content := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + to,
		"Subject: " + encodedSubject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		htmlBody,
	}, "\r\n")

	return []byte(content)
}

// sendOverSSL 处理 465 端口的隐式 TLS 连接（标准库 SendMail 不支持）
func sendOverSSL(addr, host string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return fmt.Errorf("failed to connect smtp server: %w", err)
	}
	defer conn.Close()

	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("failed to create smtp client: %w", err)
	}
	defer c.Close()

	if err = c.Hello(host); err != nil {
		return fmt.Errorf("failed to say hello: %w", err)
	}

	if ok, _ := c.Extension("AUTH"); ok {
		if err = c.Auth(auth); err != nil {
			return fmt.Errorf("smtp auth failed: %w", err)
		}
	}

	if err = c.Mail(from); err != nil {
		return fmt.Errorf("failed to set mail from: %w", err)
	}
	for _, rcpt := range to {
		if err = c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("failed to set rcpt to: %w", err)
		}
	}

	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("failed to open data writer: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return c.Quit()
}
