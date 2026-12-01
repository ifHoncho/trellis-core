# ATAK on a Trellis mesh

ATAK works on a Trellis mesh without a TAK Server. Situational awareness
(SA) and chat travel as multicast. The mesh carries multicast only to the
nodes that have listening clients. This chapter gives the recommended
settings for the phones.

Menu names follow recent ATAK-CIV releases, and differ between versions.
If a setting is not found under the name given here, search the ATAK
settings for it.

## Joining the mesh

1. Connect each phone to the client AP of its own node. See
   [Connecting clients](clients.md).
2. Leave the network settings of the phone on automatic (DHCP).

   Every node gives out the same gateway and DNS server, `10.73.0.1`. The
   settings of the phone therefore stay the same when the phone moves to
   another node.
3. Turn off any VPN on the phone, or exclude local networks from it.

   With a VPN active, outgoing reports reach the mesh, but incoming
   multicast does not pass through the tunnel. The map and chat stay
   empty.

SA and chat between phones on the mesh need no TAK Server and no VPN.

## Multicast groups

Use the ATAK defaults:

| Traffic | Default group | Delivery |
|---|---|---|
| SA (position reports) | `239.2.3.1:6969` | Only to nodes with listeners. |
| GeoChat | `224.10.10.1:17012` | Only to nodes with listeners. The group is not link-local. |
| Plugin traffic, such as voice | Set by the plugin | Unknown groups are not filtered, and pass normally. |

Do not move ATAK or a plugin onto these groups:

- `239.255.255.250` (SSDP) and `224.0.0.252` (LLMNR). Every node drops
  them.
- `224.0.0.0/24`, link-local multicast. It is flooded to every node, and
  limited to 20 packets per second at each node.

## Packet format

In the network preferences of ATAK, set the TAK protocol for mesh
(multicast) SA to **version 1** (protobuf), not the XML format
(version 0). Use the same protocol version on all phones of a mesh.

A protobuf position report is a few hundred bytes. With 50 listening
nodes, the multicast packet type of batman-adv carries packets of up to
about 980 bytes. An XML report with a callsign, a group and a few details
can exceed that size. Such a packet goes as separate unicast copies to up
to 16 listening nodes, and is flooded beyond that. Smaller packets also
take less airtime on every hop.

## Reporting rate

Every SA report goes to every node with an ATAK phone. The reporting
rate of each phone therefore adds load across the whole mesh. Use
dynamic reporting, where the rate follows movement, and keep the rates
moderate:

| Setting | Recommended | Effect |
|---|---|---|
| Reporting strategy | Dynamic | A stationary phone reports rarely. |
| Stationary rate | 30–60 s | Shows that a stationary phone is active. |
| Moving rate | 5–10 s | Smooth tracks without saturating the mesh. |
| Constant rate, if used | 5 s or more | Never faster on a radio mesh. |

For example, 50 moving phones that report every 5 s, with about 300 bytes
each, load the mesh with about 3 kB/s before delivery on each hop. This
load is small for standard Wi-Fi links. On HaLow links, it is the main
figure to watch.

## Power saving

The client AP delivers multicast to each phone as unicast. A phone in
power save mode therefore receives SA and the IGMP queries of the mesh
reliably, and its group memberships do not time out.

Android battery optimisation can still stop ATAK in the background.
Exempt ATAK from battery optimisation in the Android settings.

## Checking the multicast path

1. On any node, run `meshctl status`.
2. Check the `multicast:` line under batman-adv. It must read
   `efficient`, with `IGMP querier ok`.

   `partial` or `flooding` means that a node requests all multicast. That
   node shows a `multicast-want-all` warning with the reason. The usual
   reasons are these:
   - No querier yet. This is normal in the first minute after a node
     starts.
   - An IGMP querier on a client.

The `packet type` counters (`tx`, `rx` and `fwd`) on the same line grow
while batman-adv uses its multicast packet type. batman-adv uses it for
every packet that fits. A packet too large for it goes as separate
unicast copies to up to 16 listening nodes (`batman.multicast_fanout`).
Both methods are acknowledged and use fast rates. Only beyond 16
listening nodes is the packet flooded.

The **Multicast** page of the web UI shows the same state.

## Nodes on the map

A node with a GNSS receiver reports its own position to ATAK.

- The node appears under its callsign as equipment (`a-f-G-E-S`, friendly
  ground equipment), not as a person.
- Its remarks give the fix, the number of satellites and the accuracy.
- The node reports once a minute while it is still, and at once when it
  moves. Its marker goes stale on the map 3 minutes after its last
  report.

When a node leaves the mesh, another node continues to announce its last
known position. The marker stays on the map, labelled with the callsign
of the node and "(last known)". Its remarks read "last known position:
not on the mesh since HH:MM UTC". The last known position is dropped
12 hours after the node was last heard. When the node returns, its own
reports restore the plain callsign within a minute or two.

### A node without a receiver

A node without a receiver takes its position from an ATAK client that is
connected to the client AP or an Ethernet port of the node. The node is then still on
the map, and its remarks say so. The node uses these positions only:

- the position report of the client itself, in XML or TAK protocol. A
  marker that the client shares is not used.
- a GPS fix (CoT how `m-g`). ATAK without a fix reports its last point
  or a point set by hand, which is not used.

The node does not use these sources:

- a client that the node fed its own fix in the last two minutes (see
  [The node as the phone's GPS](#the-node-as-the-phones-gps));
- a source that reports several units, such as a TAK gateway that passes
  reports on;
- clients on other nodes.

Settings → **System** shows the reason when a client is not used. Other nodes
see such a position marked as the position of a client. The receiver of
the node itself always has priority.

### Turning node positions off

No setting is needed on the phones. Positions stay inside the mesh, and
are never routed to an uplink.

- To stop all nodes from appearing on the map (emission control), turn
  off **Node positions to ATAK** in Settings → **Mesh profile**, and send the
  change to every node. The last known positions are cleared.
- To stop one node, turn off **Report node position to ATAK** in
  Settings → **Node** on that node.

Neither setting affects the reports of the phones, which are set in ATAK.

## The node as the phone's GPS

A node with a GNSS fix sends the fix once a second as NMEA (GGA and RMC).
It sends the fix to UDP port 4349 of each ATAK client that is connected
to the client AP or an Ethernet port of the node. Port 4349 is the external GPS input of
ATAK.

A client counts as running ATAK when it sent its own position report in
the last two minutes. Other clients receive nothing. A TAK gateway that passes on the reports of other units
receives nothing either.

A receiver with a good antenna on the node replaces the weaker receiver
of the phone. This helps inside a vehicle, or with the phone in a pocket.

1. In the GPS preferences of ATAK, select the external GPS.
2. Leave its port at the default, 4349.

Clients on other nodes receive nothing. The node stops sending when node
positions are off, or when the node has no current fix. Settings → **System**
shows how many clients receive the fix, or why none do.
