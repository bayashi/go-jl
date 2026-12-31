package jl

import (
	"strings"
	"testing"

	"github.com/bayashi/actually"
)

func TestProcessNumbers(t *testing.T) {
	const nested = `{"trace_id":12345678901234567890,"msg":"{\"user_id\":9007199254740993}","amount":1.50}`
	const array = `[18446744073709551615,-0,-0.00,1.20E+003,1e-400,1e400,"1.50",true,null]`
	huge := strings.Repeat("9", 400)

	for _, tt := range []struct {
		name    string
		in      string
		options Options
		expect  string
	}{
		{"scalar", " 9007199254740993 ", Options{}, "9007199254740993"},
		{"array", array, Options{NoPrettify: true}, array},
		{"huge integer", huge, Options{NoPrettify: true}, huge},
		{"skip", nested, Options{Skip: len(nested) + 1}, nested},
		{"embedded array", `{"a":"[1.50,-0,9e+02]"}`, Options{NoPrettify: true}, `{"a":[1.50,-0,9e+02]}`},
		{"embedded object", nested, Options{}, `{
 "amount": 1.50,
 "msg": {
  "user_id": 9007199254740993
 },
 "trace_id": 12345678901234567890
}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Process(&tt.options, []byte(tt.in))
			actually.Got(err).Nil(t)
			actually.Got(string(got)).Expect(tt.expect).X().Same(t)
		})
	}
}

func TestProcessInvalidNumber(t *testing.T) {
	const in = `{"bad":1e}`
	got, err := Process(&Options{}, []byte(in))
	actually.Got(err).NotNil(t)
	actually.Got(string(got)).Expect(in).Same(t)
}
