package main

import (
	"strings"
	"testing"
)

func TestRunPrintsAddresses(t *testing.T) {
	for _, test := range []struct {
		args string
		want string
	}{
		{"192.0.2.12/24", "192.0.2.13\n"},
		{"--count 3 --step 2 --mask 192.0.2.12/24", "192.0.2.14/24\n192.0.2.16/24\n192.0.2.18/24\n"},
		{"-c 2 -s 2 -m 2001:db8::fe/64", "2001:db8::100/64\n2001:db8::102/64\n"},
		{"-m 192.0.2.12/024", "192.0.2.13/24\n"},
		{"-m 192.0.2.12/0", "192.0.2.13/0\n"},
	} {
		t.Run(test.args, func(t *testing.T) {
			got := runSuccessfully(t, test.args)
			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	output := runSuccessfully(t, "--help")

	for _, text := range []string{"<address/prefix>", "next-ip 192.0.2.12/24", "--version"} {
		if !strings.Contains(output, text) {
			t.Errorf("help is missing %q", text)
		}
	}
}

func TestRunVersion(t *testing.T) {
	output := runSuccessfully(t, "--version")

	if fields := strings.Fields(output); len(fields) != 2 || fields[0] != "next-ip" {
		t.Errorf("expected next-ip followed by the version, got %q", output)
	}
}

func TestRunErrors(t *testing.T) {
	for _, test := range []struct {
		args    string
		status  int
		message string
	}{
		{"--mask 192.0.2.12", 1, "192.0.2.12/24"},
		{"192.0.2.12/24 -m", 1, "place options before"},
		{"--count 2 192.0.2.254/24", 1, "out of subnet"},
		{"--count many 192.0.2.12/24", 2, "--help"},
	} {
		t.Run(test.args, func(t *testing.T) {
			var stdout strings.Builder

			status, err := run(strings.Fields(test.args), &stdout)

			if status != test.status || stdout.Len() != 0 || err == nil || !strings.Contains(err.Error(), test.message) {
				t.Errorf("got exit %d, stdout %q, error %v", status, stdout.String(), err)
			}
		})
	}
}

func runSuccessfully(t *testing.T, args string) string {
	t.Helper()
	var stdout strings.Builder

	status, err := run(strings.Fields(args), &stdout)

	if status != 0 || err != nil {
		t.Fatalf("got exit %d, error %v", status, err)
	}
	return stdout.String()
}
