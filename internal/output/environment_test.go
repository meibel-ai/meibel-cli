package output

import "testing"

func TestEnvironmentName(t *testing.T) {
	const prod = "https://api.meibel.ai/v2"
	for _, c := range []struct{ base, want string }{
		{"", ""},
		{prod, ""},
		{prod + "/", ""},
		{"https://api.dev.meibel.ai/v2", "dev"},
		{"https://api.staging.meibel.ai/v2", "staging"},
		{"http://localhost:8080/v2", "local"},
		{"http://127.0.0.1:8080", "local"},
		{"https://gateway.example.com/v2", "gateway.example.com"},
		{"https://api.eu.dev.meibel.ai/v2", "api.eu.dev.meibel.ai"},
	} {
		if got := EnvironmentName(c.base, prod); got != c.want {
			t.Errorf("EnvironmentName(%q) = %q, want %q", c.base, got, c.want)
		}
	}
}
