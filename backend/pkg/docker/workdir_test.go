package docker

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const workdirTestPasswd = `root:x:0:0:root:/root:/bin/bash
crawler:x:1000:1000::/home/crawler:/bin/bash
nobody:x:65534:65534::/nonexistent:/usr/sbin/nologin
`

const workdirTestGroup = `root:x:0:
crawler:x:1000:
staff:x:50:
`

func TestWorkdir_ResolveSandboxIdentity_ResolvesContainerUserSpecs(t *testing.T) {
	tests := map[string]struct {
		spec    string
		passwd  []byte
		group   []byte
		want    sandboxIdentity
		wantErr string
	}{
		"empty spec stays root": {
			spec: "",
			want: sandboxIdentity{},
		},
		"named user takes its primary group": {
			spec:   "crawler",
			passwd: []byte(workdirTestPasswd),
			want:   sandboxIdentity{UID: 1000, GID: 1000},
		},
		"numeric user without a group looks up its primary group": {
			spec:   "1000",
			passwd: []byte(workdirTestPasswd),
			want:   sandboxIdentity{UID: 1000, GID: 1000},
		},
		"numeric user missing from passwd keeps its own gid": {
			spec:   "1234",
			passwd: []byte(workdirTestPasswd),
			want:   sandboxIdentity{UID: 1234, GID: 1234},
		},
		"numeric user and group": {
			spec: "1000:1001",
			want: sandboxIdentity{UID: 1000, GID: 1001},
		},
		"named user and named group": {
			spec:   "crawler:staff",
			passwd: []byte(workdirTestPasswd),
			group:  []byte(workdirTestGroup),
			want:   sandboxIdentity{UID: 1000, GID: 50},
		},
		"numeric user and named group": {
			spec:   "1000:staff",
			passwd: []byte(workdirTestPasswd),
			group:  []byte(workdirTestGroup),
			want:   sandboxIdentity{UID: 1000, GID: 50},
		},
		"unknown user": {
			spec:    "missing",
			passwd:  []byte(workdirTestPasswd),
			wantErr: "not found",
		},
		"unknown group": {
			spec:    "crawler:missing",
			passwd:  []byte(workdirTestPasswd),
			wantErr: "not found",
		},
		"extra group separator": {
			spec:    "crawler:staff:extra",
			passwd:  []byte(workdirTestPasswd),
			group:   []byte(workdirTestGroup),
			wantErr: "invalid",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := resolveSandboxIdentity(tc.spec, tc.passwd, tc.group)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWorkdir_ChownSandboxWorkDir_ChownsExistingEntriesToTheSandboxIDs(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "nested"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "nested", "seed.txt"), []byte("seed"), 0o644))

	var chowned []string
	chown := func(path string, uid, gid int) error {
		assert.Equal(t, 1000, uid)
		assert.Equal(t, 1000, gid)
		relative, err := filepath.Rel(root, path)
		require.NoError(t, err)
		chowned = append(chowned, relative)
		return nil
	}

	require.NoError(t, chownSandboxWorkDir(root, 1000, 1000, chown))
	sort.Strings(chowned)
	assert.Equal(t, []string{".", "nested", filepath.Join("nested", "seed.txt")}, chowned)

	chowned = nil
	require.NoError(t, chownSandboxWorkDir(root, 1000, 1000, chown), "a second run must be idempotent")
	sort.Strings(chowned)
	assert.Equal(t, []string{".", "nested", filepath.Join("nested", "seed.txt")}, chowned)
}

func TestWorkdir_ChownSandboxWorkDir_ReportsTheEntryItCouldNotChown(t *testing.T) {
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	require.NoError(t, os.WriteFile(locked, []byte("x"), 0o644))

	chownErr := errors.New("permission denied")
	err := chownSandboxWorkDir(root, 1000, 1000, func(path string, _, _ int) error {
		if path == locked {
			return chownErr
		}
		return nil
	})

	require.ErrorIs(t, err, chownErr)
	assert.Contains(t, err.Error(), locked)
}
