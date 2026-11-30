package misc

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

//----------------------------------------------------------------------------------------------------------------------------//

const (
	DefaultEnvFile = ".env"
)

// LoadEnv -- loads environment variables from the file (".env" if fileName is empty).
//
// Syntax (a subset of bash, so the same files can be sourced by shell scripts):
//
//	NAME=value                plain assignment, overwrites the current value
//	NAME="value" / 'value'    quotes are removed, the value is stored as is
//	NAME=${OTHER-default}     value of OTHER if it is set, otherwise default
//	NAME=${OTHER:-default}    value of OTHER if it is set and not empty, otherwise default
//	# comment                 at the line start or after a whitespace outside of quotes and ${...}
//	NAME=(...) / NAME=$(...)  may be continued on the following lines up to the closing bracket
//
// References like ${OTHER} inside values (including defaults) are NOT expanded here,
// they are expanded later by the config preprocessor. NAME=${NAME-default} therefore
// means "set NAME to default if it is not set yet".
//
// A missing default file is not an error. Any other open error (for example permission denied)
// is returned, errors.Is(err, fs.ErrNotExist) / errors.Is(err, fs.ErrPermission) may be used to classify it.
func LoadEnv(fileName string) (e error) {
	if fileName == "" {
		fileName = DefaultEnvFile
	}

	f, err := os.OpenFile(fileName, os.O_RDONLY, 0)
	if err != nil {
		if fileName == DefaultEnvFile && errors.Is(err, fs.ErrNotExist) {
			return nil
		}

		return err
	}

	n := 0
	msg := ""
	src := ""

	defer func() {
		f.Close()
		if msg != "" {
			e = fmt.Errorf("%s: %s in line %d (%s)", fileName, msg, n, strings.TrimSpace(src))
		}
	}()

	fb := bufio.NewReader(f)

	eos := byte('\n')
	k := ""
	v := ""

	for {
		src, err = fb.ReadString(eos)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return fmt.Errorf("%s: %w", fileName, err)
			}
			if src == "" {
				return nil
			}
			// the last line without a trailing newline -- process it as well
		}

		n++

		s := strings.TrimSpace(stripEnvComment(src))
		if s == "" {
			if err != nil {
				return nil
			}
			continue
		}

		if k == "" {
			if !strings.Contains(s, "=") {
				if err != nil {
					return nil
				}
				continue
			}

			sp := strings.SplitN(s, "=", 2)
			k = strings.TrimSpace(sp[0])
			v = strings.TrimSpace(sp[1])

			if len(k) == 0 {
				msg = "Empty name"
				return
			}

			ln := len(v)
			quote := byte(0)

			if ln >= 2 && (v[0] == '"' || v[0] == '\'') {
				if v[ln-1] != v[0] {
					msg = "Unclosed quotes"
					return
				}

				quote = v[0]
				v = v[1 : ln-1]
				ln = len(v)
			}

			if ln > 0 &&
				(v[0] == '(' ||
					(len(v) > 1 && v[0] == '$' && v[1] == '(')) &&
				v[ln-1] != ')' {
				if err != nil {
					// unclosed list at the end of file -- as before, ignored
					return nil
				}
				continue
			}

			if quote != '\'' {
				if name, colon, def, ok := parseEnvDefault(v); ok {
					cur, exists := os.LookupEnv(name)
					if exists && (!colon || cur != "") {
						v = cur
					} else {
						v = def
					}
				}
			}

			os.Setenv(k, v)
			k = ""
			if err != nil {
				return nil
			}
			continue
		}

		v += " " + s

		if s[len(s)-1] != ')' {
			if err != nil {
				return nil
			}
			continue
		}

		os.Setenv(k, v)
		k = ""

		if err != nil {
			return nil
		}
	}
}

//----------------------------------------------------------------------------------------------------------------------------//

// stripEnvComment -- removes a comment: # at the line start or after a whitespace, outside of quotes and ${...}
func stripEnvComment(s string) string {
	quote := byte(0)
	depth := 0

	for i := 0; i < len(s); i++ {
		c := s[i]

		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}

		case c == '\'' || c == '"':
			quote = c

		case c == '$' && i+1 < len(s) && s[i+1] == '{':
			depth++
			i++

		case c == '}' && depth > 0:
			depth--

		case c == '#' && depth == 0 && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return s[:i]
		}
	}

	return s
}

//----------------------------------------------------------------------------------------------------------------------------//

// parseEnvDefault -- recognizes a value that is entirely ${NAME-default} or ${NAME:-default}
func parseEnvDefault(v string) (name string, colon bool, def string, ok bool) {
	if !strings.HasPrefix(v, "${") || !strings.HasSuffix(v, "}") {
		return
	}

	i := 2
	for i < len(v) && isEnvNameChar(v[i], i == 2) {
		i++
	}

	if i == 2 {
		return
	}

	name = v[2:i]

	switch {
	case strings.HasPrefix(v[i:], ":-"):
		colon = true
		i += 2
	case strings.HasPrefix(v[i:], "-"):
		i++
	default:
		return
	}

	// the brace opened by "${" must be closed by the last character
	depth := 1
	for j := i; j < len(v); j++ {
		switch v[j] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 && j != len(v)-1 {
				return
			}
		}
	}

	if depth != 0 {
		return
	}

	def = v[i : len(v)-1]

	if ln := len(def); ln >= 2 && (def[0] == '"' || def[0] == '\'') && def[ln-1] == def[0] {
		def = def[1 : ln-1]
	}

	ok = true
	return
}

func isEnvNameChar(c byte, first bool) bool {
	return c == '_' ||
		(c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(!first && c >= '0' && c <= '9')
}

//----------------------------------------------------------------------------------------------------------------------------//
