# Sharing an uplink

A node with a local uplink acts as a gateway, and shares the uplink with
the mesh. An uplink is the internet connection of one node, for example
a router with LTE or satellite service. Every client on the mesh uses the
best available gateway.

## The uplink interface

The uplink is the first of these interfaces that exists:

1. the interface named in **Uplink interface** (`gateway.wan`);
2. an Ethernet port with the role **Uplink** (`wan`);
3. the interface of the default route of the system.

## Connecting an uplink

**Requirements:**

- A router that provides the uplink, for example a router with LTE or
  satellite service, with an Ethernet port.

**Procedure:**

1. Connect the uplink to an Ethernet port of the node.

   A port with the role **Automatic** becomes the uplink when a router
   that serves DHCP is detected on it.
2. Optional: to make the port the uplink in all cases, open
   Settings → **Ports**, and set its **Role** to
   **Uplink: always the internet uplink**. Then select
   **Review and save**. If the review opens, select **Apply**.
3. Open the **Internet** page.

   **Local uplink** shows the uplink and its state. When both uplink
   checks pass, the node shares the uplink with the mesh.

To stop a node from sharing its uplink, turn off **Act as gateway** in
Settings → **Internet** (`gateway.mode: off`). The node still uses the
gateways of other nodes.

## Uplink checks

Two checks decide whether a node shares its uplink. Both checks run over
the uplink.

- **Ping.** The node pings the **Probe targets**
  (`gateway.probe_targets`) every **Interval (ms)**
  (`gateway.probe_interval_ms`). The defaults are `1.1.1.1`, `8.8.8.8`
  and `9.9.9.9`, every 1000 ms. After 3 rounds with no reply, the node
  withdraws the uplink. After 3 rounds with a reply, the node restores
  it.
- **Web check.** The node sends an HTTP request to each URL in
  `gateway.web_check_urls`, and expects an empty response with status
  204. The defaults are the
  connectivity check URLs of Google, Cloudflare and Ubuntu. The check runs
  every minute, and when the ping state changes. Any other response, such
  as a redirect or a page, means a captive portal.
  `gateway.web_check: false` turns the web check off.

The requests carry no cookies and no details of the node. The checked
sites and the ping targets see the public address of the uplink.

## Captive portals

An uplink behind a captive portal is not shared, even when ping succeeds.
The **Internet** page shows `captive portal`, with the response
received. In `meshctl status`, the `Internet:` line shows
`BEHIND A LOGIN PAGE`.

1. Connect a client to the node that has the uplink.
2. On the client, open any `http://` page.

   The portal page opens.
3. Sign in to the portal.

While no other gateway is available, the clients of the node still use
the uplink, so that they can reach the portal. The web check then runs
every 10 seconds. The node starts to share the uplink when the check
passes.

When no web check URL responds, for example because the URLs are
blocked, ping alone decides.

## Gateway selection and failover

Each node selects a gateway for its own clients. The selection uses the
announced capacity of each gateway and the quality of the mesh path to
it. The **Internet** page shows the gateway in use and all gateways.

When the gateway in use fails, new connections move to another gateway
within seconds. Connections that were open through the failed gateway
break, because the new gateway has a different public address. Traffic
inside the mesh, such as ATAK and a TAK Server on the mesh, does not pass
through a gateway, and a gateway failure does not affect it.

## Settings

Settings → **Internet** holds these settings:

| Setting | Key in `node.yaml` | Default | Function |
|---|---|---|---|
| **Act as gateway** | `gateway.mode` | On (`auto`) | Shares a working uplink with the mesh. Off: the node uses other gateways only. |
| **Uplink interface** | `gateway.wan` | Empty | The uplink interface. Empty: the port with the role **Uplink**, or else the interface of the default route. |
| **Announced downlink (Mbit/s)** | `gateway.down_mbit` | 20 | The download capacity of the uplink that the node announces to the mesh. Gateway selection uses it. |
| **Announced uplink (Mbit/s)** | `gateway.up_mbit` | 5 | The upload capacity of the uplink that the node announces to the mesh. Gateway selection uses it. |
| **Probe targets** | `gateway.probe_targets` | `1.1.1.1`, `8.8.8.8`, `9.9.9.9` | The uplink is healthy while any target responds. |
| **Interval (ms)** | `gateway.probe_interval_ms` | 1000 | The interval between ping rounds. |
