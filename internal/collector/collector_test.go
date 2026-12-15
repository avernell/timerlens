package collector

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

type fake struct {
	calls [][]string
	data  []string
	errAt int
}

func (f *fake) Run(_ context.Context, a ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{}, a...))
	i := len(f.calls) - 1
	if f.errAt == i+1 {
		return nil, errors.New("unavailable")
	}
	if i >= len(f.data) {
		return nil, errors.New("unexpected call")
	}
	return []byte(f.data[i]), nil
}
func TestCollection(t *testing.T) {
	f := &fake{data: []string{"Id=x.timer\nLoadState=loaded\nUnit=custom.service\n", "Id=custom.service\nLoadState=loaded\nActiveState=inactive\n"}}
	s, e := Collect(context.Background(), f, true, "x.timer")
	if e != nil || s.Target != "custom.service" || s.TargetProperties["ActiveState"] != "inactive" {
		t.Fatalf("%+v %v", s, e)
	}
	if len(f.calls) != 2 {
		t.Fatal(f.calls)
	}
	for _, a := range f.calls {
		if !reflect.DeepEqual(a[:4], []string{"--no-pager", "--no-ask-password", "--user", "show"}) || a[len(a)-2] != "--" {
			t.Fatal(a)
		}
	}
}
func TestUnavailable(t *testing.T) {
	t.Run("manager", func(t *testing.T) {
		f := &fake{errAt: 1}
		_, e := Collect(context.Background(), f, false, "x.timer")
		if e == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("target", func(t *testing.T) {
		f := &fake{data: []string{"Id=x.timer\nLoadState=loaded\nUnit=x.service\n"}, errAt: 2}
		s, e := Collect(context.Background(), f, false, "x.timer")
		if e != nil || len(s.Warnings) != 1 || s.TargetProperties != nil {
			t.Fatalf("%+v %v", s, e)
		}
	})
}
func TestLiteralNames(t *testing.T) {
	for _, n := range []string{"--help", "*.timer", "a b.timer", "/tmp/a.timer", "a[1].timer", "-x.timer", "a\n.timer", strings.Repeat("a", 256) + ".timer"} {
		t.Run(n, func(t *testing.T) {
			f := &fake{}
			_, e := Collect(context.Background(), f, false, n)
			if e == nil || len(f.calls) != 0 {
				t.Fatalf("accepted %q", n)
			}
		})
	}
	for _, n := range []string{"backup.timer", "foo@bar.timer", `foo\x2dbar.timer`} {
		if !ValidUnit(n) {
			t.Errorf("rejected %s", n)
		}
	}
}
func TestParse(t *testing.T) {
	p := parse([]byte("Id=x.timer\nBad line\nX=a=b\nEmpty=\n"))
	if p["X"] != "a=b" || !p.Is("Empty", "") || p.Is("Unknown", "") {
		t.Fatal(p)
	}
}
