module github.com/x4b1/instasweep

go 1.26.0

require (
	github.com/chromedp/cdproto v0.161.4
	github.com/chromedp/chromedp v0.24.8
	golang.org/x/sync v0.25.0
)

require github.com/go-json-experiment/json v0.0.0-20260213210345-44df1a37e875 // indirect

require github.com/lmittmann/tint v1.1.2

// node_modules can contain Go files.
ignore ./web/node_modules
