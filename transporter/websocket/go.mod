module github.com/Liphium/neoroute/transporter/websocket/v2

go 1.27

replace github.com/Liphium/neoroute/v2 => ../../

require (
	github.com/Liphium/neoroute/v2 v2.0.0-rc.1
	github.com/coder/websocket v1.8.15
	github.com/google/uuid v1.6.0
	github.com/stretchr/testify v1.12.1
)

require (
	github.com/Liphium/neoroute/pkg/shared v0.1.0-rc.1 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/philhofer/fwd v1.2.0 // indirect
	github.com/tinylib/msgp v1.6.4 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)

replace github.com/Liphium/neoroute/pkg/shared => ../../pkg/shared
