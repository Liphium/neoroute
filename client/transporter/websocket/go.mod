module github.com/Liphium/neoroute/client/transporter/websocket/v2

go 1.27

replace github.com/Liphium/neoroute/client/sdk/v2 => ../../sdk

require (
	github.com/Liphium/neoroute/client/sdk/v2 v2.0.0-rc.1
	github.com/coder/websocket v1.8.15
)

require (
	github.com/Liphium/neoroute/pkg/shared v0.1.0-rc.1 // indirect
	github.com/philhofer/fwd v1.2.0 // indirect
	github.com/tinylib/msgp v1.6.4 // indirect
)

replace github.com/Liphium/neoroute/pkg/shared => ../../../pkg/shared
