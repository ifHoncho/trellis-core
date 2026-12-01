# Configuration files

A node reads two configuration files:

| File | Content |
|---|---|
| `/etc/trellis/node.yaml` | The node configuration: the settings of this node only. Example: [configs/examples/node.yaml](../../configs/examples/node.yaml). |
| `/etc/trellis/profile.yaml` | The mesh profile: the settings that every node of the mesh shares. Readable by root only, because it holds the mesh secret. Example: [configs/examples/profile.yaml](../../configs/examples/profile.yaml). |

The web UI, `meshctl` and the setup wizard write these files. Most
settings are also in the web UI. This chapter lists every setting. A
setting that is not in the file takes its default.

## Changing a file by hand

1. Edit the file.
2. Validate the file:

   ```sh
   sudo meshctl config validate
   ```

3. Apply the file:

   ```sh
   meshctl reload
   ```

   An invalid file is rejected, and the node keeps the running
   configuration.

The web UI and the API rewrite `node.yaml` when a setting is changed
there. The rewritten file lists only the settings that differ from the
defaults. Comments are not kept.

A change to `profile.yaml` on one node applies to that node only. To
change the mesh profile on every node, see
[Changing the whole mesh](mesh-changes.md).

## Node configuration

`meshctl node new --callsign NAME` creates a node configuration file.

### Identity

| Key | Default | Function |
|---|---|---|
| `schema` | `0` | The version of the file format. |
| `callsign` | — | The callsign of the node. Lowercase letters, digits and hyphens, up to 63 characters. Required. |
| `node_id` | `0` | The node ID. `0`: the node chooses a free ID. `1` to `254`: this ID. |
| `profile` | `/etc/trellis/profile.yaml` | The path of the mesh profile. |

### Radios

| Key | Default | Function |
|---|---|---|
| `radios.roles.mesh` | `auto` | The radio of the first mesh link. `auto`, `disabled`, `{radio: FINGERPRINT}` or `{port: PORT}`. |
| `radios.roles.mesh2`, `mesh3`, … | `auto` | The radios of the further mesh links, in the order of the profile. Same values as `mesh`. |
| `radios.roles.ap` | `auto` | The radio of the client AP. Same values as `mesh`. |
| `radios.devices` | None | Settings for single radios. Each entry has `match` (`{fingerprint: …}` or `{port: …}`) and any of the keys below. |
| `radios.devices[].label` | None | A name for the radio. |
| `radios.devices[].max_power_dbm` | From the hardware database | The transmit power that ranks the radio. |
| `radios.devices[].ignore` | `false` | `true`: the node does not use the radio. |

`meshctl radios` lists the fingerprint and the port of each radio. On the
**Radios** page, the role values are **Automatic**, **Off**,
**Always …** and **Any radio in …**. See
[Assigning radios](radios.md#assigning-radios).

### Ports

| Key | Default | Function |
|---|---|---|
| `ports` | None | The Ethernet ports with a set role. A port that is not listed is automatic, and shared with the network manager of the system. |
| `ports[].name` | — | The interface name, for example `eth0`. |
| `ports[].role` | `auto` | `auto`, `client`, `wan` or `mesh`. See [Port roles](clients.md#port-roles). |

### Client AP

| Key | Default | Function |
|---|---|---|
| `ap.enabled` | `true` | Turns the client AP on or off. |
| `ap.ssid` | The callsign | The network name. |
| `ap.passphrase` | Generated at the first start | 8 to 63 characters. |
| `ap.band` | `5g` | `5g` or `2g`. The node falls back to 2.4 GHz when the radio cannot run a 5 GHz AP. |
| `ap.channel` | `0` | `0`: the node selects a channel that is not a radar (DFS) channel, away from the channel of the mesh link. |
| `ap.isolate` | `false` | `true`: the clients of the AP reach the mesh, but not each other. |

A client AP that shares a radio with a mesh link uses the band and
channel of that link. `ap.band` and `ap.channel` then have no effect.

### Gateway

| Key | Default | Function |
|---|---|---|
| `gateway.mode` | `auto` | `auto`: share a working uplink with the mesh. `off`: use the gateways of other nodes only. |
| `gateway.wan` | None | The uplink interface. None: the port with the role `wan`, or else the interface of the default route. |
| `gateway.probe_targets` | `1.1.1.1`, `8.8.8.8`, `9.9.9.9` | The IPv4 addresses that the uplink check pings. |
| `gateway.probe_interval_ms` | `1000` | The interval between ping rounds. |
| `gateway.web_check` | `true` | `false`: the web check for captive portals is off. |
| `gateway.web_check_urls` | The connectivity check URLs of Google, Cloudflare and Ubuntu | The `http://` URLs of the web check. |
| `gateway.down_mbit` | `20` | The announced downlink capacity of the uplink, in Mbit/s. |
| `gateway.up_mbit` | `5` | The announced uplink capacity of the uplink, in Mbit/s. |

See [Sharing an uplink](uplink.md).

### Access

| Key | Default | Function |
|---|---|---|
| `web.wan_access` | `false` | `true`: the web UI also answers on the uplink network. The setup wizard sets it to `true` by default. |
| `firewall.wan` | `open` | `closed`: the node drops new connections from filtered interfaces. `open`: Trellis installs no firewall rules. A node set up by Trellis starts `closed`. |
| `firewall.ssh` | `true` | While the firewall is closed, `true` accepts SSH from filtered interfaces. |
| `firewall.allow` | None | Further ports accepted while the firewall is closed, for example `[tcp/5201, udp/51820]`. |

See [Access from outside the mesh](access.md#access-from-outside-the-mesh).

### Positions

| Key | Default | Function |
|---|---|---|
| `positions.share` | `true` | `false`: this node never reports its position to ATAK, and does not share its GNSS position. |

See [ATAK on a Trellis mesh](atak.md#nodes-on-the-map).

### Voice

| Key | Default | Function |
|---|---|---|
| `voice.enable` | `false` | Turns voice on for the node. |
| `voice.device` | `auto` | The audio device: `auto`, `usb:VENDOR:PRODUCT@PORT` or `onboard:CARD`. |
| `voice.ptt` | `auto` | The PTT of channel A: `auto`, `none`, `vox`, `button`, `cm108:PIN`, `gpio:CHIP:LINE` or `serial:TTY:LINE`. |
| `voice.ptt_mode` | `hold` | `hold` or `toggle`. |
| `voice.channels.a`, `voice.channels.b` | — | The two channels. Each has `group` (`0`: off), `ear` (`left`, `right` or `both`; default `both`), `volume` (default 80), and optionally `device`, `ptt` and `key`. |
| `voice.listen` | None | The talk groups that the node receives only. |
| `voice.listen_volume` | `60` | The volume of the `listen` groups. |
| `voice.mic_gain` | `0` | A fixed microphone gain, from -20 to 20 dB. |
| `voice.mic_agc` | `true` | Automatic microphone gain. |
| `voice.sidetone` | `false` | `true`: while keyed, the operator hears the microphone in the earpiece, 16 dB quieter. |
| `voice.tones` | `true` | The local tones: PTT granted, PTT released, busy and volume. |

See [Push-to-talk voice](voice.md).

### Advanced

| Key | Default | Function |
|---|---|---|
| `mesh_mtu` | `1560` | The MTU of the mesh link interfaces, from 1280 to 2304. A radio with a lower limit in the hardware database uses its limit. **Mesh link MTU** in Settings → Node. |
| `allow_old_batman` | `false` | For testing only. `true`: the node runs with a batman-adv older than the minimum of the profile. One such node forces multicast flooding on the whole mesh. **Allow legacy batman-adv** in Settings → Node. |

## Mesh profile

`meshctl profile new --name NAME` and `trellis-deploy --new-mesh NAME`
create a mesh profile with a new mesh secret. The setup wizard creates
one for a new mesh.

### Mesh

| Key | Default | Function |
|---|---|---|
| `schema` | `0` | The version of the file format. |
| `name` | — | The name of the mesh. |
| `mesh_id` | The name | The 802.11s mesh ID on the air, 1 to 32 bytes. |
| `sae_passphrase` | — | The mesh secret, 8 to 128 characters. |
| `prefix` | `10.73.0.0/16` | The IPv4 network of the mesh. This release supports a /16 only. |

### Regulatory

| Key | Default | Function |
|---|---|---|
| `regulatory.mode` | `unrestricted` | `country` or `unrestricted`. `meshctl profile new`, `trellis-deploy --new-mesh` and the setup wizard write `country` unless another mode is selected. |
| `regulatory.country` | `US` | The two-letter ISO 3166 country code. It also selects the HaLow channel plan. |

See [Regulatory modes](regulatory.md).

### Links

| Key | Default | Function |
|---|---|---|
| `radio.band` | `5g` | The band of the first mesh link: `2g`, `5g`, `6g` or `s1g` (Wi-Fi HaLow). |
| `radio.channel` | — | The channel of the first mesh link. |
| `radio.width` | `20` (HaLow: `2`) | The channel width in MHz. Wi-Fi: 20, 40, 80 or 160. 2.4 GHz: 20 or 40. HaLow: 1, 2, 4 or 8. |
| `links` | None | The further mesh links, each with `band`, `channel` and `width`. Two links must not share a channel. |

A HaLow channel number depends on the width and on the country. In the
US:

| Width | Channels |
|---|---|
| 1 MHz | Odd numbers from 1 to 51 |
| 2 MHz | 2, 6 … 50 |
| 4 MHz | 8, 16 … 48 |
| 8 MHz | 12, 28, 44 |

The centre frequency is 902 MHz plus half the channel number.

### batman-adv

| Key | Default | Function |
|---|---|---|
| `batman.routing_algo` | `BATMAN_V` | The routing algorithm. `BATMAN_V` only. |
| `batman.orig_interval_ms` | `1000` | The interval of the routing messages, from 200 to 10000 ms. |
| `batman.min_version` | `2024.0` | Trellis does not start on a node with an older batman-adv. |
| `batman.pinned_version` | `2026.3` | A node with another batman-adv version raises a warning. |
| `batman.bridge_loop_avoidance` | Unset | `true` or `false`. Unset: on only for a node that bridges wired client ports. |
| `batman.multicast_fanout` | `16` | A multicast packet that cannot use the multicast packet type goes as unicast copies to up to this number of listening nodes, and is flooded beyond that. From 0 to 255. |
| `batman.multicast_flood` | `false` | `true`: every multicast packet goes to every node. A fallback that costs airtime on every link. Change it on the whole mesh. |

### Positions, voice and site link

| Key | Default | Function |
|---|---|---|
| `positions.share` | `true` | `false`: no node reports its position to ATAK, and the last known positions are dropped. |
| `voice.groups` | None | The talk groups, up to 16. Each has `number` (1 to 16), `name`, and optionally `address`, `port` and `priority`. See [Talk groups](voice.md#talk-groups). |
| `voice.bitrate` | `32000` | The Opus bit rate, from 6000 to 128000 bit/s. |
| `site_link.*` | — | The site link. See [Settings](site-link.md#settings) in the site link chapter. |

### Written by the node

The node writes `revision` and `change` in the profile during a
mesh-wide change. Do not edit these keys.
