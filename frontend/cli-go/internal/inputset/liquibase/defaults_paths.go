package liquibase

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// defaultsFilePaths contains only the settings used for source collection.
// Original bytes remain the captured input; this adapter grants no connection
// or executable authority (search-path component amendment, section 2).
type defaultsFilePaths struct {
	changelogFile string
	searchPath    string
	searchKey     string
	duplicateMode string
}

// parseDefaultsFilePaths applies the admitted properties grammar, Java byte
// mapping for file-bearing values and first-nonempty alias precedence. It is
// CLI-owned: collection cannot import an engine internal package or invoke Java.
func parseDefaultsFilePaths(content []byte) (defaultsFilePaths, error) {
	properties := make(map[string]string)
	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var logical string
	continued := false
	for scanner.Scan() {
		line := scanner.Text()
		if !utf8.ValidString(line) {
			return defaultsFilePaths{}, fmt.Errorf("Liquibase properties are not UTF-8")
		}
		if continued {
			line = strings.TrimLeft(line, " \t\f")
		}
		logical += line
		backslashes := 0
		for i := len(logical) - 1; i >= 0 && logical[i] == '\\'; i-- {
			backslashes++
		}
		if backslashes%2 == 1 {
			logical = logical[:len(logical)-1]
			continued = true
			continue
		}
		continued = false
		line = strings.TrimLeft(logical, " \t\f")
		logical = ""
		if line == "" || line[0] == '#' || line[0] == '!' {
			continue
		}
		separator := len(line)
		escaped := false
		for i := 0; i < len(line); i++ {
			if escaped {
				escaped = false
				continue
			}
			if line[i] == '\\' {
				escaped = true
				continue
			}
			if strings.ContainsRune("=: \t\f", rune(line[i])) {
				separator = i
				break
			}
		}
		key, err := decodePathProperty(line[:separator])
		if err != nil || !allowedDefaultsKey(key) {
			return defaultsFilePaths{}, fmt.Errorf("unsupported or protected Liquibase property key")
		}
		value := ""
		if separator < len(line) {
			value = strings.TrimLeft(line[separator:], " \t\f")
			if len(value) > 0 && (value[0] == '=' || value[0] == ':') {
				value = value[1:]
			}
			value = strings.TrimLeft(value, " \t\f")
		}
		fileBearing := key == "searchPath" || key == "liquibase.searchPath" || strings.HasSuffix(key, ".changelogFile") || strings.HasSuffix(key, ".changeLogFile") || key == "changelogFile" || key == "changeLogFile"
		if fileBearing {
			var mapped strings.Builder
			for _, b := range []byte(value) {
				mapped.WriteRune(rune(b))
			}
			value = mapped.String()
		}
		value, err = decodePathProperty(value)
		if err != nil {
			return defaultsFilePaths{}, err
		}
		if fileBearing {
			value = asciiTrim(value)
		}
		properties[key] = value
	}
	if err := scanner.Err(); err != nil {
		return defaultsFilePaths{}, err
	}
	if continued {
		return defaultsFilePaths{}, fmt.Errorf("unfinished Liquibase property continuation")
	}
	first := func(keys ...string) string {
		for _, key := range keys {
			if properties[key] != "" {
				return properties[key]
			}
		}
		return ""
	}
	searchKey := ""
	for _, key := range []string{"liquibase.searchPath", "searchPath"} {
		if properties[key] != "" {
			searchKey = key
			break
		}
	}
	return defaultsFilePaths{
		searchKey:     searchKey,
		searchPath:    first("liquibase.searchPath", "searchPath"),
		changelogFile: first("liquibase.command.changelogFile", "liquibase.command.changeLogFile", "liquibase.changelogFile", "liquibase.changeLogFile", "changelogFile", "changeLogFile"),
		duplicateMode: strings.ToUpper(asciiTrim(first("liquibase.duplicateFileMode", "duplicateFileMode"))),
	}, nil
}

// allowedDefaultsKey preserves the admitted ASCII key grammar and rejects
// engine-owned connection/JDBC settings before collecting a partial closure.
func allowedDefaultsKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r) {
			continue
		}
		return false
	}
	key = strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(key), "liquibase.command."), "liquibase.")
	switch key {
	case "url", "username", "password", "driver", "classpath", "referenceurl", "referenceusername", "referencepassword", "referencedriver":
		return false
	}
	return true
}

// decodePathProperty supports the same bounded escape grammar as admission;
// malformed or unsupported escapes fail instead of changing resource meaning.
func decodePathProperty(value string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '\\' {
			out.WriteByte(value[i])
			continue
		}
		i++
		if i == len(value) {
			return "", fmt.Errorf("trailing Liquibase property escape")
		}
		switch value[i] {
		case '\\', '=', ':', ' ', '#', '!':
			out.WriteByte(value[i])
		case 't':
			out.WriteByte('\t')
		case 'r':
			out.WriteByte('\r')
		case 'n':
			out.WriteByte('\n')
		case 'f':
			out.WriteByte('\f')
		case 'u':
			if i+4 >= len(value) {
				return "", fmt.Errorf("short Unicode property escape")
			}
			code, err := strconv.ParseUint(value[i+1:i+5], 16, 16)
			if err != nil || code >= 0xD800 && code <= 0xDFFF {
				return "", fmt.Errorf("invalid Unicode property escape")
			}
			out.WriteRune(rune(code))
			i += 4
		default:
			return "", fmt.Errorf("unsupported Liquibase property escape")
		}
	}
	return out.String(), nil
}
