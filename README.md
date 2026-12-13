# Trogon Mixer

Mix game audio from PCM clips and Ogg Vorbis streams. The mixer handles voice limits, bus levels, music ducking and room occlusion. [Audio3D](https://github.com/TrogonEngine/audio3d) handles spatial processing.

Use `github.com/trogonengine/mixer` with the commands in `github.com/trogonengine/core/contracts/audio`. Create a mixer with `mixer.New(format, voiceLimit)`. Submit commands from one producer and call `Render` from one audio callback.

For deterministic playback, pass `m.Render` to `null.Device.Start` and advance the device by an exact number of frames. See [the offline loop test](null/device_test.go).

For native playback, use `mixer.Output` with `gogpu.New()` from the `gogpu` subpackage. Copy the version-specific replacements for GoGPU Audio and GoFFI from [go.mod](go.mod) into the application's main module. Go only applies replacements from the main module or workspace.

Run the suite without a sound device.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them. Use the exact version selected in the SDK's go.mod to reproduce a game build.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
