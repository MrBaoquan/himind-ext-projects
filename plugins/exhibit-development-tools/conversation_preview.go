package main

import (
	"errors"
	"path/filepath"
	"strings"
	"time"
)

const previewReceiptSchema = "himind.conversation-preview/v1"

func runConversationPreview(in input, operation string) (map[string]any, error) {
	project := cliCompatiblePath(strings.TrimSpace(in.ProjectRoot))
	var result map[string]any
	var err error
	switch operation {
	case "start":
		in.Mock = true
		in.NoProvider = true
		result, err = startDevelopmentSession(in)
	case "status":
		result, err = runMyriadArgs(in, []string{"dev", "status", project}, project, 2*time.Minute)
	case "stop":
		if err := requireBoundStop(in, project); err != nil {
			return nil, err
		}
		result, err = runMyriadArgs(in, []string{"dev", "stop", project, "--session-id", in.RuntimeID}, project, 2*time.Minute)
	case "build":
		in.Target = "web"
		in.BridgeTransport = "mock"
		result, err = runMyriadCLI(in, "build")
	case "verify":
		result, err = validateWebProject(in)
	}
	if err != nil {
		return nil, err
	}
	return conversationPreviewReceipt(operation, project, result), nil
}

func requireBoundStop(in input, project string) error {
	if strings.TrimSpace(in.RuntimeID) == "" {
		return errors.New("a matching runtime ID is required to stop the preview")
	}
	tool := cliCompatiblePath(strings.TrimSpace(in.CliPath))
	if !pathIsFile(tool) {
		return errors.New("cli_path is required and must exist")
	}
	args := []string{"--help"}
	if strings.EqualFold(filepath.Ext(tool), ".dll") {
		args = append([]string{tool}, args...)
		tool = "dotnet"
	}
	help := runTool(tool, args, project, 10*time.Second)
	stdout, _ := help["stdout"].(string)
	if help["ok"] != true || !strings.Contains(stdout, "dev stop <project> [--session-id") {
		return errors.New("this MyriadBox CLI does not support stopping a bound development session")
	}
	return nil
}

func conversationPreviewReceipt(operation, project string, result map[string]any) map[string]any {
	ok := result["ok"] == true
	exitCode, hasExitCode := result["exit_code"]
	if !hasExitCode && ok {
		exitCode = 0
	}
	receipt := map[string]any{
		"schema":       previewReceiptSchema,
		"operation":    operation,
		"source":       "MyriadBox CLI",
		"project_root": project,
		"ok":           ok,
		"exit_code":    exitCode,
	}
	if stderr, _ := result["stderr"].(string); stderr != "" {
		receipt["stderr"] = stderr
	}
	switch operation {
	case "start", "status":
		if ok {
			session, _ := result["session"].(map[string]any)
			if session["mode"] != "browser" || session["providerMode"] == "real" {
				receipt["ok"] = false
				receipt["stderr"] = "Only browser sessions without a real provider can be opened in this preview."
				return receipt
			}
			receipt["runtime"] = map[string]any{
				"id": session["sessionId"], "state": "running", "reused": result["reused"] == true,
				"preview": map[string]any{"kind": "web", "url": session["httpUrl"]},
			}
		}
	case "build", "verify":
		receipt["details"] = result
		if artifact, _ := result["artifact"].(map[string]any); artifact != nil && ok {
			receipt["artifact"] = map[string]any{"path": artifact["path"], "sha256": artifact["sha256"]}
		}
	case "stop":
		receipt["stopped"] = result["stopped"] == true
	}
	return receipt
}
