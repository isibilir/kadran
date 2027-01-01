# Kadran for Linux

[Türkçe](README.md) · [Windows version](../README.en.md)

Kadran is a hardware monitoring panel that lets you watch your Windows or Linux PC's temperatures, load, power and in-game FPS live on a second screen, or on a tablet or phone on the same network.

The panel is the one from the Windows version (11 languages, colors, card layout). You don't need LibreHardwareMonitor or PresentMon.

The Linux version is new and hasn't been tried on a real desktop yet. If a value is missing or wrong, [open an issue](https://github.com/isibilir/kadran/issues) and include your motherboard and graphics card model.

## Install

The files are on the [Releases](https://github.com/isibilir/kadran/releases/latest) page.

| Distribution | File | From a terminal |
|---|---|---|
| Ubuntu, Mint, Pop!_OS, Debian | `Kadran-1.0.0-Linux.deb` | `sudo apt install ./Kadran-1.0.0-Linux.deb` |
| Fedora, Nobara | `Kadran-1.0.0-Linux.rpm` | `sudo dnf install ./Kadran-1.0.0-Linux.rpm` |
| openSUSE | `Kadran-1.0.0-Linux.rpm` | `sudo zypper install --allow-unsigned-rpm ./Kadran-1.0.0-Linux.rpm` |
| Arch, SteamOS and others | `Kadran-1.0.0-Linux.tar.gz` | extract it and run `./kadran` in the folder |

Open Kadran from the applications menu and a page comes up in your browser with the address for your tablet. The same page has a few setup options. Tick the ones you want and press **Install**; Linux asks for your administrator password.

"Tablet connection" lets devices on your local network reach port 8090 if ufw or firewalld is on. With the firewall off you can skip it.

"Processor power" adds the watt reading. Linux shows that counter to root only, so this installs a service called `kadran-guc`. It stops a minute after the panel is closed.

"Fan and SATA drive sensors" tries the `nct6775`, `nct6683`, `it87` and `drivetemp` drivers and sets the ones that load to start at every boot. If you use the `tar.gz` you also get "Applications menu", which copies Kadran to `~/.local/bin` and adds it to the menu.

## Use

Type the address from the page into your tablet's browser (something like `http://192.168.1.20:8090`). Closing the tab doesn't close Kadran. For that, press **Quit Kadran** on the page or use the icon next to the clock. GNOME only shows the icon if you have an extension for it.

On a machine without a monitor, run `kadran --sunucu`. It starts without the page and the icon.

### FPS in games

Install [MangoHud](https://github.com/flightlessmango/MangoHud) from your package manager. Then right-click the game in Steam and put this in Properties > Launch Options:

```
kadran oyun %command%
```

With the `tar.gz`, copy the command from the Kadran page, where it has the full path. If you'd rather not do this for every game, start Steam with `kadran oyun steam` and all Vulkan and Proton games are measured.

MangoHud normally draws text over the game. Kadran hides it, unless you have your own MangoHud config file, in which case that is used.

Be careful with anti-cheat: MangoHud loads into the game, so check the game's rules first. There is no FPS with the Flatpak or Snap version of Steam.

## Data sources

Load, memory, drive and network figures are read from `/proc` and `/sys`. Temperatures and fans come from the kernel's `hwmon` drivers.

For NVIDIA cards Kadran uses `nvidia-smi` from the official driver, which reports fan speed in percent. AMD cards are read through `amdgpu`, Intel through `i915` or `xe`. The Intel load figure is approximate, and integrated Intel graphics have no temperature reading of their own.

FPS is read from the log MangoHud writes to `~/.cache/kadran/fps`. Logs older than a day are deleted. Appearance and card order are kept in `~/.config/kadran/ayarlar.json`.

Sensors aren't read while the panel is closed on every device.

## Troubleshooting

| Problem | Fix |
|---|---|
| No fans | Install "Fan and SATA drive sensors" from the Kadran page. If your motherboard has no Linux driver, there won't be a fan reading. |
| A fan is called "Fan #2" | Linux doesn't know fan names on most motherboards. Pick the right one while editing the cards in the panel. |
| Processor power is empty | Install "Processor power". |
| NVIDIA values are empty | Run `nvidia-smi` in a terminal. If it fails, fix the driver first. nouveau only gives temperature and fan. |
| The tablet can't open the page | Check that it's on the same network and not on guest Wi-Fi. If you use a firewall other than ufw or firewalld, open port 8090 yourself. |

## Security

The panel has no password. Anyone on your network can see the readings and the name of the game you're playing, and can change how the cards look. Don't run it on a network you don't trust.

Connections from outside the local network are refused, and Kadran sends nothing to the internet. The setup page only opens on this computer.

Kadran runs as your own user. The only part that runs as root is the `kadran-guc` service, and all it reads is the processor's energy counter.

## Uninstall

Remove the deb or rpm with your package manager. The service and the firewall rule go with it. For the `tar.gz`:

```
sudo ~/.local/bin/kadran yetkili kaldir
rm ~/.local/bin/kadran ~/.local/share/applications/kadran.desktop
```

## Build

Run `sh derle.sh` with Go 1.25 or later. You also need [nfpm](https://nfpm.goreleaser.com) for the deb and rpm. The script generates the panel from the Windows version's `uygulama/panel.html`.

## License

[MIT](../LICENSE). Licenses of the libraries used are in `lisanslar.txt`. Made by [isibilir.io](https://isibilir.io), privacy policy at https://isibilir.io/privacy/.
