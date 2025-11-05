package importer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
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

// saveRawDashboard saves the dashboard exactly like JavaScript: JSON.stringify(dashboard, null, 2)
func (d *DashboardImporter) saveRawDashboard(dashboard map[string]interface{}) error {
	if err := os.MkdirAll(filepath.Dir(d.config.Output), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Use buffer with encoder to match JavaScript JSON.stringify exactly (no HTML escaping)
	buf := &bytes.Buffer{}
	encoder := json.NewEncoder(buf)
	encoder.SetEscapeHTML(false) // This prevents & from becoming \u0026
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(dashboard); err != nil {
		return fmt.Errorf("failed to marshal dashboard output: %w", err)
	}

	if err := os.WriteFile(d.config.Output, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// saveDashboard saves the dashboard to the output file
func (d *DashboardImporter) saveDashboard(dashboard map[string]interface{}) error {
	if err := os.MkdirAll(filepath.Dir(d.config.Output), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create a buffer and encoder that doesn't escape HTML characters like &
	buf := &bytes.Buffer{}
	encoder := json.NewEncoder(buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(dashboard); err != nil {
		return fmt.Errorf("failed to marshal dashboard output: %w", err)
	}

	if err := os.WriteFile(d.config.Output, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// FetchDashboard fetches a dashboard from Grafana API and transforms it to UI export format
func (d *DashboardImporter) FetchDashboard() error {
	// Get dashboard from API
	dashboard, err := d.getDashboard(d.config.UID)
	if err != nil {
		return fmt.Errorf("failed to fetch dashboard: %w", err)
	}

	// Transform to UI export format (add missing defaults)
	transformed := d.transformToUIFormat(dashboard)

	// Save to output file
	if err := d.saveDashboard(transformed); err != nil {
		return fmt.Errorf("failed to save dashboard: %w", err)
	}

	fmt.Printf("Fetched dashboard UID=%s and saved to: %s\n", d.config.UID, d.config.Output)
	return nil
}

// ExtractDashboard extracts dashboard from Grafana UI using headless browser
func (d *DashboardImporter) ExtractDashboard() error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Setup Chrome options (always headless)
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(ctx, opts...)
	defer cancelAlloc()

	// Create context with disabled logging to suppress chromedp errors
	ctx, cancel = chromedp.NewContext(allocCtx, chromedp.WithLogf(func(string, ...interface{}) {}))
	defer cancel()

	var dashboard map[string]interface{}

	// Navigate with retries (matching JavaScript navigateWithRetries logic)
	var navigationErr error
	for attempt := 1; attempt <= 5; attempt++ {
		fmt.Printf("Navigation attempt %d/5\n", attempt)

		navigationErr = chromedp.Run(ctx,
			chromedp.Navigate(d.config.URL),
			// Set basic auth if needed
			chromedp.ActionFunc(func(ctx context.Context) error {
				if d.config.User != "admin" || d.config.Pass != "admin" {
					// Handle basic auth by modifying the URL
					url := strings.Replace(d.config.URL, "://", fmt.Sprintf("://%s:%s@", d.config.User, d.config.Pass), 1)
					return chromedp.Navigate(url).Do(ctx)
				}
				return nil
			}),
			// Wait for page to load (matching JavaScript h1,h2 wait)
			chromedp.WaitVisible(`h1, h2`, chromedp.ByQuery),
		)

		if navigationErr == nil {
			fmt.Printf("Navigation success on attempt %d\n", attempt)
			break
		}
		fmt.Printf("Navigation attempt %d failed: %v\n", attempt, navigationErr)

		if attempt < 5 {
			time.Sleep(1 * time.Second) // Brief delay before retry
		}
	}

	if navigationErr != nil {
		return fmt.Errorf("navigation failed after 5 retries: %w", navigationErr)
	}

	err := chromedp.Run(ctx,
		// Wait for initial load (matching JavaScript 1000ms wait)
		chromedp.Sleep(1*time.Second),

		// Click Export button
		chromedp.ActionFunc(func(ctx context.Context) error {
			var found bool
			err := chromedp.Run(ctx,
				chromedp.Evaluate(`
					const buttons = Array.from(document.querySelectorAll('button'));
					const exportButton = buttons.find(b => /Export/i.test(b.textContent) || b.getAttribute('aria-label')?.includes('Export'));
					if (exportButton) {
						exportButton.click();
						true;
					} else {
						false;
					}
				`, &found),
			)
			if err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("export button not found")
			}
			return nil
		}),

		// Wait a bit for dropdown to appear
		chromedp.Sleep(500*time.Millisecond),

		// Click "Export as code" option
		chromedp.ActionFunc(func(ctx context.Context) error {
			var found bool
			err := chromedp.Run(ctx,
				chromedp.Evaluate(`
					const menuItems = Array.from(document.querySelectorAll('button, a, div[role="menuitem"]'));
					const exportAsCodeOption = menuItems.find(el => /Export as code/i.test(el.textContent));
					if (exportAsCodeOption) {
						exportAsCodeOption.click();
						true;
					} else {
						false;
					}
				`, &found),
			)
			if err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("export as code option not found")
			}
			return nil
		}),

		// Wait for Monaco editor and drawer (matching JavaScript waitForSelector logic)
		chromedp.WaitVisible(`[aria-label="Drawer title Export dashboard"]`, chromedp.ByQuery),
		chromedp.WaitVisible(`.monaco-editor`, chromedp.ByQuery),

		// Log successful drawer opening (matching JavaScript log)
		chromedp.ActionFunc(func(ctx context.Context) error {
			fmt.Println("Export As Code drawer successfully opened.")
			return nil
		}),

		// Wait for rendering completion (matching JavaScript 200ms wait)
		chromedp.ActionFunc(func(ctx context.Context) error {
			fmt.Println("Waiting 200 milliseconds for final model rendering/migration to complete...")
			return nil
		}),
		chromedp.Sleep(200*time.Millisecond),

		// Extract dashboard JSON - exactly matching JavaScript logic
		chromedp.ActionFunc(func(ctx context.Context) error {
			var extracted interface{}
			err := chromedp.Run(ctx,
				chromedp.Evaluate(`
					// CRITICAL EXTRACTION: Single Attempt Final Scrape (matching JavaScript exactly)
					(function() {
						try {
							// 1. Redux model clone (Forces final serialization/migration)  
							const st = window.__REDUX_STORE__?.getState();
							const mdl = st?.dashboard?.model;
							if (mdl && typeof mdl.getSaveModelClone === 'function') {
								const clone = mdl.getSaveModelClone();
								if (clone?.panels?.length > 0) return clone;
							}
							
							// 2. Monaco editor value (The data source for the drawer)
							if (window.monaco && window.monaco.editor) {
								const editors = window.monaco.editor.getEditors();
								if (editors.length > 0) {
									const txt = editors[0].getModel()?.getValue();
									if (txt && txt.trim().startsWith('{')) return JSON.parse(txt);
								}
							}
						} catch (e) {}
						return null;
					})();
				`, &extracted),
			)
			if err != nil {
				return err
			}

			if extracted == nil {
				return fmt.Errorf("dashboard JSON not found after wait, the model failed to serialize")
			}

			// Convert the extracted object directly to our dashboard map
			dashboardMap, ok := extracted.(map[string]interface{})
			if !ok {
				return fmt.Errorf("extracted dashboard is not a valid object")
			}
			dashboard = dashboardMap

			// Log success (matching JavaScript success log)
			fmt.Printf("SUCCESS: Dashboard retrieved. Title: %v\n", dashboard["title"])
			return nil
		}),
	)

	if err != nil {
		return fmt.Errorf("failed to extract dashboard: %w", err)
	}

	// Save exactly like JavaScript: JSON.stringify(dashboard, null, 2)
	if err := d.saveRawDashboard(dashboard); err != nil {
		return fmt.Errorf("failed to save dashboard: %w", err)
	}

	fmt.Printf("Extracted dashboard from %s and saved to: %s\n", d.config.URL, d.config.Output)
	return nil
}

// transformToUIFormat transforms dashboard to match UI export format
func (d *DashboardImporter) transformToUIFormat(dashboard map[string]interface{}) map[string]interface{} {
	// Clone the dashboard to avoid modifying the original
	transformed := make(map[string]interface{})
	for k, v := range dashboard {
		transformed[k] = v
	}

	return transformed
}

// CycleDashboard performs full cycle: import dashboard to Grafana, then extract it via UI
func (d *DashboardImporter) CycleDashboard() error {
	fmt.Printf("=== Starting full cycle: %s -> Grafana -> %s ===\n", d.config.Input, d.config.Output)

	// Step 1: Load and import dashboard
	fmt.Println("Step 1: Importing dashboard to Grafana...")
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

	fmt.Printf("Step 2: Dashboard imported with UID=%s, extracting via UI...\n", uid)

	// Step 2: Extract the dashboard via UI automation
	// Construct the dashboard URL with same parameters as JavaScript code
	dashboardURL := fmt.Sprintf("http://%s:%d/d/%s/%s?orgId=1&from=now-2d&to=now&timezone=browser&var-domain=iaas-45b91f&refresh=5s",
		d.config.Host, d.config.Port, uid, uid)

	// Temporarily store the original URL and set the constructed one
	originalURL := d.config.URL
	d.config.URL = dashboardURL

	// Extract using UI automation
	err = d.ExtractDashboard()

	// Restore original URL
	d.config.URL = originalURL

	if err != nil {
		return fmt.Errorf("failed to extract dashboard via UI: %w", err)
	}

	fmt.Printf("=== Cycle completed successfully! ===\n")
	fmt.Printf("Input: %s -> Grafana (UID: %s) -> Output: %s\n", d.config.Input, uid, d.config.Output)
	return nil
}
