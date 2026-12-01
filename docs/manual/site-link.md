# Linking sites over the internet

A site link joins parts of one mesh at different locations into one mesh,
over the internet. The linked mesh has one client network and one set of
DNS names. It shares gateways, ATAK traffic and voice. All parts use one
mesh profile.

At each site, one or two nodes with an uplink carry the link. These nodes
are the members. Two members at a site provide redundancy. The link is a
set of WireGuard tunnels between members at different sites.

## Requirements

- At each site, a node with an uplink to the internet.
- For each pair of sites, at least one member with a public address or
  name, and a forwarded UDP port. The default port is 51873. A member
  behind NAT without a forwarded port connects outbound only.
- Release 0.3.0 or later on all nodes. Earlier releases cannot read a
  profile with a site link, and refuse it.

## Setting up a site link

1. On a node of the first site, open the **Internet** page.

   The **Site link** panel shows the site link key of this node. On the
   node, `meshctl site` shows the same key, and prints the profile line to
   add.
2. In the **Members** panel, add the members:
   - **Add this node** adds the node whose web UI is open.
   - **Add a heard node…** adds a node of the mesh by name.
   - **Add by key** adds a member at a site that is not linked yet. Enter
     its **Public key**.
3. For each member, enter the **Name**, the **Site** and the
   **Endpoint**.

   The endpoint is the public address or name and the forwarded UDP port,
   for example `hq.example.org:51873`. Leave **Endpoint** empty for a
   member behind NAT. Members at one location must use one site name.
4. Select **Review and send to all nodes**, then **Send to all nodes**.

   The profile goes to all nodes at this site, as a mesh-wide change.
5. On a node of this site, open Settings → **Mesh profile** →
   **Share profile**, and select **Download file**.
6. At each other site, install the profile on one node:
   1. Open Settings → **Mesh profile** → **Install another profile**.
   2. Paste the contents of the file in **Profile code**.
   3. Select **Review and install**.
   4. Select **Change this node**.

   The other nodes of that site take the profile from that node.

   Do not send the profile to all nodes again at the second site. That
   creates a second change, which is reconciled with an alert when the
   sites connect.
7. Check the link. On a member, the **Site link** panel and `meshctl site`
   list each peer with its last handshake and tunnel state.
   `meshctl status` lists the nodes at the other sites.

A tunnel that is down shows the cause: no endpoint at either end, a name
that does not resolve, no local uplink, or no response.

## The member list in the profile file

The member list can also be written in the mesh profile file:

```yaml
site_link:
  members:
    - {name: hq-1, site: hq, public_key: "…", endpoint: "hq.example.org:51873"}
    - {name: hq-2, site: hq, public_key: "…", endpoint: "203.0.113.7:51873"}
    - {name: field-1, site: field, public_key: "…"}
```

Members link only to the members of other sites. The review flags sites
that cannot connect, because neither end has an endpoint. It also flags
members at different sites that are already connected without the link.

## Removing members

1. In the **Members** panel, select **Remove** beside the member.
   **Remove all** clears the list. Once it is sent, the site link is off
   on all nodes.
2. Send the profile in the same way as when the link was set up: from one
   node while the link is up, or at each site.

A member keeps its peers listed while the profile lists them.

## A new key

**New key…** on the **Internet** page, or `meshctl site --new-key`,
generates a new site link key for the node. Use it when the key is
compromised.

The member drops off the link until the profile lists the new key. The
web UI adds the new key to the member list, ready to send.

## Settings

| Setting | Default | Function |
|---|---|---|
| `site_link.port` | 51873 | The UDP listen port on every member. The port is opened automatically when the firewall is closed. |
| `site_link.mbit` | 10 | The throughput figure that batman-adv uses to rank a tunnel. It is not a limit and not a measurement. Keep the default. A higher figure makes gateways at other sites compete with local gateways. The setting also adds a hop penalty, so that local traffic never passes through another site. |
| `site_link.mtu` | 1420 | The WireGuard MTU. The tunnels inside carry 38 bytes less. Larger frames pass, because batman-adv fragments unicast frames, and WireGuard fragments broadcast frames. |
| `site_link.multicast_kbit` | 1000 | The limit for broadcast and multicast on each tunnel, in each direction, in kbit/s. Traffic above the limit is dropped at the tunnel. |

## Operation

- Tunnels use the uplink of the member only, never the mesh. A member
  without an uplink retries until it has one.
- Members require `nft` (`nftables`, installed with Trellis). A member
  drops traffic that is addressed as tunnel traffic but did not arrive
  through WireGuard, from the uplink network or the client network.
  `meshctl site` shows the count of dropped packets when it is not zero.
- A profile passes between nodes whole, in one message of about 8 kB. A
  member list that is too long for that is refused at review, before it
  is sent. The limit is about 40 members with names and endpoints.
- When a reachable member reports a tunnel down that was up in the last
  day, the node treats the missing nodes as behind the site link, and
  raises an alert. Nodes that hear such a member do not scan other
  channels for the missing part of the mesh. See
  [Nodes that miss a change](mesh-changes.md#nodes-that-miss-a-change).
  Nodes that hear no member still scan. A tunnel that was never
  established does not count.
- Every node shows the state of the link, whether it is a member or not.
  `meshctl site` lists every member with its reported tunnels. The
  **Overview** and **Internet** pages show the same.
- Broadcast traffic, and multicast traffic that batman-adv floods, reach
  every node at the other sites, up to `site_link.multicast_kbit` on each
  tunnel. This rate is sufficient for ATAK and voice, and not for video.
  Multicast to few listeners goes as unicast copies, which do not count
  against the limit.
