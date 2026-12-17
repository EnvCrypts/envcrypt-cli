package cryptoutils

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/joho/godotenv"
)

const envHeader = "# envcrypt env v2\n"

func ParseEnv(raw []byte) (map[string]string, error) {
	env, err := godotenv.UnmarshalBytes(raw)
	if err != nil {
		return nil, err
	}

	return env, nil
}

func EncodeEnv(env map[string]string) ([]byte, error) {
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(env)) {
		line, err := encodeEnvLine(key, env[key])
		if err != nil {
			return nil, err
		}
		b.WriteString(line)
	}

	return []byte(b.String()), nil
}

func encodeEnvLine(key, value string) (string, error) {
	escaped, err := godotenv.Marshal(map[string]string{key: value})
	if err != nil {
		return "", err
	}

	lines := []string{escaped, key + "='" + value + "'", key + "=" + value, key + "=" + strings.ReplaceAll(value, "$", `\$`)}
	if strings.ContainsAny(value, "\\\"!$`") {
		lines[0], lines[1] = lines[1], lines[0]
	}

	for _, line := range lines {
		parsed, err := ParseEnv([]byte(line + "\n"))
		if err == nil && maps.Equal(parsed, map[string]string{key: value}) {
			return line + "\n", nil
		}
	}

	return "", fmt.Errorf("the value of %s can't be written to an env file, try encoding it as base64", key)
}

func CompressEnv(data []byte) ([]byte, error) {
	var buf bytes.Buffer

	gw := gzip.NewWriter(&buf)
	if _, err := gw.Write(data); err != nil {
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func DecompressEnv(data []byte) ([]byte, error) {
	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gr.Close()

	return io.ReadAll(gr)
}

func PrepareEnvForStorage(parsed map[string]string) ([]byte, error) {
	encoded, err := EncodeEnv(parsed)
	if err != nil {
		return nil, err
	}

	compressed, err := CompressEnv(append([]byte(envHeader), encoded...))
	if err != nil {
		return nil, errors.New("could not compress env")
	}

	return compressed, nil
}

func ReadCompressedEnv(data []byte) (map[string]string, error) {
	decompressed, err := DecompressEnv(data)
	if err != nil {
		return nil, errors.New("could not decompress env")
	}

	if bytes.HasPrefix(decompressed, []byte(envHeader)) {
		return ParseEnv(decompressed)
	}

	return parseRawEnv(decompressed)
}

func parseRawEnv(raw []byte) (map[string]string, error) {
	env := make(map[string]string)
	lastKey := ""
	for line := range strings.Lines(string(raw)) {
		key, value, found := strings.Cut(strings.TrimSuffix(line, "\n"), "=")
		if !found || key <= lastKey {
			return nil, errors.New("a multi-line value was stored by an older envcrypt and can't be read, push it again")
		}
		env[key] = value
		lastKey = key
	}

	return env, nil
}

type DiffingResult struct {
	Added    []string `json:"added"`
	Removed  []string `json:"removed"`
	Modified []string `json:"modified"`
}

func DiffEnvVersions(oldVersion, newVersion map[string]string) DiffingResult {

	var Added, Removed, Modified []string

	for key, val := range newVersion {
		if _, exists := oldVersion[key]; !exists {
			Added = append(Added, key)
		} else {
			if val != oldVersion[key] {
				Modified = append(Modified, key)
			}
		}
	}
	for key := range oldVersion {
		if _, exists := newVersion[key]; !exists {
			Removed = append(Removed, key)
		}
	}

	slices.Sort(Added)
	slices.Sort(Removed)
	slices.Sort(Modified)

	return DiffingResult{Added: Added, Removed: Removed, Modified: Modified}
}
