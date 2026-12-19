package services

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScreenshots_GetFlowScreenshotFile_ServesWorkDirAndLegacyFiles(t *testing.T) {
	tests := []struct {
		name string
		path func(dataDir string) string
	}{
		{
			name: "a screenshot under the flow work directory",
			path: func(dataDir string) string {
				return filepath.Join(dataDir, "flow-3", "screenshots", "flow-3", "shot.png")
			},
		},
		{
			name: "a screenshot in the legacy directory",
			path: func(dataDir string) string {
				return filepath.Join(dataDir, "screenshots", "flow-3", "shot.png")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupFlowFileServiceTestDB(t)
			require.NoError(t, db.Exec(`
				CREATE TABLE screenshots (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					name TEXT NOT NULL,
					url TEXT NOT NULL,
					flow_id INTEGER NOT NULL,
					task_id INTEGER,
					subtask_id INTEGER,
					created_at DATETIME DEFAULT CURRENT_TIMESTAMP
				)
			`).Error)
			seedFlow(t, db, 3, 1)
			require.NoError(t, db.Exec(
				"INSERT INTO screenshots (id, name, url, flow_id) VALUES (1, 'shot.png', 'https://example.com', 3)",
			).Error)

			dataDir := t.TempDir()
			screenshotPath := tt.path(dataDir)
			require.NoError(t, os.MkdirAll(filepath.Dir(screenshotPath), 0755))
			require.NoError(t, os.WriteFile(screenshotPath, []byte("png-bytes"), 0644))

			service := NewScreenshotService(db, dataDir)

			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(recorder)
			c.Request = httptest.NewRequest(http.MethodGet, "/flows/3/screenshots/1/file", nil)
			c.Params = gin.Params{
				{Key: "flowID", Value: "3"},
				{Key: "screenshotID", Value: "1"},
			}
			c.Set("uid", uint64(1))
			c.Set("prm", []string{"screenshots.admin"})

			service.GetFlowScreenshotFile(c)

			assert.Equal(t, http.StatusOK, recorder.Code)
			assert.Equal(t, "png-bytes", recorder.Body.String())
		})
	}
}
