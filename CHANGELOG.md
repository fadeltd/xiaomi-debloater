# Changelog

All notable changes to the Xiaomi Debloater app are documented here. Package
list updates (`bloatware.json`) reach the app without a release, so they are
not listed.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and
this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed
- Device Lock Controller (`com.google.android.devicelockcontroller`) is now
  classified as danger instead of safe. Removing or disabling it can bootloop
  HyperOS 3 devices.

## [1.1.4] — 2026-12-05

### Fixed
- When an uninstall, disable, enable or restore fails, the log now says why,
  for example that HyperOS protects the package or that the app is a device
  admin, instead of only "exit status 1".
- An action the phone refused is no longer shown as a success when adb
  reports no error.
- Uninstalling an app that is already removed for your user now counts as
  done and moves it to the Removed tab, instead of showing an error.

## [1.1.3] — 2026-12-05

### Fixed
- On macOS, the app now finds adb installed with MacPorts, or anywhere else on your
  shell's PATH, when you open the app from Finder or the Dock.

## [1.1.2] — 2026-11-12

### Security
- The Snap package now includes the libsoup security update from
  USN-8890-3 and the perl-base security update from USN-9006-1.
  Other packages are rebuilt but unchanged.

## [1.1.1] — 2026-11-07

### Security
- The Snap package now includes the libsoup security update from
  USN-8890-1. Other packages are rebuilt but unchanged.

### Fixed
- Releases are submitted to winget in the manifest format the winget
  repository now requires, so new versions are no longer rejected there.

## [1.1.0] — 2026-09-27

### Added
- Install with a package manager: Homebrew (`brew install --cask fadeltd/tap/xiaomi-debloater`),
  winget, Scoop, or Snap (as `android-debloater`). Each one installs adb as well.
- `.deb` and `.rpm` packages for Linux, with a desktop entry and icon.
- Releases are built and published by GitHub Actions from this changelog.

### Changed
- The macOS bundle identifier is now `io.github.fadeltd.xiaomi-debloater`
  instead of the Wails default `com.wails.xiaomi-debloater`.

## [1.0.0] — 2026-09-27

### Added
- First release for Windows, macOS and Linux.
- 640+ MIUI and HyperOS packages with descriptions and a safe, caution or
  danger rating.
- Package list updates downloaded from this repository without reinstalling.
- Disable, uninstall, enable and restore per app, or remove many at once.
- Removed tab with a Restore button for every app uninstalled for user 0.
- Filters for Bloatware, OEM, System, User and Disabled packages, and search.
- Built-in guide to debloating MIUI and HyperOS safely.
- Device detection for model, MIUI or HyperOS version and Android version.
- Operation log of every action.
