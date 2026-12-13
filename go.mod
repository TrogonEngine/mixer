module github.com/trogonengine/mixer

go 1.27

toolchain go1.27.1

require (
	github.com/gogpu/audio v0.1.0
	github.com/jfreymuth/oggvorbis v1.0.6
	github.com/trogonengine/audio3d v0.0.0-20261212181327-a01e734bf0cc
	github.com/trogonengine/core v0.0.0-20261213010916-26ec47ad9a0d
)

require (
	github.com/go-webgpu/goffi v0.6.8 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace (
	github.com/go-webgpu/goffi v0.6.8 => github.com/trogonengine/goffi v0.6.9-0.20261213003626-41d17de267ef
	github.com/gogpu/audio v0.1.0 => github.com/trogonengine/audio v0.1.1-0.20261213010211-7a941c2696e0
)
