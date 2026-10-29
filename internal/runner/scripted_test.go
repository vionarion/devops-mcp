package runner

import (
	"context"
	"testing"
)

func TestScriptedMatchesFirstRule(t *testing.T) {
	s := Scripted{Rules: []Rule{
		{Name: "systemctl", ArgsContain: []string{"show", "nginx.service"}, Stdout: "nginx"},
		{Name: "systemctl", Stdout: "any"},
	}}
	if r, _ := s.Run(context.Background(), "systemctl", "show", "nginx.service", "--property=ActiveState"); r.Stdout != "nginx" {
		t.Errorf("got %q", r.Stdout)
	}
	if r, _ := s.Run(context.Background(), "systemctl", "show", "cron.service"); r.Stdout != "any" {
		t.Errorf("got %q", r.Stdout)
	}
	if r, _ := s.Run(context.Background(), "docker", "ps"); r.ExitCode == 0 {
		t.Error("expected unmatched command to fail")
	}
}
