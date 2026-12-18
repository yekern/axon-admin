package cron

import (
	"context"
	"testing"
)

func TestNormalizeExpression(t *testing.T) {
	got, aerr := normalizeExpression("*/5 * * * *")
	if aerr != nil || got != "0 */5 * * * *" {
		t.Fatalf("5-field normalize = %q err=%+v", got, aerr)
	}
	got, aerr = normalizeExpression("@every 2s")
	if aerr != nil || got != "@every 2s" {
		t.Fatalf("@every normalize = %q err=%+v", got, aerr)
	}
	if _, aerr := normalizeExpression("99 * * * *"); aerr == nil {
		t.Fatal("invalid expression should fail")
	}
	if _, aerr := normalizeExpression("* * *"); aerr == nil {
		t.Fatal("short expression should fail")
	}
}

func TestNormalizeTask(t *testing.T) {
	s := &Service{actions: map[string]Action{
		"system.cleanup_temp": {Name: "system.cleanup_temp", Desc: "desc"},
	}}
	row, aerr := s.normalizeTask(context.Background(), TaskInput{
		Name: "http task", Expression: "* * * * * *", Executor: "http",
		TargetUrl: "http://127.0.0.1:1/ok", Method: "POST", Headers: `{"X-Test":"1"}`,
		Body: "hello", Timeout: 5, Status: "Y",
	}, nil)
	if aerr != nil {
		t.Fatalf("valid http task rejected: %+v", aerr)
	}
	if row.Expression != "* * * * * *" || row.NextRunAt == 0 || row.Method != "POST" {
		t.Fatalf("unexpected row: %+v", row)
	}
	if _, aerr := s.normalizeTask(context.Background(), TaskInput{Name: "bad url", Expression: "* * * * * *", Executor: "http", TargetUrl: "ftp://x"}, nil); aerr == nil {
		t.Fatal("non-http URL should fail")
	}
	if _, aerr := s.normalizeTask(context.Background(), TaskInput{Name: "bad header", Expression: "* * * * * *", Executor: "http", TargetUrl: "http://x", Headers: "[]"}, nil); aerr == nil {
		t.Fatal("non-object headers should fail")
	}
	if _, aerr := s.normalizeTask(context.Background(), TaskInput{Name: "bad action", Expression: "* * * * * *", Executor: "internal", Action: "nope"}, nil); aerr == nil {
		t.Fatal("unknown internal action should fail")
	}
	internalRow, aerr := s.normalizeTask(context.Background(), TaskInput{Name: "internal task", Expression: "* * * * * *", Executor: "internal", Action: "system.cleanup_temp", Status: "N"}, nil)
	if aerr != nil || internalRow.TargetUrl != "" || internalRow.NextRunAt != 0 {
		t.Fatalf("internal task=%+v err=%+v", internalRow, aerr)
	}
}
