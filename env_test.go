package misc

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

//----------------------------------------------------------------------------------------------------------------------------//

func writeEnvFile(t *testing.T, dir string, name string, data string) string {
	t.Helper()
	fn := filepath.Join(dir, name)
	if err := os.WriteFile(fn, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return fn
}

// unsetEnv -- unsets variables for the test and restores them after it
func unsetEnv(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		t.Setenv(name, "") // registers the restore
		os.Unsetenv(name)
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

func TestLoadEnvSyntax(t *testing.T) {
	dir := t.TempDir()

	names := []string{
		"TE_PLAIN", "TE_HASH", "TE_COMMENT", "TE_SQ", "TE_DQ",
		"TE_SET", "TE_DEF_SET", "TE_DEF_UNSET", "TE_EMPTY", "TE_DEF_EMPTY", "TE_COLON_EMPTY",
		"TE_OTHER", "TE_FROM_OTHER", "TE_NESTED", "TE_SQ_DEF", "TE_NOT_WHOLE", "TE_DQ_DEF", "TE_QDEF", "TE_LAST",
	}
	unsetEnv(t, names...)

	t.Setenv("TE_SET", "from-env")
	t.Setenv("TE_EMPTY", "")

	fn := writeEnvFile(t, dir, "syntax.env", `# comment
TE_PLAIN=value
TE_HASH=http://host/path#frag
TE_COMMENT=val   # comment
TE_SQ='a ${X} # b'
TE_DQ="a ${X}"
TE_DEF_SET=${TE_SET-default}
TE_DEF_UNSET=${TE_DEF_UNSET-default value}
TE_DEF_EMPTY=${TE_EMPTY-default}
TE_COLON_EMPTY=${TE_EMPTY:-default}
TE_OTHER=other
TE_FROM_OTHER=${TE_OTHER-default}
TE_NESTED=${TE_NESTED-pg://${HOST}:${PORT-5432}/db}
TE_SQ_DEF='${TE_SQ_DEF-x}'
TE_NOT_WHOLE=${TE_NOT_WHOLE-x}y
TE_DQ_DEF="${TE_DQ_DEF-dq default}"
TE_QDEF=${TE_QDEF-'quoted default'}
TE_LAST=last`) // no trailing newline

	if err := LoadEnv(fn); err != nil {
		t.Fatal(err)
	}

	expected := map[string]string{
		"TE_PLAIN":       "value",
		"TE_HASH":        "http://host/path#frag",
		"TE_COMMENT":     "val",
		"TE_SQ":          "a ${X} # b",
		"TE_DQ":          "a ${X}",
		"TE_DEF_SET":     "from-env",
		"TE_DEF_UNSET":   "default value",
		"TE_DEF_EMPTY":   "",
		"TE_COLON_EMPTY": "default",
		"TE_FROM_OTHER":  "other",
		"TE_NESTED":      "pg://${HOST}:${PORT-5432}/db",
		"TE_SQ_DEF":      "${TE_SQ_DEF-x}",
		"TE_NOT_WHOLE":   "${TE_NOT_WHOLE-x}y",
		"TE_DQ_DEF":      "dq default",
		"TE_QDEF":        "quoted default",
		"TE_LAST":        "last",
	}

	for name, exp := range expected {
		v, exists := os.LookupEnv(name)
		if !exists {
			t.Errorf("%s: not set", name)
			continue
		}
		if v != exp {
			t.Errorf("%s: got %q, expected %q", name, v, exp)
		}
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

func TestLoadEnvErrors(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	// missing default file -- not an error
	if err := LoadEnv(""); err != nil {
		t.Errorf("missing default file: %v", err)
	}

	// missing explicit file
	err := LoadEnv(filepath.Join(dir, "missing.env"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing explicit file: got %v, expected ErrNotExist", err)
	}

	// unreadable default file -- an error, not silence
	if os.Geteuid() == 0 {
		t.Log("running as root, permission check skipped")
		return
	}

	writeEnvFile(t, dir, DefaultEnvFile, "TE_X=1\n")
	if err := os.Chmod(filepath.Join(dir, DefaultEnvFile), 0); err != nil {
		t.Fatal(err)
	}

	err = LoadEnv("")
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("unreadable default file: got %v, expected ErrPermission", err)
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

var reTestExpand = regexp.MustCompile(`\$\{([^}]+)\}`)

// testExpand -- expands ${NAME} like the config preprocessor does (iteratively, ___* are system variables)
func testExpand(s string) string {
	for range 32 {
		ns := reTestExpand.ReplaceAllStringFunc(s, func(m string) string {
			name := m[2 : len(m)-1]
			if strings.HasPrefix(name, "___") {
				return "<" + name + ">"
			}
			return os.Getenv(name)
		})
		if ns == s {
			break
		}
		s = ns
	}
	return s
}

// TestLoadEnvBash -- the chain .env -> .env-local -> layer -> template gives the same result in bash and in Go (+ config expansion)
func TestLoadEnvBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not found")
	}

	dir := t.TempDir()

	files := []string{
		writeEnvFile(t, dir, "e1.env", `# global overrides
TB_MULTI=true
TB_TOP=192.168.1.4
TB_SUFFIX=_env
TB_LOG=DEBUG
TB_EMPTY=
TB_URL=http://h/p#frag
TB_C=val   # comment
`),
		writeEnvFile(t, dir, "e2.env", `TB_SUFFIX=_local
TB_IDX=1
`),
		writeEnvFile(t, dir, "e3.env", `TB_PG=${TB_PG-${TB_TOP}:5000}
`),
		writeEnvFile(t, dir, "e4.env", `TB_PG=${TB_PG-postgres17:5432}
TB_SUFFIX=${TB_SUFFIX-}
TB_LOG=${TB_LOG-INFO}
TB_EMPTY=${TB_EMPTY-notempty}
TB_EMPTY2=${TB_EMPTY:-fallback}
TB_NEW=${TB_NEW-new default}
TB_Q="${TB_Q-quoted value}"
TB_APP='${___AppName}.${TB_IDX}'
TB_DSN=${TB_DSN-pg://core@${TB_PG}/dict${TB_SUFFIX}?application_name=${TB_APP}}
TB_PLAIN=x${TB_SUFFIX}y`),
	}

	names := []string{
		"TB_MULTI", "TB_TOP", "TB_SUFFIX", "TB_LOG", "TB_EMPTY", "TB_URL", "TB_C", "TB_IDX",
		"TB_PG", "TB_EMPTY2", "TB_NEW", "TB_Q", "TB_APP", "TB_DSN", "TB_PLAIN",
	}
	unsetEnv(t, names...)

	script := "set -ae\n"
	for _, fn := range files {
		script += ". '" + fn + "'\n"
	}
	script += `for n in ` + strings.Join(names, " ") + `; do printf '%s\0%s\0' "$n" "${!n}"; done` + "\n"

	cmd := exec.Command(bash, "-c", script)
	cmd.Env = []string{}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash: %v", err)
	}

	bashEnv := map[string]string{}
	parts := bytes.Split(out, []byte{0})
	for i := 0; i+1 < len(parts); i += 2 {
		bashEnv[string(parts[i])] = string(parts[i+1])
	}

	for _, fn := range files {
		if err := LoadEnv(fn); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range names {
		b, bExists := bashEnv[name]
		g, gExists := os.LookupEnv(name)
		if !bExists || !gExists {
			t.Errorf("%s: bash exists=%v, go exists=%v", name, bExists, gExists)
			continue
		}

		be := testExpand(b)
		ge := testExpand(g)
		if be != ge {
			t.Errorf("%s: bash %q, go %q (raw %q)", name, be, ge, g)
		}
	}

	// the key cases explicitly
	if v := testExpand(os.Getenv("TB_DSN")); v != "pg://core@192.168.1.4:5000/dict_local?application_name=<___AppName>.1" {
		t.Errorf("TB_DSN: %q", v)
	}
	if v := os.Getenv("TB_LOG"); v != "DEBUG" {
		t.Errorf("TB_LOG: %q", v)
	}
	if v, exists := os.LookupEnv("TB_EMPTY"); !exists || v != "" {
		t.Errorf("TB_EMPTY: %q (exists=%v)", v, exists)
	}
}

//----------------------------------------------------------------------------------------------------------------------------//
