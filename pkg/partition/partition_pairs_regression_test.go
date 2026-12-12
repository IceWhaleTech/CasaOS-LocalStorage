package partition

import (
	"reflect"
	"testing"
)

func TestParsePairsQuotedValues(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  map[string]string
	}{
		{"spaces and equals", `MODEL="Virtual Disk" LABEL="backup=2026" NAME="sda1"`, map[string]string{"MODEL": "Virtual Disk", "LABEL": "backup=2026", "NAME": "sda1"}},
		{"empty and escaped", `LABEL="" VENDOR="a\x20b"`, map[string]string{"LABEL": "", "VENDOR": `a\x20b`}},
		{"unquoted and invalid fields", "\tINVALID NAME=sda1\t=ignored", map[string]string{"NAME": "sda1"}},
		{"unterminated quote", `NAME="sda1" LABEL="bad`, map[string]string{"NAME": "sda1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parsePairs([]byte(tc.input)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parsePairs(%q) = %#v; want %#v", tc.input, got, tc.want)
			}
		})
	}
}
