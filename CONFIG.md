<h2 align="center">skypaw: Config</h2>

Run `skypaw --config` to see where your config is. All options are optional: skip an option, and the default value is used. Case doesn't matter in values like `Analog` or `Auto`.

## ⚙️ Definition of options

### 🌍 Location and weather

| Option | Default | Description |
|---|---|---|
| `city` | `""` | Static location, where we pick weather. Leave empty for autodetect. You can also choose it in the app with `L`. |
| `picked_location` | | Exact place chosen with `L`. skypaw writes it itself and removes it when you change `city`. |
| `location_provider_id` | `3` | `1`–`3`. See [here](#-location-providers). |
| `windows_local_location_detection` | `false` | Windows only. Runs a PowerShell command to get coordinates from the system. It may be more precise, but loading takes longer. |
| `units` | `Metric` | `Metric` or `Imperial` |
| `wind_unit` | `Auto` | `km/h`, `m/s`, `mph` or `kn`. `Auto` picks `km/h` or `mph` according to `units`. |
| `weather_names` | `{}` | Your own weather descriptions. [See here](#-weather-names). |
| `unit_names` | `{}` | Your own names of units. [See here](#-units-and-wind). |
| `wind_arrows` | `["↓", "↙", "←", "↖", "↑", "↗", "→", "↘"]` | 8 signs of the wind direction. [See here](#-units-and-wind). |
| `refresh_interval` | `30` | Seconds between weather updates (10–86400). |
| `request_timeout` | `10` | Seconds to wait for a response from the network or from the location detection of Windows (1–120). |
| `use_weather_cache` | `true` | Saves the weather to disk. The saved forecast is shown right after the start, while the new one is loading. Without internet the chart and the current weather are taken from the saved hourly forecast. |

### 📊 Diagram

| Option | Default | Description |
|---|---|---|
| `hide_diagram` | `false` | Hides the temperature graph diagram; toggled with `S`. |
| `diagram_hours_before` | `2` | Hours to display before current hour (max: 24). |
| `diagram_hours_after` | `6` | Hours to display after current hour (max: 48). |
| `diagram_height` | `3` | Height in rows (2–12). |
| `diagram_width` | `30` | Max width in columns (10–100). It also never takes more than a third of the terminal. |
| `diagram_thresholds` | `[0, 15, 25]` | Temperatures in °C, where the color of the line changes: freezing, cold, warm, hot. Colors are [here](#-colors). |

### 🔔 Notifications

| Option | Default | Description |
|---|---|---|
| `bad_weather_notification` | `true` | Sends a notification when bad weather is expected. |
| `bad_weather_types` | `[56, 57, 61, 63, 65, 66, 67, 71, 73, 75, 77, 80, 81, 82, 85, 86, 95, 96, 99]` | What is bad weather for you: a list of [weather codes](#-weather-names). By default it is freezing drizzle, rain, snow and thunderstorm. |
| `bad_weather_lookahead` | `6` | Hours ahead to check for bad weather before sending a notification (0–48). |
| `bad_weather_cooldown` | `3` | Min hours between notifications (0–48). |

Only thunderstorm and fog:
```json
"bad_weather_types": [45, 48, 95, 96, 99]
```

### 🕐 Clock and calendar

| Option | Default | Description |
|---|---|---|
| `clock` | `Digital` | `Analog` is a classic clock on the wall, `Digital` is a clock on the windowsill, `None` hides the clock. |
| `clock_seconds` | `false` | Shows seconds: a second hand on the classic clock, digits on the digital one. |
| `clock_size` | `0` | Max height of the classic clock in rows (5–25). `0` picks it automatically. |
| `clock_numbers` | `true` | Shows numbers on the classic clock. |
| `clock_labels` | `["12", "3", "6", "9"]` | These numbers: top, right, bottom, left. Up to 4 characters each. |
| `clock_big_digits` | `true` | Big digits on the digital clock, if there is enough space. |
| `clock_depth` | `true` | Makes the digital clock three-dimensional. |
| `clock_date` | `true` | Shows the date. Not used with `"clock": "None"`. |
| `calendar` | `Auto` | Paper calendar with the date: `Big`, `Small` or `Auto` (the biggest one that fits). With `None`, or if it doesn't fit, the date is shown with the clock. |
| `month_names` | `[]` | 12 names of months for the calendar and dates. Empty for English. |
| `day_names` | `[]` | 7 names of days, starting from Monday. Empty for English. |
| `time_format` | `15:04` | Format of the time. [See here](#-time-and-date). |
| `short_time_format` | `15:04` | Format of the time on the diagram, in notifications, and of the sunrise and the sunset. |
| `date_format` | `02.01.2006` | Format of the date. [See here](#-time-and-date). |

### 📝 Text and output

| Option | Default | Description |
|---|---|---|
| `colorful_tui` | `true` | Enables colors in the terminal. |
| `show_hints` | `true` | Shows on-screen hints; toggled with `H`. |
| `show_version` | `false` | Shows the version in the bottom right corner of the main screen. The loading screen always shows it. |
| `hide_side_text` | `false` | Hides the text next to the window (`template_left` and `template_right`) in fullscreen. The clock stays. |
| `side_text_width` | `30` | Max width of this text in columns (14–80). Longer lines are wrapped. |
| `template_left` | [See here](#-blocks-around-the-cat) | Text to the left of the cat (fullscreen). |
| `template_right` | `[]` | Text to the right of the cat (fullscreen). |
| `template_bottom` | [See here](#-blocks-around-the-cat) | Text under the cat (fullscreen). |
| `single_line_output` | `false` | For automation, scripting, etc. Prints one line and exits. Errors go to stderr with exit code `1`. |
| `single_line_template` | [See here](#-blocks-around-the-cat) | Same as the templates above, but for single line. |
| `keys` | [See here](#️-keys) | Hotkeys. |
| `messages` | [See here](#-messages) | Texts of the interface. |
| `colors` | [See here](#-colors) | Colors used in the TUI. |
| `always_run_debugger` [DEV] | `false` | Always runs the debugger, even without flags. |

### 🐈 Cat
These options are inside of `cat`:

| Option | Default | Description |
|---|---|---|
| `show` | `true` | Shows the cat. |
| `size` | `100` | Size in percent of the biggest one that fits (30–100). |
| `fur` | `true` | Fur on the silhouette. |
| `tail_length` | `100` | Length of the tail in percent (0–200). `0` hides the tail. |
| `ear_twitch` | `true` | One ear twitches from time to time. |
| `sleep` | `Auto` | `Auto`: sleeps at night, `Always` or `Never`. |
| `sleep_transition` | `5` | Seconds to lie down or to get up (0–300). |
| `sleep_face` | `true` | Shows the face of the sleeping cat. |
| `snore` | `true` | Letters above the sleeping cat. |
| `snore_letters` | `["z", "Z"]` | These letters: the near one and the far one. One character each. |

```json
"cat": {
    "size": 70,
    "tail_length": 150,
    "sleep": "Never"
}
```

### 🪟 Scene
These options are inside of `scene`:

| Option | Default | Description |
|---|---|---|
| `time_of_day` | `Auto` | `Auto` compares your system time with the sunrise and the sunset. `Day` or `Night` is always the same. |
| `sill_height` | `30` | Height of the windowsill in percent of the screen (15–60). |
| `sill_texture` | `true` | Wood on the windowsill. |
| `wallpaper` | `true` | Pattern on the wall. |
| `cornice` | `true` | Cornice above the window. It is always shown, when the garland is on it. |
| `sun`, `moon`, `stars` | `true` | What is in the clear sky. The moon shows its real phase. |
| `clouds`, `fog` | `true` | Clouds and fog. |
| `precipitation` | `100` | Amount of rain and snow in percent (0–200). `0` hides it. |
| `lightning` | `true` | Flashes during a thunderstorm. Turn it off, if flickering is a problem for you. |
| `landscape` | `true` | Hills and trees. |

```json
"scene": {
    "sill_height": 40,
    "wallpaper": false,
    "lightning": false
}
```

### 🎅 Holidays
These options are inside of `holidays`:

| Option | Default | Description |
|---|---|---|
| `enabled` | `true` | `false` turns off the garland, the tree and the snow at once, even with `Always`. |
| `from`, `to` | `01-12`, `14-01` | First and last day of the holidays: a day, then a month. The garland, the tree and the snow with `Auto` are shown on these days. |
| `snow` | `Auto` | Snow outside of the window in any weather: `Auto` during the holidays, `Always` or `Never`. The text still shows the real weather. The amount is `precipitation` of `scene`. |

```json
"holidays": {
    "from": "20-12",
    "to": "07-01",
    "snow": "Never"
}
```

### 💡 Garland
These options are inside of `garland`, together with [the lights](#-lights):

| Option | Default | Description |
|---|---|---|
| `show` | `Auto` | `Auto` during the holidays, `Always` or `Never`. |
| `place` | `Cornice` | `Cornice` puts it on the cornice above the window, `Cat` winds it around the cat. Without the cat it is on the cornice. |
| `style` | `Lamps` | Look of the garland on the cornice. `Lamps`: a wire with long bulbs around the cornice, `Icicles`: strings of small lights, `Fir`: a fir branch with lights. |

The color of the wire and of the fir branch is `garland_wire` in [`colors`](#-colors). The garland on the cornice needs a terminal with at least 12 rows.

Warm white garland on the cat:
```json
"garland": {
    "place": "Cat",
    "animation": "Fade",
    "colors": ["#FFC97A"]
}
```

### 🎄 Christmas tree
These options are inside of `tree`, together with [the lights](#-lights). The tree stands on the windowsill between the clock and the cat, if there is enough space.

| Option | Default | Description |
|---|---|---|
| `show` | `Auto` | `Auto` during the holidays, `Always` or `Never`. |
| `size` | `100` | Size in percent of the biggest one that fits (30–100). |
| `position` | `50` | Place between the clock (`0`) and the cat (`100`). |
| `star` | `true` | Star on the top. |
| `gifts` | `true` | Gifts under the tree. |

```json
"tree": {
    "size": 70,
    "gifts": false,
    "animation": "Twinkle"
}
```

### ✨ Lights
`garland` and `tree` have the same options of lights, each one has its own values:

| Option | Default | Description |
|---|---|---|
| `animation` | `Combo` | How they shine, see below. |
| `speed` | `100` | Speed in percent (10–400). `speed` of `animation` affects them too. |
| `density` | `100` | Amount of bulbs in percent (50–200). |
| `glow` | `true` | Bulbs color everything around them. |
| `colors` | `["#FF3B30", "#FFC61A", "#2FD158", "#2E8BFF", "#FF4FD8"]` | Colors of the bulbs, one after another. Any number of them. |

| `animation` | Description |
|---|---|
| `Combo` | All the modes below, 12 seconds each. |
| `Waves` | Waves of light run along the wire. |
| `Twinkle` | Random bulbs go out and light up again. |
| `Sequential` | Colors light up one by one. |
| `Glow` | The same, but smoothly. |
| `Chase` | Running lights. |
| `Fade` | All the bulbs slowly go out and light up together. |
| `Steady` | Always on. Choose it, if flickering is a problem for you. |

### 🎞️ Animation
These options are inside of `animation`:

| Option | Default | Description |
|---|---|---|
| `enabled` | `true` | With `false` the scene is a still picture. The clock still works. |
| `fps` | `10` | Frames per second (1–10). Less frames, less CPU usage. |
| `speed` | `100` | Speed of the weather and the cat in percent (10–400). |

```json
"animation": {
    "fps": 5,
    "speed": 50
}
```

### ⌨️ Keys
These options are inside of `keys`. Each action has a list of keys, the first one is shown in hints. An empty list (`[]`) turns the hotkey off. `Ctrl+C` always quits.

| Option | Default | Description |
|---|---|---|
| `quit` | `["q"]` | Closes skypaw. |
| `refresh` | `["r"]` | Updates the weather. |
| `diagram` | `["s"]` | Shows or hides the diagram. |
| `hints` | `["h"]` | Shows or hides the hints. |
| `location` | `["l"]` | Opens the search of a location. The choice is saved to the config. |

```json
"keys": {
    "quit": ["q", "esc"],
    "refresh": ["r", "f5"],
    "diagram": ["d"],
    "hints": ["h", "?"],
    "location": ["l", "/"]
}
```

## 🚩 Flags
Flags work only for the current run and don't change your config.

| Flag | Option | Description |
|---|---|---|
| `-l`, `--location` | `city` | City to check weather for. `""` for autodetect. |
| `-p`, `--provider` | `location_provider_id` | `1`–`3`. |
| `-u`, `--units` | `units` | `metric` or `imperial` |
| `-s`, `--single` | `single_line_output` | Prints one line and exits. |
| `--hours-before` | `diagram_hours_before` | `0`–`24` |
| `--hours-after` | `diagram_hours_after` | `0`–`48` |
| `--no-garland` | `garland.show` | Hides the garland. |
| `-v`, `--version` | | Prints the version and checks for updates. |
| `-c`, `--config` | | Prints the path to the folder with your config. |
| `-D`, `--debugger` | `always_run_debugger` | Writes a log file. |
| `-P`, `--profiler` | | Writes CPU and memory profiles. |

```
skypaw --single --location London --units imperial
```

## 📍 Location providers
Default provider: **IPInfo** (`location_provider_id: 3`)

| Value | Provider |
|---|---|
| `1` | IpWho |
| `2` | GeoJS |
| `3` | IPInfo |

See [PRIVACY.md](PRIVACY.md) to know what data is sent.

## 🎨 Customize
You can customize output of skypaw by using `text/template`. Read docs [here](https://pkg.go.dev/text/template).

### 🪟 Blocks around the cat
In fullscreen the scene takes the whole terminal, and the text is placed in three blocks: `template_left`, `template_right` and `template_bottom`.
Each block is a list of lines. Move lines between the blocks, remove them or add other [fields](#-fields). An empty list (`[]`) hides the block. Long lines are wrapped.

```json
"template_left": [
    "{{.Temp | theme \"temp\"}}",
    "{{.Condition | theme \"weather\"}}"
],
"template_right": [
    "{{.City | theme \"location\"}}",
    "{{printf \"Sunset %s\" .Sunset | theme \"date\"}}"
],
"template_bottom": []
```

For example, to show the humidity and the pressure on the right:
```json
"template_right": [
    "{{printf \"Humidity %s\" .Humidity | theme \"weather\"}}",
    "{{printf \"Pressure %s\" .Pressure | theme \"weather\"}}"
]
```

Default values:
```json
"template_left": [
    "{{printf \"📍 %s\" .Location | theme \"location\"}}",
    "",
    "{{.Temp | theme \"temp\"}}",
    "{{if .FeelsLike}}{{printf \"%s %s\" .FeelsLikeLabel .FeelsLike | theme \"temp\"}}{{end}}",
    "{{.Condition | theme \"weather\"}}",
    "{{.WindDirection | theme \"weather\"}} {{.WindSpeed | theme \"weather\"}}"
],
"template_right": [],
"template_bottom": [
    "{{if .Offline}}{{.OfflineNotice}}",
    "{{end}}{{.Hints}}"
],
"single_line_template": "{{printf \"📍 %s\" .Location | theme \"location\"}}: {{.Temp | theme \"temp\"}}, {{.Condition | theme \"weather\"}}{{if .Offline}} {{\"(offline)\" | theme \"offline\"}}{{end}}"
```

### 🕐 Time and date
`time_format` and `date_format` are used by the clock and by the fields `.Time` and `.Date`. The paper calendar has its own look and does not use `date_format`. A format is an example of how the moment `Monday, January 2, 15:04:05, 2006` should look:

| `time_format` | Result | | `date_format` | Result |
| --- | --- | --- | --- | --- |
| `15:04` | `19:11` | | `02.01.2006` | `18.11.2026` |
| `15:04:05` | `19:11:42` | | `2006-01-02` | `2026-11-18` |
| `3:04 PM` | `7:11 PM` | | `Mon, Jan 2` | `Wed, Nov 18` |

Names of months and days in dates are taken from `month_names` and `day_names`. Short names (`Jan`, `Mon`) are their first 3 letters.

See all elements [here](https://pkg.go.dev/time#pkg-constants). Formats like `HH:mm` are not supported and are replaced with the default.

```json
"clock": "Digital",
"clock_seconds": true,
"time_format": "3:04 PM",
"date_format": "Mon, Jan 2"
```

### 🌦 Weather names
Use a weather code as a key. Codes that are not in the list keep the default name.

| Code | Default name |
| --- | --- |
| `0` | Clear Sky |
| `1` | Mainly Clear |
| `2` | Partly Cloudy |
| `3` | Overcast |
| `45` | Fog |
| `48` | Depositing rime fog |
| `51` | Drizzle: Light intensity |
| `53` | Drizzle: Moderate intensity |
| `55` | Drizzle: Dense intensity |
| `56` | Freezing Drizzle: Light intensity |
| `57` | Freezing Drizzle: Dense intensity |
| `61` | Rain: Slight intensity |
| `63` | Rain: Moderate intensity |
| `65` | Rain: Heavy intensity |
| `66` | Freezing Rain: Light intensity |
| `67` | Freezing Rain: Heavy intensity |
| `71` | Snowfall: Slight intensity |
| `73` | Snowfall: Moderate intensity |
| `75` | Snowfall: Heavy intensity |
| `77` | Snow Grains |
| `80` | Rain Shower: Slight intensity |
| `81` | Rain Shower: Moderate intensity |
| `82` | Rain Shower: Violent intensity |
| `85` | Snow Shower: Slight intensity |
| `86` | Snow Shower: Heavy intensity |
| `95` | Thunderstorm: Slight or moderate |
| `96` | Thunderstorm with slight hail |
| `99` | Thunderstorm with heavy hail |

```json
"weather_names": {
    "0": "Not a cloud in the sky",
    "61": "Take an umbrella",
    "75": "Snowball time"
}
```

### 🌬 Units and wind
Units that can be renamed with `unit_names`: `°C`, `°F`, `km/h`, `m/s`, `mph`, `kn`, `hPa`. Only the name is changed, use `units` and `wind_unit` to change the unit itself.

Signs in `wind_arrows` go clockwise and start from the north wind: N, NE, E, SE, S, SW, W, NW.

```json
"unit_names": {
    "°C": " degrees",
    "km/h": "kph"
},
"wind_arrows": ["N", "NE", "E", "SE", "S", "SW", "W", "NW"]
```

### 💬 Messages
These options are inside of `messages`. An empty hint (`""`) is not shown.

| Option | Default | Where |
| --- | --- | --- |
| `hint_quit` | `quit` | Hints |
| `hint_refresh` | `refresh` | Hints |
| `hint_diagram` | `diagram` | Hints |
| `hint_hints` | `hints` | Hints |
| `hint_location` | `location` | Hints |
| `hint_separator` | ` • ` | Between hints |
| `loading_location` | `📍 Detecting location` | Loading and updating |
| `loading_weather` | `⛅ Fetching weather and forecast` | Loading and updating |
| `updated` | `✓ Updated at` | After an update, before the time |
| `update_failed` | `✗ Update failed, showing saved forecast` | After a failed update |
| `offline_forecast` | `Offline mode • Forecast from` | Offline, before the time of the saved forecast |
| `offline_last_update` | `Offline mode • Last update at` | Offline, when the saved forecast is too old |
| `offline` | `You're offline.` | No internet and no saved forecast |
| `timeout` | `Network timeout.` | The network is too slow |
| `error` | `❌ Error:` | Before an error in single line output |
| `location_error` | `Location error:` | Before an error of location detection |
| `weather_error` | `Weather error:` | Before an error of weather |
| `city_not_found` | `City is not found:` | Before the name of an unknown city |
| `server_error` | `Server answered` | Before the answer of a server |
| `no_data` | `Server returned no data` | The answer has no data |
| `template_error` | `Template error:` | Before an error in your template |
| `feels_like` | `Feels like` | Before the apparent temperature |
| `picker_title` | `📍 Choose a location` | Title of the location search |
| `picker_placeholder` | `Name of a city` | Empty field of the location search |
| `picker_auto` | `Detect automatically` | Option of the location search while the field is empty |
| `picker_searching` | `Searching...` | While the location search is waiting for an answer |
| `picker_hint` | `↑/↓ select • Enter confirm • Esc cancel` | Keys of the location search |
| `notification_title` | `Bad Weather Notice` | Title of the notification |
| `notification_text` | `{weather} is expected in {city} at {time}` | Text of the notification |

In `notification_text` you can use `{weather}`, `{city}` and `{time}`. Put them in any order or remove them.

```json
"messages": {
    "hint_separator": " | ",
    "city_not_found": "No such city:",
    "notification_title": "Take an umbrella!",
    "notification_text": "{time}, {city}: {weather}"
}
```

### 🧩 Functions
The following template functions are available:

| Function | Example | Description |
| --- | --- | --- |
| `theme` | {{.Temp \| theme "temp"}} | Color from the [colors](#-colors) section. |
| `color` | {{.City \| color "#89b4fa"}} |Arbitrary hex color. |
| `bold` | {{.Temp \| bold}} | Makes text bold. |
| `upper`, `lower` | {{.City \| upper}} | Changes case. |
| `round` | {{round .TempValue}} | Numbers without decimals.

- Put `upper` and `lower` before `theme`, `color` or `bold`, because color codes will be corrupted.
- With `colorful_tui: false` the following variables will return plain text: `theme`, `color`, `bold`.
- Go functions also available. For more details, see [text/template](https://pkg.go.dev/text/template).

### 📋 Fields
| Field | Description | Example |
| --- | --- | --- |
| `.City` | City | `London` |
| `.Region` | Region | `England` |
| `.Location` | Region, City | `England, London` |
| `.Temp` | Temperature with unit | `19.1°C` |
| `.TempValue` | Temperature as a number | `19.1` |
| `.FeelsLike` | Apparent temperature with unit (empty if there is no data) | `17.4°C` |
| `.FeelsLikeValue` | Apparent temperature as a number | `17.4` |
| `.FeelsLikeLabel` | Text of `feels_like` from [messages](#-messages) | `Feels like` |
| `.Humidity` | Relative humidity (empty if there is no data) | `81%` |
| `.Pressure` | Air pressure at the surface (empty if there is no data) | `1012 hPa` |
| `.Condition` | Weather description | `Partly Cloudy` |
| `.Sunrise` | Sunrise | `06:15` |
| `.Sunset` | Sunset | `19:11` |
| `.WindSpeed` | Wind Speed | `11 km/h` or `11 mph` |
| `.WindDirection` | Arrow with direction of wind. | `"↓", "↙", "←", "↖", "↑", "↗", "→", "↘"` |
| `.WindDegrees` | Wind direction in degrees (where it blows from). | `225` |
| `.Time` | Time in `time_format` | `15:04` |
| `.TimeSec` | Time with seconds | `15:04:05` |
| `.Date` | Date in `date_format` | `18.11.2026` |
| `.DateLong` | Weekday, month, day | `Wednesday, November 18` |
| `.Weekday` | Weekday | `Wednesday` |
| `.Offline` | `true`, if data was loaded from cache. | |
| `.OfflineNotice` | Offline message with the time of the saved forecast (empty when online). | |
| `.Hints` | Key hints (fullscreen only, empty if `show_hints` is off). | |

### 🌈 Colors

You can customize the colors used in the TUI. Default values are provided below:

| Key | Value | Where |
|---|---|---|
| `location` | `#40E0D0` ![](https://placehold.co/16x16/40E0D0/40E0D0.png) | Location |
| `temp` | `#FFD700` ![](https://placehold.co/16x16/FFD700/FFD700.png) | Temperature |
| `weather_name` | `#9bcbff` ![](https://placehold.co/16x16/9bcbff/9bcbff.png) | Weather description and wind |
| `time` | `#5FFFD7` ![](https://placehold.co/16x16/5FFFD7/5FFFD7.png) | Time on the digital clock |
| `date` | `#98FB98` ![](https://placehold.co/16x16/98FB98/98FB98.png) | Date |
| `hints` | `#4D4D4D` ![](https://placehold.co/16x16/4D4D4D/4D4D4D.png) | Hints |
| `error` | `#ff0000` ![](https://placehold.co/16x16/ff0000/ff0000.png) | Errors |
| `loading` | `#ff7ad7` ![](https://placehold.co/16x16/ff7ad7/ff7ad7.png) | Loading and updating |
| `offline_or_timeout` | `#3f3f3f` ![](https://placehold.co/16x16/3f3f3f/3f3f3f.png) | Offline message |
| `cat` | `#FFA657` ![](https://placehold.co/16x16/FFA657/FFA657.png) | Cat |
| `window` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Window frame |
| `moon` | `#F5F3CE` ![](https://placehold.co/16x16/F5F3CE/F5F3CE.png) | Moon, stars and snoring |
| `sill` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Windowsill |
| `wallpaper` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Wallpaper |
| `cornice` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Cornice |
| `garland_wire` | `#3E8E5A` ![](https://placehold.co/16x16/3E8E5A/3E8E5A.png) | Wire and fir branch of the garland. Colors of the bulbs are [here](#-lights). |
| `tree` | `#3FA35B` ![](https://placehold.co/16x16/3FA35B/3FA35B.png) | Christmas tree |
| `tree_star` | `#FFD700` ![](https://placehold.co/16x16/FFD700/FFD700.png) | Star on the tree |
| `tree_stand` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Trunk and pot of the tree |
| `land` | `#609654` ![](https://placehold.co/16x16/609654/609654.png) | Hills and trees without snow |
| `clock` | `#A67B5B` ![](https://placehold.co/16x16/A67B5B/A67B5B.png) | Body of the clock |
| `clock_hour` | `#FFD700` ![](https://placehold.co/16x16/FFD700/FFD700.png) | Hour hand |
| `clock_minute` | `#5FFFD7` ![](https://placehold.co/16x16/5FFFD7/5FFFD7.png) | Minute hand |
| `clock_second` | `#D7FFF5` ![](https://placehold.co/16x16/D7FFF5/D7FFF5.png) | Second hand |
| `calendar` | `#E5FEE5` ![](https://placehold.co/16x16/E5FEE5/E5FEE5.png) | Paper calendar |
| `diagram_freezing` | `#3B78FF` ![](https://placehold.co/16x16/3B78FF/3B78FF.png) | Diagram below the first threshold |
| `diagram_cold` | `#61D6D6` ![](https://placehold.co/16x16/61D6D6/61D6D6.png) | Diagram below the second threshold |
| `diagram_warm` | `#F9F1A5` ![](https://placehold.co/16x16/F9F1A5/F9F1A5.png) | Diagram below the third threshold |
| `diagram_hot` | `#E74856` ![](https://placehold.co/16x16/E74856/E74856.png) | Diagram above the third threshold |
| `weather_clear` | `#FFD700` ![](https://placehold.co/16x16/FFD700/FFD700.png) | Sun |
| `weather_partly_cloudy` | `#B0C4DE` ![](https://placehold.co/16x16/B0C4DE/B0C4DE.png) | Clouds in the open sky |
| `weather_overcast` | `#778899` ![](https://placehold.co/16x16/778899/778899.png) | Clouds |
| `weather_fog` | `#9DB4C0` ![](https://placehold.co/16x16/9DB4C0/9DB4C0.png) | Fog |
| `weather_drizzle` | `#87CEEB` ![](https://placehold.co/16x16/87CEEB/87CEEB.png) | Drizzle |
| `weather_freezing_drizzle` | `#B0E0E6` ![](https://placehold.co/16x16/B0E0E6/B0E0E6.png) | Freezing drizzle |
| `weather_rain` | `#4169E1` ![](https://placehold.co/16x16/4169E1/4169E1.png) | Rain |
| `weather_freezing_rain` | `#00CED1` ![](https://placehold.co/16x16/00CED1/00CED1.png) | Freezing rain |
| `weather_snowfall` | `#E0FFFF` ![](https://placehold.co/16x16/E0FFFF/E0FFFF.png) | Snow |
| `weather_snow_grains` | `#CAE9FF` ![](https://placehold.co/16x16/CAE9FF/CAE9FF.png) | Snow grains |
| `weather_rain_showers` | `#1E90FF` ![](https://placehold.co/16x16/1E90FF/1E90FF.png) | Rain showers |
| `weather_snow_showers` | `#B0E0E6` ![](https://placehold.co/16x16/B0E0E6/B0E0E6.png) | Snow showers |
| `weather_thunderstorm` | `#9400D3` ![](https://placehold.co/16x16/9400D3/9400D3.png) | Lightning |
| `weather_thunderstorm_hail` | `#FF6347` ![](https://placehold.co/16x16/FF6347/FF6347.png) | Hail |
| `weather_unknown` | `#DA70D6` ![](https://placehold.co/16x16/DA70D6/DA70D6.png) | Not used now |

The diagram uses the nearest of 256 terminal colors.

```json
"colors": {
    "cat": "#9E9E9E",
    "window": "#ECEFF4",
    "sill": "#D8DEE9"
}
```

## 💡 Examples
Copy the options that you like to your config. Options that are not listed keep their values.

### 🌙 Calm night
The cat always sleeps, nothing flashes, and everything is slow.
```json
{
    "clock": "None",
    "hide_diagram": true,
    "show_hints": false,
    "cat": {
        "sleep": "Always"
    },
    "scene": {
        "time_of_day": "Night",
        "lightning": false
    },
    "animation": {
        "fps": 5,
        "speed": 50
    }
}
```

### 🧘 Only the window
No cat, no text, just the weather.
```json
{
    "clock": "None",
    "hide_diagram": true,
    "hide_side_text": true,
    "template_bottom": [],
    "cat": {
        "show": false
    },
    "scene": {
        "sill_height": 15,
        "wallpaper": false
    }
}
```

### ⏰ Desk clock
```json
{
    "clock": "Digital",
    "clock_seconds": true,
    "calendar": "Big",
    "time_format": "15:04",
    "hide_diagram": true,
    "colors": {
        "clock": "#4C566A",
        "time": "#FF5555"
    }
}
```

### 📈 More forecast
```json
{
    "diagram_hours_before": 3,
    "diagram_hours_after": 20,
    "diagram_height": 5,
    "diagram_width": 60,
    "wind_unit": "m/s",
    "template_right": [
        "{{printf \"↑ %s\" .Sunrise | theme \"temp\"}}",
        "{{printf \"↓ %s\" .Sunset | theme \"temp\"}}"
    ]
}
```

### 🪶 Slow computer or SSH
```json
{
    "refresh_interval": 600,
    "animation": {
        "enabled": false
    },
    "scene": {
        "wallpaper": false,
        "sill_texture": false
    },
    "cat": {
        "fur": false
    }
}
```

### 💬 Your own words
```json
{
    "month_names": [
        "Jan", "Feb", "Mar", "Apr", "May", "Jun",
        "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"
    ],
    "day_names": ["Moonday", "Tuesday", "Midweek", "Thursday", "Friday", "Caturday", "Sunday"],
    "date_format": "Monday, 2 Jan",
    "clock_labels": ["XII", "III", "VI", "IX"],
    "weather_names": {
        "0": "Sunny",
        "1": "Almost sunny",
        "2": "Some clouds",
        "3": "Gray sky"
    },
    "messages": {
        "hint_quit": "bye",
        "hint_refresh": "update",
        "hint_diagram": "chart",
        "hint_hints": "help",
        "loading_weather": "⛅ Looking out of the window",
        "updated": "✓ Fresh weather from",
        "update_failed": "✗ No luck, showing saved forecast"
    }
}
```

## 🚑 If something is wrong
- If a value is incorrect, skypaw writes a warning and replaces it in the file with the default one. Other options stay as they are.
- If the file has a mistake in JSON (for example, a missing comma), skypaw writes an error, starts with the default values and doesn't change the file until you fix it.
- To reset everything, delete the config. It will be created again.
