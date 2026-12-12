module github.com/Liphium/neoroute/client/transporter/websocket/v2

go 1.27

replace github.com/Liphium/neoroute/client/sdk/v2 => ../../sdk

require (
	github.com/Liphium/neoroute/client/sdk/v2 v2.0.0-rc.1
	github.com/coder/websocket v1.8.15
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/philhofer/fwd v1.2.0 // indirect
	github.com/tinylib/msgp v1.6.4 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
