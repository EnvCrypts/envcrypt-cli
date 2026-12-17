package cryptoutils

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvUtils(t *testing.T) {
	t.Run("ParseEnv", func(t *testing.T) {
		raw := []byte("KEY1=value1\nKEY2=value2\n")
		env, err := ParseEnv(raw)
		require.NoError(t, err)
		assert.Equal(t, "value1", env["KEY1"])
		assert.Equal(t, "value2", env["KEY2"])

		_, err = ParseEnv([]byte("KEY1=value1\nMALFORMED_ENTRY\n"))
		require.Error(t, err)
	})

	t.Run("EncodeAndNormalizeEnv", func(t *testing.T) {
		env := map[string]string{"KEY1": "VAL1", "KEY2": "VAL2"}
		encoded, err := EncodeEnv(env)
		require.NoError(t, err)
		assert.Equal(t, "KEY1=\"VAL1\"\nKEY2=\"VAL2\"\n", string(encoded))

		values := []string{
			"", "42", "-7", "007123", "+15551234567", "1234567890123456789012345", "pa$$w0rd$HOME", "pa$5word", "${HOME}", `a\$b`,
			"abc #def", "#abc", " padded ", `say "hi"`, `"quoted"`, `'quoted'`, "it's", `it's "x"`, "it's $HOME", `C:\new\table`, `abc\`,
			"a=b=c", "postgres://u:p%40ss@host:5432/db?sslmode=disable", `{"a":"$x","b":"${y}"}`, "wow!`x`", "日本語 ✓",
			"-----BEGIN KEY-----\nMIIEow==\n-----END KEY-----\n", "line1\r\nline2", "line1\n$HOME 'x'",
		}
		want := make(map[string]string)
		for i, value := range values {
			want[fmt.Sprintf("KEY_%02d", i)] = value
		}

		encoded, err = EncodeEnv(want)
		require.NoError(t, err)
		parsed, err := ParseEnv(encoded)
		require.NoError(t, err)
		assert.Equal(t, want, parsed)

		stored, err := PrepareEnvForStorage(want)
		require.NoError(t, err)
		parsed, err = ReadCompressedEnv(stored)
		require.NoError(t, err)
		assert.Equal(t, want, parsed)

		_, err = EncodeEnv(map[string]string{"KEY": "it's\n\"both\""})
		require.ErrorContains(t, err, "KEY")
	})

	t.Run("ReadOldFormat", func(t *testing.T) {
		stored, err := CompressEnv([]byte("A=pa$5word #1\nB=\"quoted\"\nC=\n"))
		require.NoError(t, err)
		parsed, err := ReadCompressedEnv(stored)
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"A": "pa$5word #1", "B": `"quoted"`, "C": ""}, parsed)

		for _, raw := range []string{"KEY=-----BEGIN KEY-----\nMIIEow==\n-----END KEY-----\n", "KEY=[section]\na=1\nZ=2\n"} {
			stored, err = CompressEnv([]byte(raw))
			require.NoError(t, err)
			_, err = ReadCompressedEnv(stored)
			require.Error(t, err)
		}
	})

	t.Run("Compression", func(t *testing.T) {
		data := []byte("SOME_DATA_TO_COMPRESS")
		compressed, _ := CompressEnv(data)
		decompressed, err := DecompressEnv(compressed)
		require.NoError(t, err)
		assert.Equal(t, data, decompressed)
	})
}

func TestDiffEnvVersions(t *testing.T) {
	oldVersion := map[string]string{"REMOVED": "1", "MODIFIED": "old", "SAME": "val"}
	newVersion := map[string]string{"ADDED": "1", "MODIFIED": "new", "SAME": "val"}

	result := DiffEnvVersions(oldVersion, newVersion)
	assert.ElementsMatch(t, []string{"ADDED"}, result.Added)
	assert.ElementsMatch(t, []string{"REMOVED"}, result.Removed)
	assert.ElementsMatch(t, []string{"MODIFIED"}, result.Modified)

	resultEmpty := DiffEnvVersions(nil, nil)
	assert.Empty(t, resultEmpty.Added)

	resultRemoveAll := DiffEnvVersions(oldVersion, nil)
	assert.ElementsMatch(t, []string{"REMOVED", "MODIFIED", "SAME"}, resultRemoveAll.Removed)
}
