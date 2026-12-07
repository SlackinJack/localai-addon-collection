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
	"strings"
)

const projectName = "random-generator-localai"

const pythonCode = `import sys
import random

def run(args):
    options = args[1].split(",")
    return str(random.choice(options))


def main():
    if len(sys.argv) < 2:
        print("Usage: python script.py <args>", file=sys.stderr)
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
		Param      string `json:"csv"`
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

	cmd := exec.Command("/usr/bin/python3", "--version")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return refuse(fmt.Sprintf("python3 not found: %s - %s", err.Error(), string(output))), nil
	}

	cmd = exec.Command("/usr/bin/python3", tmpFile.Name(), param)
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
