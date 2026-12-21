# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Usage data, off unless you turn it on: asked once on first run, with a row in Settings to change it. When on, it sends a random install ID, the app's name and version, the device model and Onion version, and which screens you open and for how long. The data passes through Cloudflare; the server keeps the country and not your address. The README's Privacy section says the same.
- An About screen (Settings) with the release, device, Onion version and free memory.
- X on a device shows a QR code of its address, or of its web page when it serves one.
- A device with a private, random MAC says so, with its maker shown as not known.

### Changed

- New devices are counted per network, so home's devices no longer show as New elsewhere.
- Awake after a wake-up also counts a ping reply or an ARP answer from the device.

## [1.3.1] - 2026-12-16

### Fixed

- An HTTPS error caused by the device's clock being behind now says so, with the date the device thinks it is and how to set the clock (MiniDeck 1.3.3).

## [1.3.0] - 2026-11-28

### Added

- After a wake-up, the Wake tab says Waking… beside the device, then Awake once it answers at the address a scan last saw it at, or No answer after three minutes. It checks that one address every 3 seconds.

### Changed

- MiniDeck 1.3.2 and golang.org/x/net 0.63.0.
- A device saved without a name is listed under its MAC address.
- The device page and the Add a device row no longer repeat or cut their text.
- The Wake tab updates its "Seen 3 h ago" times while it stays open.

### Fixed

- During a scan, Up and Down could skip a row or stay put when the scan had just found a device above the selection.

## [1.2.0] - 2026-11-19

### Added

- The Wake tab says when a scan last saw each saved device ("Seen 3 h ago"), and devices.json keeps the address it was last found at.

### Changed

- Scans start at most a few hundred probes a second, besides the cap on probes open at once, so they never flood the Wi-Fi.

### Fixed

- A scan that ended while the Wake tab was open now shows Awake at once, and is kept in seen.json even when you exit straight after.

## [1.1.1] - 2026-11-12

### Changed

- Reaches the WireGuard and NetBird networks MiniScale 1.2 can join, through its proxy (MiniDeck 1.1.0).

## [1.1.0] - 2026-11-12

### Added

- Devices no earlier scan found are marked New. The MAC addresses scans find are kept in seen.json, at most 512.
- A device saved for Wake is listed under its saved name.
- The Wake tab shows Awake beside saved devices the last scan found.
- The Devices subtitle says how long ago the scan ended.
- L2 and R2 jump to the top and bottom of a list.

## [1.0.2] - 2026-11-08

### Changed

- Wi-Fi off says to turn it on in the main menu's Settings.
- Unreadable saved devices say to fix devices.json before saving a device.
- Failed wake-ups, removals and saves say what to do next.
- An open port reads "Port 22 open".
- Grey and red small text is easier to read (MiniDeck 1.0.3).

## [1.0.1] - 2026-11-02

### Fixed

- The on-screen keyboard now shows how to leave it: B on an empty field goes back, and the footer shows B Back, or MENU Cancel once there is text (MiniDeck 1.0.1).

## [1.0.0] - 2026-11-02

### Added

- The first release: a device scan with makers and open ports, Wake-on-LAN, and Settings to sort the devices (address, name or maker) and turn the port check off.

[Unreleased]: https://github.com/zakijss/MiniRadar/compare/v1.3.1...HEAD
[1.3.1]: https://github.com/zakijss/MiniRadar/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/zakijss/MiniRadar/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/zakijss/MiniRadar/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/zakijss/MiniRadar/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/zakijss/MiniRadar/compare/v1.0.2...v1.1.0
[1.0.2]: https://github.com/zakijss/MiniRadar/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/zakijss/MiniRadar/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/zakijss/MiniRadar/releases/tag/v1.0.0
