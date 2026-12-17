# DZGOI

DZGOI helps you join modded DayZ servers on Linux without hunting down each mod in the Steam Workshop. When you connect, DZGOI checks which mods the server requires and shows you what’s missing.

## Get missing mods

Click **Open** next to a missing mod to go straight to its Steam Workshop page. Click **Subscribe** in Steam and accept any required dependencies. Repeat for each missing mod. DZGOI waits while Steam downloads the mods, then launches DayZ with the server’s mod list.

[![DZGOI waiting to connect to Namalsk with an Open button for each missing mod](docs/screenshots/missing-mods.png)](docs/screenshots/missing-mods.png)

## Connect and save servers

Connect by address, save servers under names you’ll remember, and check player counts before you join.

| Direct Connect | Favorites |
| :--- | :--- |
| [![Direct Connect with a server address, game and query ports, and a custom favorite name](docs/screenshots/direct-connect.png)](docs/screenshots/direct-connect.png) | [![Favorites showing player counts and connection details for the selected Namalsk server](docs/screenshots/favorites.png)](docs/screenshots/favorites.png) |

*Screenshots use sample server data, mod lists, and player counts. Click any image for the full-size view.*

## Get started

With Go and Make installed, run `make run` from the repository root. Follow the first-run setup to select your Steam and DayZ paths and set your player name.

In **Direct Connect**, enter the server address and check the game and query ports. Select **Add to Favorites** and give the server a name before clicking **Connect**. Next time, select it in **Favorites** to reconnect.
