# Get started with Trogon Mixer

Mix game audio from PCM clips and Ogg Vorbis streams, with voice limits, buses, music ducking, room occlusion, effects and reverb. [Audio3D](https://github.com/TrogonEngine/audio3d) places the sounds in space.

[Documentation](https://trogonengine.github.io/docs/mixer/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/mixer@latest
```

Needs Go 1.27 or later.

## Use it

Create a mixer with `mixer.New(format, voiceLimit)`. Send it the commands of `github.com/trogonengine/core/contracts/audio` from one goroutine, and call `Render` from one audio callback.

## Playback

For deterministic playback, pass `m.Render` to `null.Device.Start` and advance the device by an exact number of frames. See [the offline loop test](null/device_test.go).

For native playback, use `mixer.Output` with `gogpu.New()` from the `gogpu` subpackage. `Output.SetRate` moves a running game to another device rate. Voices, filters, compressors and limiters carry on; echoes and reverb tails in flight are lost, and on headphones the far ear drops out for under a millisecond.

## Effects

`SetChain` replaces the effects of one bus, up to four in order: low-pass, high-pass, band-pass, peaking and shelf filters, compressor (with another bus as side chain), delay, saturator and look-ahead limiter. `SetReverb` gives one of 32 rooms its acoustics.

```go
m.Submit(audio.Command{Kind: audio.SetChain, Bus: audio.Music, Chain: audio.Chain{
	{Kind: audio.LowPass, Frequency: 600},
	{Kind: audio.Compressor, SideChain: audio.Voice, Threshold: -40, Ratio: 4, Attack: .01, Release: .3},
}})
m.Submit(audio.Command{Kind: audio.SetChain, Bus: audio.Master, Chain: audio.Chain{
	{Kind: audio.Limiter, Threshold: -1, Release: .2},
}})
m.Submit(audio.Command{Kind: audio.SetReverb, Room: 2, Reverb: audio.Cave})
```

- A sound reaches the reverb through `Sound.Send`. A spatial sound uses the room of its pose, any other sound the listener's room. Doors between a room and the listener muffle its reverb as they do its sounds. Start from `SmallRoom`, `Hall`, `Cave`, `Tunnel` or `Outdoors`.
- Bus levels come before the chain. The send is taken after distance and bus level, before the chain and the ducking of music.
- Changes glide over 20 ms, reverb settings over 50 ms, and reverb behind doors or in another room over 100 ms. Resending the same settings does nothing.
- `Damping` shortens the reverb at 5 kHz and spares the lows: a large room with a short `Decay` loses less at 5 kHz than it asks for.
- Values outside a documented range are clamped. A command with NaN, an infinity or an unknown kind is refused and counted by `Dropped`; `Validate` names the field.
- The limiter adds 1.5 ms of latency. Set its ceiling at -1 dBFS or lower: the mixer's last stage bends samples above 0.9, so that a mix without a limiter never passes full scale.
- `Submit` allocates the buffers of a delay, a limiter or a room the first time it is used. `Render` never allocates. At 48 kHz stereo a delay takes 0.8 MB and a room 0.4 MB.

`Sound` also takes `Speed`, `FadeIn` and `FadeOut`. `Move` changes `Speed` and `Send` along with the pose and gain, so fill them in each time. Any speed but 1 reads the clip through a cubic spline. A fading sound competes for a voice with the level it has at the moment, so a long fade out does not keep a new sound silent.

Without these commands and fields the output is bit for bit that of a mixer without effects. A command takes effect at the next `Render`; beyond that, the size of the callbacks changes the output only through voice stealing and the panning of moving sounds.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

The tests need no sound device.

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
