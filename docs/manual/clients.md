# Connecting clients

A client is a phone, laptop or other device that connects to a node. A
client connects to the client AP of a node, or to an Ethernet port of the
node. Every client on the mesh reaches every other client and node.

## The client AP

Each node runs its own client AP. The client AP of each node has its own
network name and passphrase:

- The network name is the callsign of the node, unless another name is
  set.
- The passphrase is generated at the first start of the node, unless
  another passphrase is set.
- The client AP uses WPA2 with a passphrase.

Connect each client to the client AP of its own node. The network
settings of the client are the same on every node.

## Connecting a client by Wi-Fi

**Requirements:**

- The web UI of the node, or a shell on the node.

**Procedure:**

1. Open the **Devices** page of the node.

   The **Client AP** panel shows a QR code, the **Network** and the
   **Passphrase**. **Show** displays the passphrase.

   On the node, `meshctl ap` shows the same network name, passphrase and
   QR code.
2. On the client, scan the QR code with the camera. Alternatively, select
   the network and enter the passphrase.
3. Leave the network settings of the client on automatic (DHCP).

   The client receives an address from the node, `10.73.N.100` to
   `10.73.N.199`. Its gateway and DNS server are `10.73.0.1`.

The client appears in the **Wi-Fi** panel of the **Devices** page, with
its address, signal, rate and time joined.

## Connecting a client by Ethernet

A client can connect to an Ethernet port of the node. The port must have
the role **Automatic** or **Devices**. A port that is not listed in the
node configuration is automatic.

1. Connect the client to an Ethernet port of the node.
2. Leave the network settings of the client on automatic (DHCP).

The client appears in the **Wired** panel of the **Devices** page. The
**Ethernet ports** panel shows the role of each port and the reason for
it.

## Port roles

Settings → **Ports** sets the role of each Ethernet port.

| Role | Function |
|---|---|
| **Unlisted: automatic, shared with the system** | The port is not in the node configuration. Trellis detects its role, and shares the port with the network manager of the system. |
| **Automatic: role detected by Trellis** | The port becomes the uplink when a router that serves DHCP is detected on it. Otherwise, it is a client port. |
| **Devices: always a client port** | The port is always a client port. |
| **Uplink: always the internet uplink** | The port is always the uplink. See [Sharing an uplink](uplink.md). |
| **Mesh: wired backhaul to another node** | The port carries the mesh to another node over a cable. |

To change the role of a port:

1. Open Settings → **Ports**.
2. In the **Role** column, select the role.
3. Select **Review and save**. If the review opens, select **Apply**.

A change of the role of the port that serves the web UI session can
disconnect the session.

## Changing the client AP

1. Open Settings → **Wi-Fi**.
2. In the **Client AP** panel, change the settings:

   | Setting | Function |
   |---|---|
   | **Enable client AP** | Turns the client AP on or off. With the client AP off, the node has wired clients only. |
   | **Network name** | The network name. Empty: the callsign. |
   | **Passphrase** | 8 to 63 characters. Empty: the generated passphrase. **Revert to generated** returns to the generated passphrase. |
   | **Band** | 5 GHz or 2.4 GHz. The default is 5 GHz. The node falls back to 2.4 GHz when the radio cannot run a 5 GHz AP. |
   | **Channel** | Empty: the node selects a channel that is not a radar (DFS) channel, away from the channel of the mesh link. A DFS channel starts after a channel availability check of 1 minute or more. |
   | **Client isolation** | When on, the clients of this AP reach the mesh, but not each other. |

   A client AP that shares a radio with a mesh link uses the band and
   channel of that link. **Band** and **Channel** then have no effect.
   See [More radios (optional)](hardware.md#more-radios-optional).
3. Select **Review and save**.

   The review shows the impact of the change on the clients of the client
   AP.
4. Select **Apply**.
5. After a change of the network name or the passphrase, connect each
   client again with the new settings.

## Moving between nodes

A client that moves to the client AP of another node keeps its address
while its first node is on the mesh. When the first node is gone, the
client receives an address from the new node.

## Names

A client reaches any node by its name, `CALLSIGN.mesh`, and its own node
as `node.mesh`. The names require the DNS server of the node. These
settings send name lookups to another server, so that `.mesh` names do
not resolve:

- Private DNS on Android;
- secure DNS (DNS over HTTPS) in the browser;
- a VPN.

Turn these off, or use addresses instead of names.

A VPN on a client also stops multicast traffic, such as ATAK position
reports, from reaching the client. See [ATAK on a Trellis mesh](atak.md).
