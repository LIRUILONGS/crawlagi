package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"crawlagi/pkg/flowfiles"
)

// CollectResultHandler builds the crawler's exit-tool handler. A rejected
// payload is returned as an error, not as a result, because Execute's contract
// is that an error means the call produced nothing and the caller runs the
// tool again: that is the existing path by which the agent gets the corrective
// message and resends one payload per page.
func CollectResultHandler(dataDir string, flowID uint64, result *CollectResult) ExecutorHandler {
	flowDataDir := flowfiles.FlowDataDir(dataDir, flowID)

	return func(_ context.Context, _ string, args json.RawMessage) (string, error) {
		var payload CollectResult
		if err := json.Unmarshal(args, &payload); err != nil {
			return "", fmt.Errorf("failed to unmarshal result: %w", err)
		}
		if err := payload.ValidateInWorkspace(flowDataDir); err != nil {
			return "", fmt.Errorf("collect_result rejected: %w; fix the named field and resend one payload per page", err)
		}

		*result = payload

		return "collection result successfully processed", nil
	}
}
