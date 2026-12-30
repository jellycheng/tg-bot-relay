package utils

import "testing"

func TestIsHTTPURL(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{raw: "http://127.0.0.1:19090/hook", want: true},
		{raw: "https://bot.example.com/tgwebhook", want: true},
		{raw: "HTTPS://bot.example.com/hook", want: true},
		{raw: "ftp://bot.example.com/hook", want: false},
		{raw: "bot.example.com/hook", want: false},
		{raw: "http://", want: false},
		{raw: "", want: false},
	}
	for _, tc := range cases {
		if got := IsHTTPURL(tc.raw); got != tc.want {
			t.Fatalf("IsHTTPURL(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}
