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

const projectName = "youtube-transcript-localai"

const pythonCode = `import sys
import youtube_transcript_api as api


def run(args):
    video_id = args[1]
    language = args[2]
    srt = api.YouTubeTranscriptApi().fetch(video_id, languages=[language], preserve_formatting=True)
    captions = ""
    if srt.is_generated:
        pass
    for s in srt.snippets:
        if s.text is not None:
            captions += s.text + " "
    captions = captions.replace("\xa0", "")
    return captions


def main():
    if len(sys.argv) < 3:
        print("Usage: python script.py <url> <lang>", file=sys.stderr)
        sys.exit(1)

    text = run(sys.argv)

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
		Param      string `json:"videoId"`
		Code       string `json:"languageCode"`
	}
	if err := strict(env.Request.Arguments, &a); err != nil {
		return refuse(err.Error()), nil
	}

	if a.Tool != ToolRun {
		return contract.Result{}, protocol.ErrNotFound
	}

	param := strings.TrimSpace(a.Param)
	code := strings.TrimSpace(a.Code)
	if param == "" || code == "" {
		return refuse("required parameter is empty"), nil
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
		"youtube_transcript_api",
	)
	output, err = instVenv.CombinedOutput()
	if err != nil {
		return refuse(fmt.Sprintf("pip install failed: %s - %s", err.Error(), string(output))), nil
	}

	cmd = exec.Command(filepath.Join(venvPath, "bin", "python"), tmpFile.Name(), param, code)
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
