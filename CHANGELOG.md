## [3.1.0] - 2026-12-30
### Features

- Home Assistant add-on is now part of this repository. Add `https://github.com/pelanis/GoSungrow` as an add-on repository to install it.
- The add-on waits between restarts, from 1 minute up to 1 hour, so that a failing sync doesn't get the account blocked.


### Fixes

- Encrypt iSolarCloud requests. Plain requests are answered with "403 Forbidden". Ported from [triamazikamno](https://github.com/triamazikamno/GoSungrow/tree/encryption) and [eduardoarn](https://github.com/eduardoarn/GoSungrow).
- The default appkey is now `WebAppKey`, which was already listed in `getMqttConfigInfoByAppkey`. Encrypted requests are rejected with the previous one.
- `getPsDetail` is denied by iSolarCloud, so its values are read from `getPsDetailForSinglePage` and `getPsDetailWithPsType`. `total_energy_year` isn't available from either of them.
- An endpoint that is denied is skipped, instead of stopping the sync.
- A rejected login reports the reason.
- The add-on no longer prints passwords and tokens in its log.
- An MQTT password with special characters, such as `%` or `/`, works. It used to fail and appear in the error message.
- `api login` no longer prints the token.


## [3.0.7] - 2023-05-10
### Features

- Alpha support for Modbus, (direct connect to your Sungrow inverter).


### Fixes

- Fixup ResultData.result_data.org_id error.


## [3.0.6] - 2023-05-10
### Features

- Added extra sub-commands:
```
show ps save
show device save
show template save
show point save
show point ps-save
show point device-save
show point template-save
```

### Fixes

- HA binary_sensor not being set correctly.


## [3.0.5] - Not released


## [3.0.4] - 2023-01-10
### Features

- Now supports the Energy Dashboard of HA!


## [3.0.3] - 2022-12-23
### Features

- Now supports the Energy Dashboard of HA!

### Fixes

- Fix double virtual.virtual entries.
- Fixup float value determination logic.
- CacheTimeout matches fetch schedule.
- Fixed unit type guessing - "Template error: float got invalid input"
- Fix battery class - correct point used for HA.
- Added more DeviceClass types for HA - will affect long term stats as units will change on some points.


## [3.0.2] - 2022-12-21
### Features

- Control of GoSungrow via MQTT; gosungrow_option_fetchschedule, gosungrow_option_loglevel, gosungrow_option_sleepdelay & gosungrow_option_servicestate
- Updated MQTT message types.
- Generate Lovelace dashboards for your ps_ids - `GoSungrow ha lovelace`

### Fixes

- Incorrect units on points p13119 & p13149.


## [3.0.1] - 2022-12-18
### Features

- Skip version number, to align with HA addon.

### Fixes

- Skip version number, to align with HA addon.


## [3.0.0] - 2022-12-15
### Features

- Support better api changes - This allows a much quicker change in my code when the api changes.
- Support multiple devices - Previous versions only allowed query of one device.
- Improve cli for queries - Now can fetch endpoints in either "list" or "table" formats, the latter showing point data in a similar fashion to pivot tables in spreadsheets.
- Multiple output formats supported - not only csv, png and ascii, but markdown, xml, HTML, sql and plain MQTT.

### Fixes

- Lots of bug fixes. :-).
