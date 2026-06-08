// Package api provides a high-level Go API wrapper for Terraform
package api

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Workspace represents a Terraform workspace
type Workspace struct {
	Name       string
	RootDir    string
	Providers  map[string]interface{}
	Resources  map[string]map[string]interface{}
	Outputs    map[string]map[string]interface{}
	Modules    map[string]interface{}
	Variables  map[string]interface{}
}

// Plan represents a Terraform execution plan
type Plan struct {
	ResourcesToAdd    int
	ResourcesToChange int
	ResourcesToDelete int
	Raw               string
}

// NewWorkspace creates a new Terraform workspace
func NewWorkspace(name, rootDir string) (*Workspace, error) {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(rootDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workspace directory: %w", err)
	}

	workspace := &Workspace{
		Name:      name,
		RootDir:   rootDir,
		Providers: make(map[string]interface{}),
		Resources: make(map[string]map[string]interface{}),
		Outputs:   make(map[string]map[string]interface{}),
		Modules:   make(map[string]interface{}),
		Variables: make(map[string]interface{}),
	}

	// Initialize terraform
	if err := workspace.execCommand("terraform", "init"); err != nil {
		// Ignore init error for new workspaces
		fmt.Printf("Note: terraform init skipped for new workspace\n")
	}

	return workspace, nil
}

// SetProvider configures a cloud provider
func (w *Workspace) SetProvider(name string, config map[string]interface{}) error {
	w.Providers[name] = config
	return w.generateConfig()
}

// AddResource adds a Terraform resource
func (w *Workspace) AddResource(resourceType, name string, config map[string]interface{}) error {
	key := fmt.Sprintf("%s.%s", resourceType, name)
	w.Resources[key] = config
	return w.generateConfig()
}

// AddOutput adds a Terraform output
func (w *Workspace) AddOutput(name string, config map[string]interface{}) error {
	w.Outputs[name] = config
	return w.generateConfig()
}

// AddModule adds a Terraform module
func (w *Workspace) AddModule(name, source, version string, config map[string]interface{}) error {
	w.Modules[name] = map[string]interface{}{
		"source":  source,
		"version": version,
		"config":  config,
	}
	return w.generateConfig()
}

// SelectWorkspace switches to a different workspace
func (w *Workspace) SelectWorkspace(name string) error {
	return w.execCommand("terraform", "workspace", "select", name)
}

// ListWorkspaces returns all available workspaces
func (w *Workspace) ListWorkspaces() ([]string, error) {
	output, err := w.execCommandWithOutput("terraform", "workspace", "list")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	workspaces := make([]string, 0, len(lines))
	for _, line := range lines {
		workspaces = append(workspaces, strings.TrimSpace(strings.TrimPrefix(line, "* ")))
	}
	return workspaces, nil
}

// PullState pulls remote state
func (w *Workspace) PullState() error {
	return w.execCommand("terraform", "pull")
}

// PushState pushes local state
func (w *Workspace) PushState() error {
	return w.execCommand("terraform", "push")
}

// ImportResource imports an existing resource into state
func (w *Workspace) ImportResource(address, id string) error {
	return w.execCommand("terraform", "import", address, id)
}

// RemoveResource removes a resource from state (without destroying it)
func (w *Workspace) RemoveResource(address string) error {
	return w.execCommand("terraform", "state", "rm", address)
}

// Plan generates an execution plan
func (w *Workspace) Plan() (*Plan, error) {
	output, err := w.execCommandWithOutput("terraform", "plan", "-no-color")
	if err != nil {
		// Plan may return non-zero exit code for changes
		if !strings.Contains(output, "Plan:") {
			return nil, fmt.Errorf("failed to generate plan: %w", err)
		}
	}

	plan := &Plan{
		Raw: output,
	}

	// Parse plan output
	if idx := strings.Index(output, "Plan:"); idx != -1 {
		planLine := output[idx:]
		fmt.Sscanf(planLine, "Plan: %d to add, %d to change, %d to destroy",
			&plan.ResourcesToAdd, &plan.ResourcesToChange, &plan.ResourcesToDelete)
	}

	return plan, nil
}

// Apply applies the changes
func (w *Workspace) Apply() error {
	return w.execCommand("terraform", "apply", "-auto-approve")
}

// Destroy destroys all resources
func (w *Workspace) Destroy() error {
	return w.execCommand("terraform", "destroy", "-auto-approve")
}

// Validate validates the configuration
func (w *Workspace) Validate() error {
	return w.execCommand("terraform", "validate")
}

// generateConfig generates the Terraform configuration files
func (w *Workspace) generateConfig() error {
	// Generate main.tf
	var sb strings.Builder

	// Terraform block
	sb.WriteString("terraform {\n")
	sb.WriteString("  required_version = \">= 1.0.0\"\n")
	sb.WriteString("}\n\n")

	// Provider configurations
	for name, config := range w.Providers {
		sb.WriteString(fmt.Sprintf("provider \"%s\" {\n", name))
		sb.WriteString(w.mapToHCL(config, 2))
		sb.WriteString("}\n\n")
	}

	// Resources
	for key, config := range w.Resources {
		parts := strings.SplitN(key, ".", 2)
		if len(parts) != 2 {
			continue
		}
		resourceType, resourceName := parts[0], parts[1]
		sb.WriteString(fmt.Sprintf("resource \"%s\" \"%s\" {\n", resourceType, resourceName))
		sb.WriteString(w.mapToHCL(config, 2))
		sb.WriteString("}\n\n")
	}

	// Modules
	for name, mod := range w.Modules {
		if modMap, ok := mod.(map[string]interface{}); ok {
			sb.WriteString(fmt.Sprintf("module \"%s\" {\n", name))
			if source, ok := modMap["source"].(string); ok {
				sb.WriteString(fmt.Sprintf("  source = \"%s\"\n", source))
			}
			if version, ok := modMap["version"].(string); ok {
				sb.WriteString(fmt.Sprintf("  version = \"%s\"\n", version))
			}
			if cfg, ok := modMap["config"].(map[string]interface{}); ok {
				sb.WriteString(w.mapToHCL(cfg, 2))
			}
			sb.WriteString("}\n\n")
		}
	}

	// Outputs
	for name, config := range w.Outputs {
		sb.WriteString(fmt.Sprintf("output \"%s\" {\n", name))
		sb.WriteString(w.mapToHCL(config, 2))
		sb.WriteString("}\n\n")
	}

	configPath := filepath.Join(w.RootDir, "main.tf")
	return os.WriteFile(configPath, []byte(sb.String()), 0644)
}

// mapToHCL converts a map to HCL format
func (w *Workspace) mapToHCL(m map[string]interface{}, indent int) string {
	var sb strings.Builder
	prefix := strings.Repeat(" ", indent)

	for key, value := range m {
		sb.WriteString(prefix)
		switch v := value.(type) {
		case string:
			if strings.HasPrefix(v, "${") && strings.HasSuffix(v, "}") {
				sb.WriteString(fmt.Sprintf("%s = %s\n", key, v))
			} else {
				sb.WriteString(fmt.Sprintf("%s = \"%s\"\n", key, v))
			}
		case int, float64:
			sb.WriteString(fmt.Sprintf("%s = %v\n", key, v))
		case bool:
			sb.WriteString(fmt.Sprintf("%s = %t\n", key, v))
		case []string:
			sb.WriteString(fmt.Sprintf("%s = [", key))
			for i, s := range v {
				if i > 0 {
					sb.WriteString(", ")
				}
				sb.WriteString(fmt.Sprintf("\"%s\"", s))
			}
			sb.WriteString("]\n")
		case []interface{}:
			sb.WriteString(fmt.Sprintf("%s = [\n", key))
			for _, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					sb.WriteString(strings.Repeat(" ", indent+2))
					sb.WriteString("{\n")
					sb.WriteString(w.mapToHCL(itemMap, indent+4))
					sb.WriteString(strings.Repeat(" ", indent+2))
					sb.WriteString("},\n")
				}
			}
			sb.WriteString(prefix + "]\n")
		case map[string]interface{}:
			sb.WriteString(fmt.Sprintf("%s = {\n", key))
			sb.WriteString(w.mapToHCL(v, indent+2))
			sb.WriteString(prefix + "}\n")
		default:
			jsonBytes, _ := json.Marshal(v)
			sb.WriteString(fmt.Sprintf("%s = %s\n", key, string(jsonBytes)))
		}
	}

	return sb.String()
}

// execCommand executes a terraform command
func (w *Workspace) execCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = w.RootDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// execCommandWithOutput executes a command and returns output
func (w *Workspace) execCommandWithOutput(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = w.RootDir
	output, err := cmd.CombinedOutput()
	return string(output), err
}