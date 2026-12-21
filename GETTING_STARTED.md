# Get started with Trogon Mixer


Mix game audio from PCM clips and Ogg Vorbis streams, with voice limits, buses, music ducking, room occlusion, effects and reverb. [Audio3D](https://trogonengine.github.io/docs/audio3d/) places the sounds in space.

[All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/mixer/)

## Install

Use Go 1.27 or later. Run this command inside your Go module.

```sh
go get github.com/trogonengine/mixer@latest
```

## Try it

From the repository root, run the [offline loop test](null/device_test.go). It checks a looping sound across partial callbacks without opening a sound device.

```sh
go test -v ./null -run '^TestOfflineLoopAcrossPartialCallbacks$'
```

## Playback

Create a mixer with `mixer.New(format, voiceLimit)`. Send it the commands of `github.com/trogonengine/core/contracts/audio` from one goroutine, and call `Render` from one audio callback.

For deterministic playback, pass `m.Render` to `null.Device.Start` and advance the device by an exact number of frames.

For native playback, use `mixer.Output` with `gogpu.New()` from the `gogpu` subpackage. `Output.SetRate` moves a running game to another device rate. Voices, filters, compressors and limiters carry on; echoes and reverb tails in flight are lost, and on headphones the far ear drops out for under a millisecond.

[Bus effects and room reverb](EFFECTS.md)

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

The tests need no sound device.

No license has been chosen for this module yet.
