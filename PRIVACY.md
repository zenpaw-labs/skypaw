<h2 align="center">skypaw: Privacy Policy</h2>

Last updated: December 13, 2026

This policy applies to skypaw, the weather CLI/TUI tool by Zenpaw Labs, starting from version 1.1.0. Differences between versions are noted below.

**In short:** skypaw needs a location to show the weather. It sends this location directly from your device to the services listed here. Zenpaw Labs has no servers for skypaw and doesn't receive, collect or sell your data. There are no accounts, ads, analytics or telemetry.

## 🌍 What is sent, and where
Like any website, each service also sees your IP address.

| Service | When | What is sent |
|---|---|---|
| [ipinfo.io](https://ipinfo.io) | The city is not set, and provider `3` (default) is selected. | Only the request itself. The service finds an approximate location by your IP address. |
| [ipwho.is](https://ipwho.is) | The city is not set, and provider `1` is selected. | Same as above. |
| [GeoJS](https://geojs.io) | The city is not set, and provider `2` is selected (in versions after 2.0.0). | Same as above. |
| [Open-Meteo Geocoding](https://open-meteo.com/en/docs/geocoding-api) | The city is set, or you search for a location in the app. | Name of the city, or the text you type in the search. |
| [Open-Meteo](https://open-meteo.com) | Always, and then on every weather update (every 30 seconds by default). | Latitude and longitude, temperature and wind units. |
| [BigDataCloud](https://www.bigdatacloud.com) | Windows only, when the location detection of Windows is turned on. | Latitude and longitude, to find the name of the place. |
| [GitHub](https://github.com) | Only when you run `skypaw --version`. | Only the request itself, to check for a new version. |

All these requests use HTTPS. The only exception is described [below](#version-110).

### Location detection of Windows
With `windows_local_location_detection`, skypaw asks Windows for your coordinates. They can be more precise than a location found by IP address. The coordinates are sent to Open-Meteo and BigDataCloud.
- In version 1.1.0 this option is **on** by default.
- Starting from version 2.0.0 it is **off** by default. If your config was created by an older version, the value saved there is kept.

### Version 1.1.0
In this version provider `2` is ip-api.com, which works over unencrypted HTTP. It is used only if you select it. Version 2.0.0 doesn't have provider `2`, and in later versions it is GeoJS, which uses HTTPS.

### Policies of these services
How long these services keep requests is described in their own policies: [ipinfo.io](https://ipinfo.io/privacy-policy), [ipwho.is](https://ipwhois.io/privacy), [GeoJS](https://www.geojs.io/privacy/), [Open-Meteo](https://open-meteo.com/en/terms), [BigDataCloud](https://www.bigdatacloud.com/privacy-and-cookie-policy), [GitHub](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).

## 💾 What is stored on your device
Everything is stored in one folder. These files are not encrypted and are never uploaded by skypaw.

| OS | Folder |
|---|---|
| Windows | `%APPDATA%\Zenpaw Labs\skypaw` |
| Linux | `~/.config/Zenpaw Labs/skypaw` |
| macOS | `~/Library/Application Support/Zenpaw Labs/skypaw` |

| File | What is inside | How long |
|---|---|---|
| `config.json` | Your options, including the city if you set it, and its region, country and coordinates if you chose it in the app. | Until you delete it. |
| `last_weather_update.json` | The last location (city, region, country, coordinates) and its weather. | Replaced on every update. There is no history. The last one is kept until you delete it. |
| `debugger` | Logs, which can include coordinates and the city. Created only with `--debugger` or `always_run_debugger`. | Until you delete them. |
| `profiler` | CPU and memory profiles. The memory profile doesn't include your location. Created only with `--profiler`. | Until you delete them. |

## 🗑️ How to delete your data
Close skypaw and delete the folder above. Uninstalling skypaw doesn't delete it. We can't delete anything for you, because we don't have your data. For data kept by the services, contact them directly.

## ⚙️ What you can control
These options are in the [config](CONFIG.md):

| Option | What it does |
|---|---|
| `city` | Set a city, and skypaw doesn't detect your location. |
| `location_provider_id` | Selects the service that finds your location by IP address. |
| `windows_local_location_detection` | Set to `false` to not ask Windows for coordinates. |
| `use_weather_cache` | Set to `false` to not save the location and the weather to disk. Delete `last_weather_update.json` to remove what is already saved. |
| `always_run_debugger` | Keep it `false` to not write logs. |

The most private setup:
```json
{
    "city": "London",
    "windows_local_location_detection": false,
    "use_weather_cache": false
}
```

## 📝 Changes and questions
Changes to this policy are published in this file, and all of its versions are in the history of the repository. If you have a question, [open an issue](https://github.com/zenpaw-labs/skypaw/issues). Issues are public, so don't include personal data.
