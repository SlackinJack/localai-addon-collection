bash clean.sh

go mod init slackinjack/selenium-addon-localai
go get github.com/mudler/LocalAI@dd5780a
go mod tidy
go build -trimpath -o selenium-addon-localai ./cmd/selenium-addon-localai
export PATH="$HOME/go/bin:$PATH"
go install github.com/mudler/LocalAI/scripts/addons/cmd/addonpkg@dd5780a

addonpkg build --config package/platforms.yaml --root . --layout selenium-addon-localai-layout \
  --version 1.0.0 --platform linux/amd64 --executable ./selenium-addon-localai

addonpkg verify --config package/platforms.yaml --layout selenium-addon-localai-layout \
  --version 1.0.0 --platform linux/amd64

addonpkg zip --config package/platforms.yaml --layout selenium-addon-localai-layout \
  --version 1.0.0 --platform linux/amd64 --out dist

mv dist/selenium-addon-localai-1.0.0-linux-amd64.zip .
rm -r dist
