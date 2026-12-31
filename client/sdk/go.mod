module github.com/Liphium/neoroute/client/sdk/v2

go 1.27

require (
	github.com/Liphium/neoroute/pkg/shared v0.1.0-rc.1
	github.com/tinylib/msgp v1.6.4
)

require github.com/philhofer/fwd v1.2.0 // indirect

replace github.com/Liphium/neoroute/pkg/shared => ../../pkg/shared
