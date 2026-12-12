# Blinky
Blinky is a lightweight open source break reminder designed to protect your eyesight. It is a fast alternative to Stretchly, built with Go and Wails v2.

This is a free and open source project, feel free to contribute.

## How to install
1. Download the latest release for your OS (Windows, macOS, Linux) from the repo's releases.
2. Run the installer or extract the binary.
3. Launch the app. Autostart is enabled by default, you can change this in settings.

## Build from source
This is required only for contributors.

1. Install Go (1.21+) and Wails CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).
2. Clone the repo using `git clone`.
3. Open terminal in the project directory.
4. Run `wails build -tags webkit2_41` (the tag is required for Linux).
5. The compiled binary will be in `build/bin/`.

## Linux and Wayland
Blinky uses Wails v2, which relies on GTK3 and WebKit2GTK. On Wayland compositors like Niri or Sway, fullscreen overlays might not work correctly without XWayland.

If you use a native Wayland compositor, launch the app like this:
```bash
GDK_BACKEND=x11 ./build/bin/blinky
```

## License
This project is licensed under the MIT License. See the LICENSE file for details.