# Contributing

Thanks for helping make a faithful, lightweight CannonSmash desktop port.

## Most useful right now

- Test a native preview on Windows, macOS or Linux and report your **OS version,
  CPU/GPU, window size, input device and any terminal/OpenGL/audio messages**.
- Compare original mouse timing, serves, placement and AI against 0.7.0.
  Describe exact input/timing and player style/difficulty; a screenshot or
  reproducible input sequence is more useful than “physics feels different.”
- Profile LOW/BALANCED/HIGH on genuinely underpowered hardware.
- Improve first-run guidance, accessibility, original presentation details,
  differential tests and packaging.

Please do not silently replace original mechanics with a more intuitive model.
The authoritative source is CannonSmash **0.7.0** at
`31262b4ae8d0ee9b6e08418250385a4f2850f69a`. Some odd behaviors are intentional
preservation choices; document a proposed change and offer an explicit mode if
it alters the baseline. The TypeScript remake is not the physics authority.

## Development checks

```sh
go test ./...
go vet ./...
gofmt -w cmd internal tools
```

For renderer/input/audio work, also launch the real app and inspect it. A unit
test or successful build does not prove correct visual geometry, mouse feel or
speaker quality. Keep the simulation independent of renderer/audio imports.

See [ROADMAP.md](ROADMAP.md) for priorities and
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for boundaries. Native packaging
and CI details are in [docs/RELEASES.md](docs/RELEASES.md).

## Documentation and assets

Update the README, screenshots and relevant fidelity/release documents in the
same change as user-visible behavior. Do not claim physical-device testing
performed only in headless CI. Keep upstream credits and third-party notices
with any new assets or dependency updates. New contributions are accepted
under the project's GPL-2.0-or-later terms; third-party assets need explicit
compatible provenance and permission.

## Issues and security

Use GitHub Issues for reproducible bugs, platform reports and scoped proposals.
Do not post credentials or personal data. This is currently offline
single-player; report security/privacy concerns privately to the repository
owner until a published security contact/process exists.
