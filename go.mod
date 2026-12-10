module github.com/TOKAMAK9000/violet

go 1.27.3

require (
	github.com/caelyreth/untie v0.5.1
	github.com/clipperhouse/uax29/v2 v2.7.0
	github.com/egoist/mygo v0.10.0
	github.com/ekesti/limn v0.5.0
	github.com/fsnotify/fsnotify v1.10.1
	github.com/yuin/goldmark v1.8.7
	golang.org/x/image v0.47.0
	golang.org/x/net v0.62.0
	golang.org/x/text v0.43.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/go-typeset/bidi v0.3.1 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.58.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
)

tool (
	github.com/TOKAMAK9000/violet/tools/dictionary
	github.com/TOKAMAK9000/violet/tools/fetch
	github.com/TOKAMAK9000/violet/tools/fonts
	github.com/TOKAMAK9000/violet/tools/icon
	github.com/TOKAMAK9000/violet/tools/locales
	github.com/egoist/mygo/cmd/mygo
)

replace github.com/egoist/mygo => github.com/caelyreth/evil-mygo v0.0.0-20261203153137-3edeca7a1fa6
