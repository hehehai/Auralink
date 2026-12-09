module github.com/hehehai/Auralink

go 1.27.3

tool github.com/egoist/mygo/cmd/mygo

require (
	github.com/coder/websocket v1.8.15
	github.com/ebitengine/purego v0.11.1
	github.com/egoist/mygo v1.0.0-beta.9
	github.com/hehehai/actnowkit v0.23.5
	github.com/hehehai/actnowkit/feedbackui v0.23.5
	golang.org/x/text v0.43.0
)

require (
	github.com/ProtonMail/go-crypto v1.4.1 // indirect
	github.com/cloudflare/circl v1.6.2 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/klauspost/compress v1.18.6 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.digitalxero.dev/rpm v0.3.4 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
)

replace (
	github.com/egoist/mygo => /home/guanwei/helper/.pi-worktrees/mygo/v1-port
	github.com/hehehai/actnowkit => /home/guanwei/helper/.pi-worktrees/actnowkit/mygo-v1
	github.com/hehehai/actnowkit/feedbackui => /home/guanwei/helper/.pi-worktrees/actnowkit/mygo-v1/feedbackui
)
