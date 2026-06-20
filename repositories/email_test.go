package repositories

import (
	"strings"
	"testing"
)

func TestSMTPSender_SendFormat(t *testing.T) {
	sender := NewSMTPSender(SMTPConfig{
		Host: "smtp.example.com",
		Port: 587,
		From: "from@test.com",
	})

	err := sender.Send("to@test.com", "Subject Here", "<p>Body</p>")
	if err == nil {
		t.Fatal("expected connection error, got nil")
	}

	msg := err.Error()
	if !strings.Contains(msg, "smtp.example.com") {
		t.Error("error should mention the host")
	}
}

func TestBuildMessage(t *testing.T) {
	msg := buildMessage("from@test.com", "to@test.com", "Test Subject", "<p>Hello</p>")

	if !strings.Contains(msg, "From: from@test.com") {
		t.Error("missing From header")
	}
	if !strings.Contains(msg, "To: to@test.com") {
		t.Error("missing To header")
	}
	if !strings.Contains(msg, "Subject: Test Subject") {
		t.Error("missing Subject header")
	}
	if !strings.Contains(msg, "MIME-Version: 1.0") {
		t.Error("missing MIME-Version header")
	}
	if !strings.Contains(msg, "Content-Type: text/html") {
		t.Error("missing Content-Type header")
	}
	if !strings.Contains(msg, "<p>Hello</p>") {
		t.Error("missing body content")
	}
}
