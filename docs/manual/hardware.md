# Supported hardware

A Trellis node is a small Linux computer with one or more Wi-Fi radios.
A Wi-Fi HaLow radio can be added for long range. Trellis detects the
radios and their capabilities, and assigns each radio a role: a mesh
link, or the client AP of the node.

## What a node needs

### A board

The board runs Debian, Ubuntu or Raspberry Pi OS, for arm64, armv7 or
x86-64. Its kernel meets these requirements:

- Linux 5.15 or newer.
- batman-adv as a module, or not included. Trellis installs the
  batman-adv version that it needs. A kernel with batman-adv built in is
  not supported.
- The bridge with IGMP snooping (`CONFIG_BRIDGE_IGMP_SNOOPING=y`).
- 802.11s mesh support (`CONFIG_MAC80211_MESH=y`).
- nftables with the bridge family.
- Headers or a build tree for the running kernel.

The command `sudo meshctl doctor` checks these requirements on a running
system, and names each requirement that is not met. A board that fails a
check needs a different kernel.

On a Raspberry Pi, use the 64-bit OS. The batman-adv module cannot be
built when a 32-bit OS runs on a 64-bit kernel. `meshctl doctor` reports
this case.

### A radio for the mesh

At least one radio must support 802.11s mesh point. For such a radio,
`iw list` lists `mesh point` under the supported interface modes. That
radio carries the mesh.

### More radios (optional)

A second Wi-Fi radio serves the client AP on its own channel, so that
client traffic does not use the airtime of the mesh. Without a second
radio, the client AP shares a mesh radio. Further radios carry further
mesh links on other bands, all at the same time.

### A GNSS receiver (optional)

A GNSS receiver that gpsd supports can connect by a serial port, USB or
I²C. With a receiver, the node keeps the whole mesh on GNSS time without
internet access, and shows its position on the ATAK map.

- A receiver whose pulse per second (PPS) output reaches a GPIO gives
  time accurate to under a millisecond. Without PPS, the accuracy is
  about a tenth of a second.
- Do not connect a receiver to the serial port that the kernel uses as
  its console. `meshctl doctor` checks for this fault.
- gpsd 3.20 or later reports the height above the ellipsoid, which ATAK
  uses. With an older gpsd, nodes report no height.

### Disk images

A release includes disk images for some boards, with Trellis and the
radio drivers installed. The images and their boards are listed in
[Installing from an image](install-image.md#images).

## How Trellis uses the radios

- **One link per radio.** Each mesh link runs on its own radio. A
  dual-band USB adapter is one radio. It carries one link, on one band at
  a time. A card with two radios, one for each band, carries two links at
  the same time.
- **Ranking.** The radio with the highest transmit power and the best
  proven mesh support carries the first link. The weakest radio serves
  the client AP, which only has to reach clients nearby. The **Radios**
  page assigns a role to a specific radio. See
  [Assigning radios](radios.md#assigning-radios).
- **Stable roles.** Roles do not change while the node runs. A radio that
  is added to a running node therefore does not interrupt a link. A radio
  is identified by a fingerprint from its hardware, such as its permanent
  address or the port that it is in. It is never identified by its kernel
  name.
- **Driver limits.** Trellis has a database of adapters. It applies the
  known limits of each adapter: the largest frame, the driver options for
  an encrypted mesh, and the real transmit power.

## Radios

In the table, "Verified" means tested on Trellis nodes. "Reported" means
known from public reports and not yet tested on Trellis nodes.
"Unchecked" means neither tested nor reported. "Verified (starts)" means
that the mesh link starts between Trellis nodes, and that its throughput
and range are not yet measured.

| Chipset | Driver | Bus | Bands | Mesh | Client AP | Notes |
|---|---|---|---|---|---|---|
| MediaTek MT7915 / MT7916 (Wi-Fi 6/6E) | mt7915e | PCIe (M.2) | 2.4 + 5/6 GHz, two radios | Verified | Verified | Carries two mesh links at once, one on each band, up to 160 MHz. Needs MediaTek firmware. `meshctl prepare` builds the driver where the kernel lacks it, or where the kernel driver is older than Linux 6.14. With an older driver, the 5/6 GHz radio of an MT7916 does not work. The second radio runs 5 GHz, or 6 GHz with `options mt7915e enable_6ghz=1`. |
| MediaTek MT7610U | mt76x0u | USB 2 | 2.4 or 5 GHz | Verified | Verified | Single stream. Suitable for mesh links and the client AP. |
| MediaTek MT7612U | mt76x2u | USB 3 | 2.4 or 5 GHz | Reported | Reported | |
| MediaTek MT7921AU | mt7921u | USB 3 | 2.4 or 5/6 GHz | Unchecked | Unchecked | Kernel 5.18 or newer. |
| Atheros AR9271 | ath9k_htc | USB 2 | 2.4 GHz | Verified | Verified | Trellis applies the driver options and the frame size limit that it needs. |
| Ralink RT5372 | rt2800usb | USB 2 | 2.4 GHz | Verified | Verified | |
| Ralink RT5572 | rt2800usb | USB 2 | 2.4 or 5 GHz | Reported | Reported | |
| Morse Micro MM6108 (Wi-Fi HaLow) | Morse Micro (out of tree) | SPI / SDIO / USB | 902–928 MHz, and other regional plans | Verified (starts) | No | Needs the Morse Micro driver, firmware and `wpa_supplicant_s1g`. `scripts/install-halow-tools.sh` builds `wpa_supplicant_s1g`. See [HaLow firmware and BCF](radios.md#halow-firmware-and-bcf). |
| Intel AX200 / AX210 | iwlwifi | PCIe | 2.4/5/6 GHz | No | 2.4 GHz only | The firmware has no mesh point. |
| Broadcom (Raspberry Pi onboard) | brcmfmac | SDIO | 2.4 (+5) GHz | No | Yes | The firmware has no mesh point. Trellis does not use this radio while the system uses it. |
| Realtek, out-of-tree drivers | 88XXau and others | USB | — | No | — | No working mesh point. |

To report results for an adapter that is not listed, see
[CONTRIBUTING.md](../../CONTRIBUTING.md). The procedure below gives a
result in the form that the database uses.

## Testing a radio adapter

Test each adapter model once, on any supported board.

1. Find the device ID with `lsusb` or `lspci -nn`. Find the driver with
   `readlink /sys/class/ieee80211/phy*/device/driver`.
2. Run `iw list`, and record these capabilities:
   - the interface modes: `mesh point` for a mesh link, `AP` for the
     client AP;
   - the interface combinations, which show whether the radio can run a
     mesh link and an AP at the same time;
   - the bands, and the maximum power of each channel.
3. Join the adapter to a running mesh. Check that a node with a wrong mesh
   secret is refused.
4. At a fixed distance, compare the signal that a neighbour reports for
   this adapter with the signal of another adapter. A large difference
   shows a driver that reports a transmit power that the radio does not
   deliver.
5. Run iperf3 across one mesh hop, in both directions.
6. Check that the permanent MAC address is real and unique. Check that it
   stays the same after a reboot, and after the adapter is plugged in
   again.
7. Record any fault under load, such as hangs, firmware errors or
   channels that the adapter refuses.

## Regulatory rules

Each mesh profile sets its regulatory mode. See
[Regulatory modes](regulatory.md).
