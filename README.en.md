# SharkCool

[简体中文](README.md) | **English**

Independent control app for the Black Shark Fengshen Pro (BRB02), supporting **Linux and Windows**.

Native desktop UI. Control the cooler over USB or Bluetooth, view fan speed and host temperatures, and adjust lighting, screen and cooling settings.

[Download latest](https://github.com/Lemonadepu21/sharkcool/releases/latest) · [Report an issue](https://github.com/Lemonadepu21/sharkcool/issues) · [MIT License](LICENSE)

## Features

- **Fan control**: real-time speed, one-click switch between the four presets, custom fixed speed, four-point temperature curve configuration.
- **RGB lighting**: six built-in effects, single-color / multi-color, brightness and speed adjustment, reads the current settings automatically.
- **Screen control**: turn the screen and lighting off independently, set three rows of display metrics, push host system information.
- **Custom boot screen**: image preview, USB upload, backup and restore of the original image.
- **Host monitoring**: CPU / GPU temperature, usage, memory and disk information.
- **Desktop integration**: standalone window and icon, system tray, launch at login; keeps running after the window is closed.
- **Connection recovery**: USB / BLE auto-connect and retry on disconnect; reads the device's current state after reconnecting.

The four presets correspond to the device's built-in configuration slots; fixed speeds and curves each have four slots. Selecting a preset takes effect immediately; edit a configuration first, then apply it.

## Download

Get the matching file from [Releases](https://github.com/Lemonadepu21/sharkcool/releases/latest):

| Platform | File | Notes |
| --- | --- | --- |
| Windows 10 / 11 x64 | `SharkCool-1.14.1-windows-x64-setup.exe` | Recommended; launch from the desktop or Start menu after installing |
| Windows 10 / 11 x64 | `SharkCool-1.14.1-windows-x64.zip` | Portable; extract fully, then run `SharkCool.exe` |
| Linux x86_64 | `sharkcool-linux-amd64.tar.gz` | Native desktop app and CLI |
| Linux ARM64 | `sharkcool-linux-arm64.tar.gz` | Background service and CLI only; build the desktop UI yourself |
| Source | `sharkcool-source.tar.gz` | Vendored dependencies, build scripts and examples |

Release files include SHA-256 checksums. Linux desktop packages are built on Ubuntu 24.04 and use the system Qt 6.

## Setup and connection

### Windows

1. Double-click the installer EXE and follow the wizard.
2. Connect to your computer via the USB-IN data port, or first pair `BS BRB02 Cooler Pro` in the system Bluetooth settings.
3. Open SharkCool from the desktop or Start menu.

The installer prepares the Qt, C++ and .NET runtimes and the CPU/GPU sensor service automatically, and installs the officially signed PawnIO driver. Installation requires a one-time administrator authorization; afterwards you can start the app directly, with no separate setup of the sensor components or extra monitoring software. Daily use and launch at login run with standard privileges.

For the portable build, extract the full archive and double-click `SharkCool.exe`. On first launch it initializes or updates the temperature sensor component automatically and asks for authorization as prompted; later launches reuse the existing service, and launch at login does not prompt for elevation. Cancelling initialization still leaves the cooler controls available. `Install-Shortcuts.cmd` creates shortcuts. See the [Windows notes](packaging/windows/README-Windows.md) for details.

### Linux

The desktop UI needs Qt 6 Widgets, Network and Svg; Bluetooth needs BlueZ and the system D-Bus.

On Ubuntu / Debian, install the runtime dependencies:

```sh
sudo apt install libqt6widgets6 libqt6network6 libqt6svg6 bluez
```

On Arch Linux:

```sh
sudo pacman -S qt6-base qt6-svg bluez bluez-utils
```

Extract the downloaded archive and run this from the archive directory:

```sh
sh scripts/install.sh --desktop
```

After installing, launch SharkCool from the app menu or desktop. To update, run the installer again and, after fully quitting the app, reopen it.

For USB, install the device permission rules on first use and reconnect the cable; the app itself does not need root:

```sh
sudo install -m 644 packaging/70-sharkcool.rules /etc/udev/rules.d/70-sharkcool.rules
sudo udevadm control --reload-rules
sudo udevadm trigger --subsystem-match=hidraw
```

For Bluetooth, pair `BS BRB02 Cooler Pro` in the system settings first; no USB permission rules are needed.

### Daily use

- **Connecting**: use a data-capable cable in the cooler's **USB-IN** port; the standalone power port may only supply power. Both Bluetooth and USB work.
- **Tray**: closing the window keeps the app running; the tray menu reopens the window, toggles launch at login or quits completely. If no tray is available on the desktop at login, the window opens directly.
- **Launch at login**: enable it in the app's Settings or the tray menu; the app stays in the tray after login. Installation does not enable it by default.
- **Boot screen**: choose an image and preview it; the original image is backed up automatically before uploading. The transfer may take a few minutes, so wait for it to finish. If it fails, reconnect and restore the original image.
- **Boot screen display**: after uploading finishes, the device enters the boot screen after about 10 seconds of inactivity. If you change settings with the device's physical buttons, click "Refresh device" to read the current configuration.
- **Avoid conflicts**: close the official control software and any other program using the cooler before using SharkCool.

## CLI and development

After installation, `sharkcool` is available; on Windows the CLI entry point is `sharkcool-service.exe`. See `sharkcool help` for all commands and options.

```sh
sharkcool doctor                         # check device and connection permissions
sharkcool gui --transport usb            # open the app over USB
sharkcool gui --transport ble            # open the app over Bluetooth
sharkcool status --transport usb         # query status
sharkcool switch --transport usb lcd off # turn the screen off
sharkcool gui --demo                     # demo UI without a cooler
```

The local control service listens on `127.0.0.1:17865` only. The native window uses Qt Widgets; the optional web UI opens explicitly with `sharkcool gui --browser`.

A standalone Go driver package lives in [`brb02/`](brb02) and can be used by other applications. See the [usage example](examples/driver) and [protocol documentation](PROTOCOL.md).

Linux builds require Go 1.22+, CMake, a C++17 compiler and Qt 6.4+ Widgets / Network / Svg; running tests also needs Qt Test, Node.js and `dbus-daemon`. Go dependencies are vendored in `vendor/`.

```sh
make build    # native desktop app and background service
make driver   # background service and CLI only
make test     # driver, UI and connection recovery tests
make check    # static checks
make release  # Linux desktop package, ARM64 CLI package and source package
```

Windows builds require VS 2022 C++ tools, Go, CMake, Python, Node.js, .NET 10 SDK, Inno Setup 6 and Qt 6.8.3 (Widgets / Network / Svg / Bluetooth / Test):

```powershell
./scripts/build-windows.ps1 -QtRoot C:/Qt/6.8.3/msvc2022_64
```

## License and credits

The project source is licensed under the **[MIT License](LICENSE)**, which permits use, modification and redistribution provided the copyright and license notices are retained.

Third-party components follow their own licenses; see the [Windows third-party notice](packaging/windows/THIRD-PARTY.md) and [`packaging/licenses/`](packaging/licenses). The Shasha-chan artwork and Black Shark marks are not covered by the source code's MIT license and remain with their respective owners; see the [asset notice](packaging/ASSET-NOTICE.md).

Thanks to [H-table/sharkcool](https://github.com/H-table/sharkcool) for early protocol research. This project is an unofficial device control tool and is not affiliated with Black Shark.
