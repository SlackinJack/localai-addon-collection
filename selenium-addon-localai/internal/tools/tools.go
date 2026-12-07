package tools

import (
	"github.com/mudler/LocalAI/pkg/addons/contract"
	"github.com/mudler/LocalAI/pkg/addons/sdk/protocol"

	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const projectName = "selenium-addon-localai"

const pythonCode = `import sys
from selenium import webdriver
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
from selenium_stealth import stealth


def scrape_webpage(url):
    opt = Options()
    opt.add_argument("--headless")
    opt.add_argument("--no-sandbox")
    opt.add_argument("--disable-dev-shm-usage")
    opt.add_argument("--disable-gpu")
    opt.add_argument("--disable-setuid-sandbox")
    opt.add_argument("--window-size=1920,1080")
    opt.add_experimental_option("excludeSwitches", ["enable-automation"])
    opt.add_experimental_option("useAutomationExtension", False)

    service = Service("/usr/bin/chromedriver")

    driver = webdriver.Chrome(service=service, options=opt)
    driver.set_page_load_timeout(30)

    # Apply stealth AFTER driver creation
    stealth(
        driver,
        languages=["en-US", "en"],
        vendor="Google Inc.",
        platform="Win32",
        webgl_vendor="Intel Inc.",
        renderer="Intel Iris OpenGL Engine",
        fix_hairline=True,
    )

    try:
        driver.get(url)
    except Exception as e:
        print(f"Could not fetch resource from website: {url}", file=sys.stderr)
        print(f"Error: {e}", file=sys.stderr)
        driver.quit()
        return None

    WebDriverWait(driver, 8).until(EC.presence_of_all_elements_located((By.XPATH, "/html/body")))
    website_text = driver.find_element(By.XPATH, "/html/body").text
    driver.quit()

    return website_text


def main():
    if len(sys.argv) < 2:
        print("Usage: python scrape.py <url>", file=sys.stderr)
        sys.exit(1)

    url = sys.argv[1]
    text = scrape_webpage(url)

    if text is not None:
        print(text)


if __name__ == "__main__":
    main()
`

const ToolRun = "run"

type runtime struct{}
func New() contract.Runtime {
	return &runtime{}
}

var _ contract.Runtime = (*runtime)(nil)

func strict(raw json.RawMessage, v any) error {
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func answer(out string) contract.Result {
	return contract.Result{Payload: protocol.Payload(map[string]any{"ok": true, "output": out})}
}

func refuse(msg string) contract.Result {
	return contract.Result{Payload: protocol.Payload(map[string]any{"ok": false, "error": msg})}
}

func (r *runtime) Read(_ context.Context, env contract.Envelope) (contract.Result, error) {
	var a struct {
		Tool       string `json:"tool"`
		Param      string `json:"page"`
	}
	if err := strict(env.Request.Arguments, &a); err != nil {
		return refuse(err.Error()), nil
	}

	if a.Tool != ToolRun {
		return contract.Result{}, protocol.ErrNotFound
	}

	param := strings.TrimSpace(a.Param)
	if param == "" {
		return refuse("param is empty"), nil
	}

	tmpFile, err := os.CreateTemp("", projectName + "-*.py")
	if err != nil {
		return refuse(err.Error()), nil
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(pythonCode); err != nil {
		tmpFile.Close()
		return refuse(err.Error()), nil
	}
	tmpFile.Close()

	venvPath := filepath.Join(os.TempDir(), projectName + "-venv")

	cmd := exec.Command("/usr/bin/python3", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return refuse(fmt.Sprintf("python3 not found: %s - %s", err.Error(), string(output))), nil
	}

	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		setVenv := exec.Command("/usr/bin/python3", "-m", "venv", venvPath)
		output, err := setVenv.CombinedOutput()
		if err != nil {
			return refuse(fmt.Sprintf("venv creation failed: %s - %s", err.Error(), string(output))), nil
		}
	}

	instVenv := exec.Command(
		filepath.Join(venvPath, "bin", "pip"),
		"install",
		"selenium==4.20.0",
		"selenium-stealth",
	)
	output, err = instVenv.CombinedOutput()
	if err != nil {
		return refuse(fmt.Sprintf("pip install failed: %s - %s", err.Error(), string(output))), nil
	}

	cmd = exec.Command(filepath.Join(venvPath, "bin", "python"), tmpFile.Name(), param)
	output, err = cmd.CombinedOutput()
	if err != nil {
		return refuse(fmt.Sprintf("script failed: %s - %s", err.Error(), string(output))), nil
	}

	return answer(string(output)), nil
}

func (r *runtime) Preview(context.Context, contract.Envelope) (contract.Preview, error) {
	return contract.Preview{}, protocol.ErrNotFound
}

func (r *runtime) Apply(context.Context, contract.Envelope, contract.Revision) (contract.Receipt, error) {
	return contract.Receipt{}, protocol.ErrNotFound
}

func (r *runtime) Receipt(context.Context, string) (contract.Receipt, error) {
	return contract.Receipt{}, protocol.ErrNotFound
}

func (r *runtime) OpenOutput(context.Context, contract.Envelope, string) (io.ReadCloser, error) {
	return nil, protocol.ErrNotFound
}
