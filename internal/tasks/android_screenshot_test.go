package tasks

import "testing"

func TestSafeFileToken(t *testing.T) {
	cases := map[string]string{
		"192.168.1.5:5555": "192-168-1-5-5555",
		"R58M123ABC":       "R58M123ABC",
		"emulator-5554":    "emulator-5554",
		"a b/c":            "a-b-c",
	}
	for in, want := range cases {
		if got := safeFileToken(in); got != want {
			t.Errorf("safeFileToken(%q) = %q, esperaba %q", in, got, want)
		}
	}
}

func TestHumanBytes(t *testing.T) {
	cases := map[int]string{
		512:           "512 B",
		1024:          "1.0 KB",
		1536:          "1.5 KB",
		1048576:       "1.0 MB",
		2_500_000:     "2.4 MB",
		1_073_741_824: "1.0 GB",
	}
	for in, want := range cases {
		if got := humanBytes(in); got != want {
			t.Errorf("humanBytes(%d) = %q, esperaba %q", in, got, want)
		}
	}
}
