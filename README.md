# Watchbit

A resource monitor for Windows that remembers. It shows what the computer is busy with now, and what slowed it down an hour ago. Free, open source, and light enough to stay on: about 15 MB without its window.

**[Website and live demo](https://salahovich.github.io/watchbit/)** · **[Download](https://github.com/Salahovich/watchbit/releases/latest)** for Windows 10 and 11

![The overview, with a made-up computer](site/images/overview.png)

Available as a Windows installer (no administrator rights needed) or a portable zip. It is not signed, so Windows may warn at the first start.

## What it does

| Page | What you see |
|---|---|
| **Overview** | Processor, memory, graphics, disk and network, with one sentence on what is heavy and who causes it. The cards also show temperatures, VRAM, free space and the internet delay. |
| **Apps** | One line per app instead of one per process: processor, memory, GPU, VRAM, disk and network. Four cards add up all apps, those with a window, those in the background and Windows itself. Grey, orange and red say how much a value is. End an app, close its windows, or give it only what other apps leave (efficiency mode). |
| **Timeline** | The last hour up to 7 days on one screen, without the time when Watchbit did not run. Point anywhere to see which apps were busy at that moment, and which moments were slow. |
| **Network** | What this computer has used, per day and per app, for as far back as Windows knows (about 59 days). With an internet plan it also tells when the plan runs out. |
| **Startup** | What starts with Windows, what it costs in memory now, and a switch for each. Add any app from the start menu, or any file. |
| **Advanced** | What could be better on this computer, in plain words: temperatures, health and space of the disks, the last games with their average FPS, the internet delay, memory speed, screens, graphics driver, last restart and battery. |

The window, the notifications and the menu beside the clock speak **English and Arabic**, from right to left where that belongs. Charts run from left to right in both. The language follows Windows, or the settings.

It also warns when an app takes more and more memory for hours, when a disk fails or gets full, and when a part is too hot.

## What it does not do

- **No "boost" and no memory cleaner.** They make a computer slower, not faster.
- **Other devices on the network.** One computer cannot see what the others use; only the router can.
- **Voltages, clocks and benchmark scores.** Few people need them, and other tools show them well.
- **Exact disk use per app.** Windows shows that only to administrators. The disk column of an app therefore also counts pipes and files that come from memory. The disk total is exact.

## How it counts

- **Processor** is the same as in the Task Manager: a processor that runs faster than its usual speed does more work, and that counts.
- **Network per app** comes from Windows, as an average of the last seconds, and adds up to what the network card says.
- **Percent** is a part of what this computer has: its memory, the time of its disk, or the speed of its network card. The switch at the top changes between percent and values.
- **FPS** is what the graphics card really puts on a screen, counted from the events of Windows. Nothing is put into the game.
- **Temperature of the processor** needs [PawnIO](https://pawnio.eu/), a free and signed driver. Watchbit never installs it; it only opens the website. The temperatures of the graphics card and of most SSDs need nothing.

## How it stays safe

- It runs without administrator rights. When something needs them, Watchbit says why first, and then Windows asks. A second, short-lived copy does this one thing and ends: it can end, close or calm an app, switch a startup program of all accounts, or read the sensors, and nothing else. The one that reads the sensors stays until Watchbit ends.
- `internal/act` is the only place that ends programs. It refuses the parts Windows needs, and checks that a process is still the same one before it ends it.
- It sends nothing about you. To measure the internet delay it pings 1.1.1.1 (Cloudflare) and your router; a switch in the settings turns this off. The timeline is in `%LOCALAPPDATA%\Watchbit`, and the settings are in `%APPDATA%\Watchbit`.

## Build

Requires Go 1.26, Node 24 and `wails3` 3.2.

```bash
wails3 build          # bin/watchbit.exe
wails3 task installer # Windows installer (requires NSIS)
wails3 dev            # the app, reloading on changes
npm run dev           # in frontend/: the interface with sample data in a browser
go test ./...         # engine and structure
npm test              # in frontend/
go run ./cmd/weigh    # what one look at the computer costs
```

`WATCHBIT_DATA_DIR` gives a second copy its own folder. `WATCHBIT_INSPECT=<port>` opens the tools of a browser in a build for development.

## Code layout

| Folder | What it is for |
|---|---|
| `internal/probe` | Asks Windows for processes, processor, memory, disks, graphics, network, temperatures and the health of parts |
| `internal/frames` | Counts the pictures a game shows |
| `internal/chip` | The temperature of the processor, through PawnIO |
| `internal/sensors` | Brings readings from the copy with administrator rights |
| `internal/elevate` | Starts that copy; Windows asks the person |
| `internal/duty` | The only things that copy can do |
| `internal/apps` | Makes apps out of processes: names, icons, groups |
| `internal/watch` | Looks every second with a window and every 5 seconds without one |
| `internal/timeline` | One file per day, 10 seconds per entry, and the search for slow moments |
| `internal/usage` | Network history from Windows, and the internet plan |
| `internal/act` | Ends, closes and calms apps |
| `internal/startup` | Programs that start with Windows, and adding more |
| `internal/store` | Settings |
| `internal/lang` | Arabic: one list for the interface, and one for what the engine says. The English text is the key, and a test fails when a translation is missing |
| `internal/app` | The bridge to the interface, and the notifications |
| `internal/structure` | Tests for the size of files and for who may use whom |
| `frontend/src` | The interface, in React and TypeScript |
| `site` | The website, with the interface as a demo |

## Parts by others

`internal/chip/modules` has two modules of [PawnIO.Modules](https://github.com/namazso/PawnIO.Modules), unchanged and under the LGPL 2.1. The licence is next to them.

The fonts are [DM Sans](https://github.com/googlefonts/dm-fonts) and, for Arabic, [Readex Pro](https://github.com/ThomasJockin/readexpro), both under the SIL Open Font License.

## Release

Every push to `master` is checked. To publish, put the new version in `frontend/package.json`, `build/windows/info.json` and `build/config.yml`, and push: the release and the website follow by themselves.

## Licence

[MIT](LICENSE)
