package main

import "testing"

func TestConversationPreviewReceiptProjectsRuntimeAndArtifacts(t *testing.T) {
	status := conversationPreviewReceipt("start", "F:\\docs", map[string]any{
		"ok": true, "reused": true, "session": map[string]any{
			"mode": "browser", "providerMode": "none", "sessionId": "runtime-7", "httpUrl": "http://127.0.0.1:50123",
		},
	})
	runtime := status["runtime"].(map[string]any)
	preview := runtime["preview"].(map[string]any)
	if status["schema"] != previewReceiptSchema || status["exit_code"] != 0 || runtime["id"] != "runtime-7" || runtime["reused"] != true || preview["kind"] != "web" {
		t.Fatalf("unexpected runtime receipt: %#v", status)
	}
	failure := conversationPreviewReceipt("build", "F:\\docs", map[string]any{
		"ok": false, "exit_code": 2, "stderr": "entry.missing", "target": "web",
	})
	if failure["exit_code"] != 2 || failure["stderr"] != "entry.missing" {
		t.Fatalf("failed CLI receipt lost its exit or diagnostic: %#v", failure)
	}
	build := conversationPreviewReceipt("build", "F:\\docs", map[string]any{
		"ok": true, "artifact": map[string]any{"path": "F:\\docs\\artifacts\\web", "sha256": "deadbeef"},
	})
	if build["artifact"].(map[string]any)["path"] != "F:\\docs\\artifacts\\web" || build["exit_code"] != 0 {
		t.Fatalf("successful artifact receipt is incomplete: %#v", build)
	}
}
