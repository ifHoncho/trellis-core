# When something is wrong

A node identifies most faults itself, and raises an alert with the cause
and the corrective action. This chapter describes the diagnostic tools,
and the procedures for the faults that a node identifies.

## Diagnostic tools

- **Alerts page.** Each alert gives the cause and the corrective action.
  **Ignore** hides an alert from the **Overview** page and from the alert
  count, in that browser. The alert stays on the **Alerts** page. It is
  shown again when its severity rises, or when it returns after it has
  been clear for 1 hour.
- **`meshctl status`** shows the full state of the node as text. Its
  `Warnings` list shows each alert as `[LEVEL] code: message`.
- **`sudo meshctl doctor`** checks the kernel, batman-adv, the radios,
  the helper programs and the configuration. Its report is formatted for
  a bug report.
- **Hardware.** Settings → **System** → **Hardware** shows the CPU
  temperature, CPU and memory use with 3 minutes of history, storage,
  supply voltage, radio temperatures and PCIe links. In
  `meshctl status`, the `host:` line shows the same.

## Hardware alerts

The node raises the hardware alerts at these thresholds:

| Alert | Warning | Fault |
|---|---|---|
| `host-hot` | At the throttle point (passive trip point; default 80 °C) | 5 °C below shutdown |
| `undervoltage` | Undervoltage now (Raspberry Pi). A note for 10 minutes after. | — |
| `disk-full` | Filesystem 90 % full or more | 97 % or more |
| `memory-low` | Free memory under 10 % | Under 5 % |

The procedures below start from `meshctl status` on the node. The
**Alerts** page shows the same alerts.

## A node does not join the mesh

1. Run `meshctl status`.

   The `DIRECT LINK` table of each mesh link lists the nodes that this
   node has a link with.
2. If the warnings include `no-hard-interfaces`, the node has no radio or
   wired port on the mesh. Run `meshctl radios`, and check that a radio
   has the role `mesh`. Check that its `BANDS` column includes the band
   of the mesh profile.
3. If the mesh link shows an `SAE` line with authentication failures,
   the neighbour did not answer, or the two nodes have different mesh
   profiles. Compare the profiles:
   1. On a node of the mesh, run `sudo meshctl profile show > mesh.yaml`.
   2. Copy `mesh.yaml` to this node.
   3. Run `sudo meshctl profile same mesh.yaml /etc/trellis/profile.yaml`.

      The command names the settings that differ.
   4. If the profiles differ, run
      `sudo meshctl profile install mesh.yaml`.
4. If the warnings include `mesh-not-joined`, run `sudo meshctl doctor`,
   and correct the failed checks that it lists.

## Clients have no internet

1. Run `meshctl status` on the node that the client is connected to.

   The `Internet:` line names the gateway in use.
2. If the warnings include `no-gateway`, no node of the mesh shares an
   uplink. Connect an uplink to a node. See [Sharing an uplink](uplink.md).
3. Check the `USABLE` column of the gateway table. It gives the reason
   that a gateway is not used, for example `no: its WAN is unhealthy`.
4. If the warnings of the gateway node include `wan-portal`, its uplink
   is behind a captive portal, and is not shared. Sign in to the portal
   from a client of that node. See
   [Captive portals](uplink.md#captive-portals).

## `.mesh` names do not resolve

1. Open the node by its address: `https://10.73.0.1` from a client of the
   node. Addresses work without the DNS server of the node.
2. On the client, turn off Private DNS (Android), secure DNS in the
   browser, and any VPN. Each of these sends name lookups to another
   server instead of the node.
3. If the warnings of the node include `dhcp-no-dnsmasq`, install
   dnsmasq: `sudo apt install dnsmasq-base`.

## The web UI does not load

1. Run `meshctl web` on the node.

   The command lists the addresses of the web UI for the clients of the
   node and for the mesh. It also states whether the web UI answers on
   the uplink network.
2. Open an address from that list with `https://`. On the first
   connection, the browser warns about the self-signed certificate of the
   node. Accept the certificate.
3. From the uplink network, the web UI answers only while
   **Web UI from uplink** is on. Turn it on in Settings → **Access**, or with
   `meshctl web wan-access on`. A node in setup mode does not serve the
   web UI on its uplink network.

## Unplanned resets

The **Alerts** page lists restarts without a shutdown. Each entry gives
the cause from the kernel crash record: a card hang, a kernel panic, or a
SysRq from the serial console. With no crash record, the cause is power
loss.

- A kernel oops that the kernel recovers from is not a reset.
- A crash while `meshctl trial` or `meshctl prepare` loads a driver is a
  reset.
- The time of a reset comes from the clock as chrony sets it. On a board
  without an RTC, a reset during a boot whose clock was never set is
  dated by the start of the next boot. With no RTC and no time source in
  reach, the time shows as unknown, and the 24-hour alert counts only the
  resets found at this boot.
- Reset detection requires a pstore backend. `meshctl doctor` reports
  whether the board has one. On a Raspberry Pi 4 or CM4, add
  `dtoverlay=ramoops-pi4` to `config.txt`.

## trellis-deploy fails

The messages of `trellis-deploy` and their corrective actions are in
[When a run fails](install-deploy.md#when-a-run-fails).

## Reporting a fault

To report a bug or a hardware result, see
[CONTRIBUTING.md](../../CONTRIBUTING.md). Include the output of
`sudo meshctl doctor`.
