package importer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/plutono/dashboard-importer/internal/config"
)

// DashboardImporter handles the dashboard import process
type DashboardImporter struct {
	config *config.Config
}

// New creates a new DashboardImporter instance
func New(cfg *config.Config) *DashboardImporter {
	return &DashboardImporter{
		config: cfg,
	}
}

// ImportDashboard imports a dashboard from file to Grafana and saves the result
func (d *DashboardImporter) ImportDashboard() error {
	// Load dashboard
	data, err := os.ReadFile(d.config.Input)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	var dashboard map[string]interface{}
	if err := json.Unmarshal(data, &dashboard); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Override name if provided
	if d.config.Name != "" {
		dashboard["title"] = d.config.Name
	}

	// Import to Grafana
	importResp, err := d.importToGrafana(dashboard)
	if err != nil {
		return fmt.Errorf("failed to import to Grafana: %w", err)
	}

	uid, ok := importResp["uid"].(string)
	if !ok {
		return fmt.Errorf("invalid UID in import response")
	}

	fmt.Printf("Imported: ID=%v, UID=%s\n", importResp["dashboardId"], uid)

	// Get full dashboard
	fullDashboard, err := d.getDashboard(uid)
	if err != nil {
		return fmt.Errorf("failed to get dashboard: %w", err)
	}

	// Save to output file
	if err := d.saveDashboard(fullDashboard); err != nil {
		return fmt.Errorf("failed to save dashboard: %w", err)
	}

	fmt.Printf("Saved to: %s\n", d.config.Output)
	return nil
}

// importToGrafana imports the dashboard to Grafana via API
func (d *DashboardImporter) importToGrafana(dashboard map[string]interface{}) (map[string]interface{}, error) {
	// Prepare for import
	dashboard["id"] = nil
	importReq := map[string]interface{}{
		"dashboard": dashboard,
		"overwrite": true,
		"inputs":    []interface{}{},
		"folderId":  nil,
	}

	reqData, err := json.Marshal(importReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal import request: %w", err)
	}

	url := fmt.Sprintf("http://%s:%d/api/dashboards/import", d.config.Host, d.config.Port)
	fmt.Printf("Connecting to: %s\n", url)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqData))
	if err != nil {
		return nil, fmt.Errorf("failed to create import request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(d.config.User, d.config.Pass)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("import request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read import response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("import failed with status code: %d", resp.StatusCode)
	}

	var importResp map[string]interface{}
	if err := json.Unmarshal(body, &importResp); err != nil {
		return nil, fmt.Errorf("failed to parse import response: %w", err)
	}

	return importResp, nil
}

// getDashboard retrieves the full dashboard from Grafana by UID
func (d *DashboardImporter) getDashboard(uid string) (map[string]interface{}, error) {
	getURL := fmt.Sprintf("http://%s:%d/api/dashboards/uid/%s", d.config.Host, d.config.Port, uid)

	getReq, err := http.NewRequest("GET", getURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create get request: %w", err)
	}
	getReq.SetBasicAuth(d.config.User, d.config.Pass)

	getResp, err := http.DefaultClient.Do(getReq)
	if err != nil {
		return nil, fmt.Errorf("get request failed: %w", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != 200 {
		return nil, fmt.Errorf("get dashboard failed with status code: %d", getResp.StatusCode)
	}

	getBody, err := io.ReadAll(getResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read dashboard response: %w", err)
	}

	var dashResp map[string]interface{}
	if err := json.Unmarshal(getBody, &dashResp); err != nil {
		return nil, fmt.Errorf("failed to parse dashboard response: %w", err)
	}

	dashboard, ok := dashResp["dashboard"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid dashboard in response")
	}

	return dashboard, nil
}

// saveDashboard saves the dashboard to the output file
func (d *DashboardImporter) saveDashboard(dashboard map[string]interface{}) error {
	if err := os.MkdirAll(filepath.Dir(d.config.Output), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	outData, err := json.MarshalIndent(dashboard, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal dashboard output: %w", err)
	}

	if err := os.WriteFile(d.config.Output, outData, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}
