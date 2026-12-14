package connection

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeSoftwareZip creates a software zip whose installer prints its
// arguments and exits with the given code.
func writeSoftwareZip(t *testing.T, path string, withInstaller bool, exitCode string) {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	files := map[string]string{"mavlink-device-agent_9.9.9_arm64.deb": "not a real deb"}
	if withInstaller {
		files["installer/install.sh"] = "#!/usr/bin/env bash\nprintf 'ARGS:%s\\n' \"$*\"\nexit " + exitCode + "\n"
	}
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runLauncher(t *testing.T, dir string, env []string, args ...string) (string, int) {
	t.Helper()
	script := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(script, dmLinkInstallScript, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run launcher: %v\n%s", err, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// The Pi launcher must unpack the software zip, run the installer that is
// inside it with --package-dir and the caller's arguments, return the
// installer's exit status and leave no temp directory behind.
func TestDMLinkLauncher(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}
	if os.Geteuid() != 0 {
		t.Skip("the launcher re-executes itself with sudo when not root")
	}

	tmpRoot := t.TempDir()
	env := []string{"TMPDIR=" + tmpRoot}
	assertNoLeftovers := func(t *testing.T) {
		t.Helper()
		left, _ := filepath.Glob(filepath.Join(tmpRoot, "mavlink-device-agent-package.*"))
		if len(left) != 0 {
			t.Fatalf("temp directories left behind: %v", left)
		}
	}

	t.Run("hands_over_with_arguments_and_exit_status", func(t *testing.T) {
		dir := t.TempDir()
		writeSoftwareZip(t, filepath.Join(dir, "mavlink-device-agent-9.9.9.zip"), true, "2")
		out, code := runLauncher(t, dir, env, "--install", "all", "--yes")
		if code != 2 {
			t.Fatalf("exit=%d, want the installer's 2\n%s", code, out)
		}
		want := "ARGS:--package-dir " + dir + " --install all --yes"
		if !strings.Contains(out, want) {
			t.Fatalf("installer arguments: want %q in\n%s", want, out)
		}
		assertNoLeftovers(t)
	})

	t.Run("extracts_with_python_when_unzip_is_missing", func(t *testing.T) {
		python, err := exec.LookPath("python3")
		if err != nil {
			t.Skip("python3 not available")
		}
		// A PATH holding only what the launcher needs, without unzip.
		bin := t.TempDir()
		for _, tool := range []string{"bash", "dirname", "basename", "mktemp", "rm"} {
			// System directories only: PATH may hold wrappers that need other tools.
			p := ""
			for _, dir := range []string{"/usr/bin", "/bin"} {
				if st, err := os.Stat(filepath.Join(dir, tool)); err == nil && !st.IsDir() {
					p = filepath.Join(dir, tool)
					break
				}
			}
			if p == "" {
				t.Skipf("%s not found in /usr/bin or /bin", tool)
			}
			if err := os.Symlink(p, filepath.Join(bin, tool)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(python, filepath.Join(bin, "python3")); err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		writeSoftwareZip(t, filepath.Join(dir, "mavlink-device-agent-9.9.9.zip"), true, "0")
		out, code := runLauncher(t, dir, append(env, "PATH="+bin), "--status")
		if code != 0 || !strings.Contains(out, "ARGS:--package-dir "+dir+" --status") {
			t.Fatalf("exit=%d\n%s", code, out)
		}
		assertNoLeftovers(t)
	})

	t.Run("no_software_zip", func(t *testing.T) {
		out, code := runLauncher(t, t.TempDir(), env)
		if code != 1 || !strings.Contains(out, "no mavlink-device-agent-*.zip") {
			t.Fatalf("exit=%d\n%s", code, out)
		}
	})

	t.Run("two_software_zips", func(t *testing.T) {
		dir := t.TempDir()
		writeSoftwareZip(t, filepath.Join(dir, "mavlink-device-agent-1.0.0.zip"), true, "0")
		writeSoftwareZip(t, filepath.Join(dir, "mavlink-device-agent-2.0.0.zip"), true, "0")
		out, code := runLauncher(t, dir, env)
		if code != 1 || !strings.Contains(out, "expected exactly one") {
			t.Fatalf("exit=%d\n%s", code, out)
		}
	})

	t.Run("software_older_than_the_unified_installer", func(t *testing.T) {
		dir := t.TempDir()
		writeSoftwareZip(t, filepath.Join(dir, "mavlink-device-agent-0.1.1.zip"), false, "0")
		out, code := runLauncher(t, dir, env)
		if code != 1 || !strings.Contains(out, "older than 0.2.0") {
			t.Fatalf("exit=%d\n%s", code, out)
		}
		assertNoLeftovers(t)
	})
}
