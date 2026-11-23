# Solar, Battery and Energy Automation

A home-scale power system run as a software-controlled platform: telemetry in, rules out, with explicit failure behaviour. Anonymized; no addresses, hostnames or identifiers.

## System
| Layer | Detail |
|---|---|
| Generation | 3 kW rooftop PV |
| Storage | ~8 kWh LiFePO4, 2 packs x 8 cells, each with a JK-BMS (BLE + serial) |
| Conversion | 2 inverters, one per battery pack, on different floors |
| Source switching | Automatic transfer switch (mains vs inverter), driven by smart relays |
| Metering | AC power meters, per-appliance energy plugs, BMS cell/pack telemetry |
| Control plane | Home Assistant (VM), ESPHome nodes for BMS/inverter/meter, Telegram alerts |
| Grid | Single-phase 230 V / 50 Hz |

## Automation design (14 key rules)
- **Source transfer**: day mains-to-solar, evening solar-to-mains, with a 5 minute lock to prevent flapping.
- **SOC control**: mains/inverter choice optimised on battery state of charge; failsafe forces mains at very low SOC.
- **Protection**: solar overcurrent cutoff with memory; sequential recovery restores only the loads that were auto-cut.
- **Redundancy**: inverter 2 failover protection.
- **Thermal**: BMS cooling fan and humidity-aware exhaust fan.
- **Self-healing**: watchdog power-cycles a BMS ESP32 that drops off the network.
- **Alerting**: low-cell-voltage alerts to Telegram.
- **Load shedding**: TV and refrigerator auto-cut on low battery; well pump has time window and power limit.
- **Accounting**: daily utility-meter reset; savings computed from tariff.

## Why it matters operationally
- Safety rules are explicit and stateful (memory, locks, sequenced restore), not simple timers.
- Every actuator has a monitored sensor, and failures raise alerts or trigger a watchdog.
- The same observability stack (Prometheus/Loki/Grafana) covers power and IT workloads.

## Scale
~1,300 Home Assistant entities, 40+ automations, 10 cameras across home and a remote site, all behind a 6-VLAN segmented network.
