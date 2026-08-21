package mariadriver

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Connect ends the process with log.Fatalln when the connection fails, so the
// failure path has to be exercised in a subprocess.
func TestConnectReportsErrorInsteadOfPanicking(t *testing.T) {
	if os.Getenv("MARIADRIVER_FAILURE_CASE") == "1" {
		New(Config{
			User:         "u",
			Pass:         "p",
			Host:         "127.0.0.1",
			Port:         "1", // nothing listens here
			DatabaseName: "db",
			Loc:          "Asia%2FBangkok",
		}).Connect()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestConnectReportsErrorInsteadOfPanicking")
	cmd.Env = append(os.Environ(), "MARIADRIVER_FAILURE_CASE=1")
	out, err := cmd.CombinedOutput()
	output := string(out)

	if err == nil {
		t.Fatalf("Connect returned successfully against an unreachable host:\n%s", output)
	}
	if strings.Contains(output, "nil pointer dereference") {
		t.Errorf("Connect dereferenced the nil connection instead of reporting the error:\n%s", output)
	}
	if !strings.Contains(output, "connection refused") {
		t.Errorf("the underlying connection error never reached the log:\n%s", output)
	}
}
