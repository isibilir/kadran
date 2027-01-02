<img src="belgeler/logo.png" alt="Kadran logo" width="160">

# Kadran

[Türkçe](README.md) · [Linux version](linux/README.en.md)

## Your PC's live readings at your fingertips

Kadran is a hardware monitoring panel that lets you watch your Windows or Linux PC's temperatures, load, power and in-game FPS live on a second screen, or on a tablet or phone on the same network.

A panel that came about to follow a Windows PC's temperatures, load and FPS from a tablet or phone on the same network.

![Kadran screen with sample data](belgeler/ekran-en.png)

## Features

- **Processor and graphics card:** See load, temperature, clock, power and fan values with a chart of the last 2 minutes.
- **FPS in games:** Current FPS, frame time, average and lowest value appear on their own when a game starts.
- **Live power:** Shows roughly how many watts your PC is using right now.
- **AMD X3D support:** Shows the 3D V-Cache cores and the processor's temperature limit separately.
- **NVIDIA CUDA:** Detects an NVIDIA card by itself. Shows the CUDA version, the number of cores, the programs using CUDA and how much of the card they use.
- **Make it yours:** Change the background, the card colours and where the cards go. You can use your own photo too.
- **The same on every device:** Your settings stay on your PC. The card order on your phone is kept separately.
- **11 languages:** The panel opens in your browser's language.

The languages are Türkçe, English, Deutsch, Français, Español, Русский, Azərbaycanca, 中文, 日本語, 한국어 and हिन्दी.

## How it works

1. [Download](https://github.com/isibilir/kadran/releases/latest) the zip file, extract it to a folder and open Kadran-Setup.exe.
2. Start Kadran.exe. Its window shows an address.
3. Open the address in your tablet's browser and go full screen.

The steps for Linux are on the [Linux page](linux/README.en.md).

## Requirements

Windows 10 or 11, and a tablet or phone on the same network.

Kadran uses these programs to read the values. They are not in this repository. Setup asks you first, then downloads them from their own pages:

| Program | Purpose | Licence |
|---|---|---|
| [PawnIO](https://github.com/namazso/PawnIO.Setup) | Windows driver that reads the processor temperature | GPL 2.0 |
| [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) | Temperatures, load, fans | MPL 2.0 |
| [PresentMon](https://github.com/GameTechDev/PresentMon) | FPS in games (optional) | MIT |

## Setup

Open `Kadran-Setup.exe`. If LibreHardwareMonitor or PresentMon is already on your PC, press **I have it**, go to its folder and pick the program. Then press **Install** and the missing ones are downloaded.

Your Windows network profile must be **Private** (Settings > Network & internet), the tablet can't connect on a public one.

![Setup window](belgeler/kurulum-en.png)

The programs are not digitally signed yet, so Windows may say "Windows protected your PC". **More info > Run anyway** opens them. If you want to build them yourself, it's explained below.

Kadran turns on the web server of the LibreHardwareMonitor you point to but leaves its address, port and password alone. Downloads are kept in the `araclar` folder. PawnIO is a driver, so it goes into Windows itself.

## Use

Open the Kadran shortcut on the desktop and answer **Yes** to the administrator prompt. The window shows an address like `http://192.168.1.20:8090`. Open it in the tablet's browser and press the full screen button at the top right.

Kadran keeps running next to the clock after you close the window. To quit it, right-click the icon there and choose **Quit Kadran**. LibreHardwareMonitor and PresentMon close with it, unless you had opened LibreHardwareMonitor yourself before Kadran.

### Changing the look

The gear at the top right has the background, card colour and transparency. You can use your own photo as the background.

With **Edit cards** you drag cards around and hide them with the eye icon. If a value looks wrong, tap it and pick the right sensor. The FPS card is normally there only while a game runs, so you choose its place on this screen. If you never moved any cards, it takes the place of the fans in landscape.

These settings are kept on the PC in `araclar/ayarlar.json`, so a colour you pick on the tablet shows up on the phone too. Phones have their own card order, and the language is separate on each device.

### Where the watt value comes from

The processor and graphics card are read from their sensors. Most other parts have none, so typical values are added for them, which is why the total starts with ≈. Tap the value to see the breakdown and to enter how many fans your case has.

| Part | Added |
|---|---|
| NVMe drive | 1-8 W depending on use |
| SATA SSD | 0.5-4 W depending on use |
| Hard disk | 5-9 W depending on use |
| Memory | 3 W per module |
| Motherboard | 30 W |
| Fan | 2 W each |
| Power supply loss | 90% efficiency assumed |

Monitors and USB devices are not counted. If your power supply reports its own reading, that is used instead of the estimate. If you don't want to see an estimate, tick "Show measured values only".

### How games are recognised

Games started from Steam, Epic, Riot, Xbox, GOG, Ubisoft, EA and Rockstar folders are recognised. A game somewhere else counts too if it is full screen and reports FPS.

For video and 3D, the list has Premiere Pro, After Effects, DaVinci Resolve, VEGAS Pro, CapCut, Filmora, Kdenlive, Shotcut, OpenShot, Media Composer, Media Encoder, HandBrake, FFmpeg, StaxRip, Blender, 3ds Max, Maya, Cinema 4D, Houdini, ZBrush, KeyShot, Unreal Editor, Unity, SketchUp, Rhino, SOLIDWORKS, Lumion and Twinmotion. The names of programs that aren't on it are never sent to the tablet.

Kadran looks at a program's name, file path and processor use. On NVIDIA cards it also reads which programs use CUDA and how much of the card they use. To do this it checks whether the video and 3D programs on the list have loaded CUDA. It does not touch games.

## If something goes wrong

| Problem | Fix |
|---|---|
| The tablet can't open the page | The network profile must be "Private". Guest Wi-Fi does not work. |
| No temperature | Install PawnIO with `Kadran-Setup.exe` and restart Kadran. |
| No FPS | The game must be full screen or borderless. The reason is at the top of the "Sensors" list. |
| The web server can't be reached | Close the LibreHardwareMonitor that is open and restart Kadran. |
| A game won't start while Kadran is open | Its anti-cheat may be blocking the driver. Quit Kadran and try again. |

## FAQ

**Do I need to install an app on the tablet?** No, a browser is enough.

**Can I open it away from home?** No. Kadran is open only to devices on the same local network.

**Is the watt value exact?** The processor and graphics card are measured, the rest is estimated. For an exact value you need to find another way.

**Why is there no FPS?** The game must be full screen or in a borderless window.

**Which programs does it use?** With your approval, setup downloads PawnIO, LibreHardwareMonitor and PresentMon from their official pages. PresentMon is optional.

## Privacy

Kadran sends no data to any server. For the other programs it needs, please see those programs' own privacy pages. There are no accounts, ads or analytics. The values are visible only on your local network. The panel has no password, so using it on a network you trust is recommended!

Privacy policy: https://isibilir.io/privacy/

## Security

Anyone on the same network can see the values, the name of your game and your background photo, and can change the look. They can't change anything else on the PC.

Connections from outside the local network are refused. Files that setup downloads are checked against their SHA-256 hashes. The administrator permission is there to read the sensors and FPS.

## Removal

Quit Kadran, then delete its folder and the desktop shortcut. To remove the firewall rule, type this in an administrator command prompt:

```
netsh advfirewall firewall delete rule name="Kadran"
```

If you don't want PawnIO either, remove it from **Installed apps** in Windows.

## Building from source

The C# compiler that ships with Windows is enough:

```
powershell -ExecutionPolicy Bypass -File kaynak\derle.ps1
```

The C# source is in `kaynak` and the panel is `uygulama/panel.html`. Open `panel.html?demo` to try the panel with sample data.

To add a language, copy an existing one, change its code and translate the lines. Window texts are in `uygulama/diller.txt`, panel texts are in the `DILLER` table inside `panel.html`.

## Licence

Kadran is made by [isibilir.io](https://isibilir.io) under the [MIT](LICENSE) licence. The Barlow typeface in the panel is under the [SIL Open Font License 1.1](lisanslar/Barlow-OFL.txt).
