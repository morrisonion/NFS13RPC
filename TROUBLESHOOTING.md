# Troubleshooting

| Error / symptom | Reason | Solution |
| :--- | :--- | :--- |
| **`Could not find NFS13.exe next to this program`** | The launcher is not in the game folder. | Put `NFS13RPC.exe` in the same folder as `NFS13.exe`. |
| **`Discord not running`** | The Discord desktop client is not running, or it is still starting. | Start Discord, then start `NFS13RPC.exe`. You can also choose **Yes** to launch the game without presence and enable it later from the tray menu. |
| **`Could not start NFS13.exe`** | The game is missing, blocked by Windows, or blocked by antivirus. | Verify the game install, right-click `NFS13.exe` -> Properties and check for an **Unblock** button, then try again. |
| **`NFS13RPC is already running`** | Another copy of the launcher owns the single-instance lock. | Look for the NFS13RPC icon in the system tray and right-click it. |
| **No tray icon** | The icon may be hidden in the notification-area overflow. | Click the `^` arrow near the clock and look for NFS13RPC. On Windows 11, check Settings -> Personalization -> Taskbar -> Other system tray icons. |
| **The default Steam/EA activity is shown** | Discord kept the automatically detected activity, or the custom presence was disabled. | Right-click the tray icon and toggle **Disable** then **Enable**. If it still happens, restart Discord and start NFS13RPC again. |
| **Presence does not update when changing cars** | The game build does not match the heartbeat hook, or the launcher attached before the game finished loading. | Check `NFS13RPC.log` for `Heartbeat hook` and `Vehicle ID` lines. Use the tray **Restart** entry after the game is fully loaded. |
| **A car shows as just `Driving`** | The vehicle ID is not in the built-in list (common with modded cars). | Look up the ID in `VEHICLESFOLDERFILES.txt`; unknown IDs are still shown as `Driving`. |
| **Game closes and the launcher disappears** | This is intentional. | The launcher exits when the game exits. Use the tray menu while the game is running. |

## Log file

NFS13RPC writes `NFS13RPC.log` in the game folder. Useful lines include:

- `Heartbeat hook installed` / `Adopted existing heartbeat hook`
- `Vehicle ID <number>: <car name>`
- `Presence: <state>`
- `Discord unavailable: ...`

If you report a problem, include the last 30 lines of that log.
