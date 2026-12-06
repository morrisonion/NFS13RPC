<p align="center">
  <img src="img/header.png" alt="NFS13RPC" width="100%">
</p>

# NFS13RPC

A standalone **Discord Rich Presence** launcher for **Need for Speed: Most Wanted (2012)**.

NFS13RPC sits quietly next to the game, shows a splash screen, waits in the system tray, and tells Discord which car you are currently terrorising Fairhaven with.

## Features

- **Separate launcher** - the game stays `NFS13.exe`, the launcher is `NFS13RPC.exe`.
- **Custom presence only** - the activity is sent under the game's process ID, so the Steam/EA auto-detected activity is replaced instead of duplicated.
- **Splash screen** - `startup.png` with a white loading bar while the launcher wakes up.
- **System tray controls** - right-click the tray icon for `Disable` / `Enable`, `Restart`, and `Exit`.
- **Live vehicle detection** - reads the current vehicle from the running game and shows its real name.
- **Attach or launch** - starts `NFS13.exe` if it is not running, or attaches to it if it already is.
- **Single instance** - launching the launcher twice will not create a second tray icon.

## Installation

1. Open your game directory:
   - Steam: `C:\Program Files (x86)\Steam\steamapps\common\Need for Speed Most Wanted`
   - EA App: `C:\Program Files\EA Games\Need for Speed Most Wanted`
   - Or wherever you installed the game.
2. Download `NFS13RPC.exe` from the [latest release](https://github.com/morrisonion/NFS13RPC/releases/latest).
3. Put `NFS13RPC.exe` in the same folder as `NFS13.exe`.
4. Make sure Discord is running.
5. Start `NFS13RPC.exe`.

That's it. NFS13RPC starts the game for you.

If the game is already running, NFS13RPC simply attaches to it.

## Starting with the game

Launch options cannot do this. On Windows, Steam and the EA App append launch options as arguments to `NFS13.exe`; they cannot make that game entry run `NFS13RPC.exe` instead. (`%command%` only has that meaning in Steam on Linux/Proton.)

Instead, start `NFS13RPC.exe` in place of the game:

### Steam

1. In Steam, open **Games > Add a Non-Steam Game to My Library**.
2. Click **Browse**, select `NFS13RPC.exe` inside the game folder, then click **Add Selected Programs**.
3. Launch the new entry from your library. NFS13RPC starts `NFS13.exe` and stays in the tray while you play.
4. Optional: right-click the entry, open **Properties**, and rename it to *Need for Speed: Most Wanted*.

### EA App

The EA App cannot change the launch target of its existing game entry. Create a shortcut to `NFS13RPC.exe` instead:

1. Right-click `NFS13RPC.exe` and choose **Show more options > Send to > Desktop (create shortcut)**.
2. Start the game from that shortcut. You can also pin it to the taskbar or Start menu.

Keep Steam or the EA App running in the background so the game keeps its normal platform features.

## Tray menu

Right-click the NFS13RPC icon in the notification area:

| Entry | What it does |
| :--- | :--- |
| **Disable** | Clears the custom presence and stops updating it. The entry becomes **Enable** so you can turn it back on. |
| **Restart** | Restarts the launcher without closing the game. |
| **Exit** | Clears the presence, removes the tray icon, and closes the launcher. |

The icon only exists while NFS13RPC is running.

## A note about the original game activity

Discord can show activities that are detected automatically by Steam or the EA app. NFS13RPC sends its own `SET_ACTIVITY` command using the **game's process ID**, which makes Discord treat the custom presence as the game's presence. The automatic activity is therefore replaced, leaving only the NFS13RPC one visible.

If you ever see the default activity again, right-click the tray icon and toggle **Disable** then **Enable**.

## Building from source

Requirements:

- [Go](https://go.dev/) 1.21 or newer.
- Optional: MinGW `windres` if you want to regenerate the icon resource (`winres.syso` is committed, so this is not required).

```bat
build.bat
```

Or manually:

```bat
windres -F pe-x86-64 -i winres.rc -o winres.syso
go build -trimpath -ldflags "-H=windowsgui -s -w" -o release\NFS13RPC.exe .
```

The result is `release\NFS13RPC.exe`, next to its documentation and the `img` folder.

## Release folder

`build.bat` assembles the distribution bundle:

```
release/
  NFS13RPC.exe
  README.md
  TROUBLESHOOTING.md
  LICENSE
  VEHICLESFOLDERFILES.txt
  img/
    header.png
    icon.ico
    icon.png
    startup.png
```

Only `NFS13RPC.exe` is needed to run the launcher. The other files are documentation and artwork.

## Troubleshooting

See [TROUBLESHOOTING.md](TROUBLESHOOTING.md).

The launcher writes a small log next to itself: `NFS13RPC.log`.

## Vehicle ID reference

`VEHICLESFOLDERFILES.txt` contains the vehicle bundle IDs found in the game's `VEHICLES` folder. It is handy if a modded car shows up as just `Driving`.

## Notes

- This repository does not contain any game files.
- The launcher only reads the game's process memory to find out which vehicle is active. It does not modify game files on disk.
- Need for Speed: Most Wanted (2012) is property of Electronic Arts. This is an unofficial fan tool.

## License

GNU General Public License v3.0 - see [LICENSE](LICENSE).
