# Radios and mesh links

A mesh profile can define several mesh links. Each link has its own band
and channel, for example 5 GHz for throughput, and 2.4 GHz and HaLow for
range. Each node runs every link that it has a radio for, at the same
time. Routing takes the fastest path to each destination. Nodes with
different radios mesh over the links that they share.

## Links and radios

- Each link needs a radio of its own. A dual-band USB adapter is one
  radio, and carries one link on one band at a time. A card with two
  radios carries two links.
- A node with fewer radios than links takes the links in the order of
  the profile. Put the link that most nodes must use first.
- A radio that carries a link is reserved for Trellis. The node removes
  other interfaces on that radio, such as `p2p` or `wlan` interfaces that
  a network manager creates. A monitor interface on the channel of the
  link is kept.

The links of the mesh are set in the mesh profile. To add, change or
remove a link, change the mesh profile on all nodes. See
[Changing the whole mesh](mesh-changes.md).

## Assigning radios

The **Radios** page assigns radios to the links and to the client AP. By
default, each assignment is **Automatic**. The radio with the highest
transmit power carries the mesh, and the radio with the lowest transmit
power serves the client AP.

1. Open the **Radios** page.
2. Under **Role assignment**, set the field **Mesh on …** of a link, or
   **Client AP**, to one of these values:
   - **Automatic**: the node selects the radio.
   - **Always …**: this radio carries the link.
   - **Any radio in …**: any radio in this port carries the link.
   - **Off**: the node does not carry the link.
3. Optional: to stop the node from using a radio, turn on
   **Ignore this radio** in the panel of the radio.
4. Select **Review and save**. If the review opens, select **Apply**.

A link that moves to another radio is down for a few seconds.

## Channel load and channel survey

Settings → **Channels** shows the channel utilization of each link at
each node. A HaLow link has no channel load and no survey data.

To find a clearer channel:

1. Open Settings → **Channels**.
2. In the **Channel survey** panel, select **Survey channels**, then
   **Survey**.

   All nodes scan the bands of their links for a few seconds. The scan
   only receives. Each radio leaves its channel briefly.
3. Where a channel is clearly better, the panel shows **Move link to ch N
   on all nodes**. Select it to move the link on all nodes, as a
   mesh-wide change.

On the node, `meshctl survey` shows the last survey, and
`meshctl survey --start` starts a new one.

### The channel-busy alert

The node raises the alert `channel-busy` when the channel of a link is
60 % busy or more at any node for 10 minutes. Dips that stay above 50 %
do not reset the count. The alert names the node and the figure, and
links to the survey. It clears after 2 minutes under 50 %, or when no
node measures the channel.

The figure includes the traffic of the mesh itself. A link with heavy
traffic can therefore raise the alert on a clear channel. In that case,
the survey shows no better channel. The alert does not move the link.

## Off-channel guard

A mesh radio follows a channel switch announcement from a peer. For
example, a peer that detects radar moves the mesh in this way. A faulty
driver can also announce a switch that it never makes.

When a link stays for 30 seconds on a channel other than the channel in
the profile, the node raises `mesh-off-channel`. It then restarts the
link on its own channel. This happens at most once in 10 minutes for each
link. On a radar (DFS) channel, the node raises the alert only, and does
not move the link back.

Trellis announces no channel switch itself. A mesh-wide channel change
restarts the link on every node at the same moment. The link is down for
a few seconds.

## Band, width and range

- Higher bands give more throughput and less range.
- A link that is established but cannot carry traffic raises an alert.
  This happens when one end is too weak. Reduce the distance, use a
  narrower channel width, or use a band with longer range.
- Wider channels give higher throughput at short range, and less range.
  At 80 MHz, the noise floor is 6 dB higher than at 20 MHz, and the
  transmit power drops.
- Where the hardware database has the transmit power for each width, the
  **Radios** page and the profile editor show the link budget for the
  radio of this node. For example, an MT7916 transmits 20 dBm at 20 MHz
  and 13.5 dBm at 80 MHz. On that radio, 80 MHz costs 12.5 dB, which is
  about a quarter of the open-field range.
- Both ends of a link use the same width. Choose the width for the
  longest hop of the link.

## Radio temperature and PCIe link

- The **Radios** page shows the temperature of each radio whose driver
  has a sensor. Thermal throttling raises an alert. The **Mesh** page
  shows the nodes that are hot.
- For a PCIe radio, the **Radios** page shows the trained link (Gen and
  lanes) and its error state. `Marginal` means that the card and the slot,
  or the adapter, corrupt data and retransmit it. Under load, the card can
  hang and the node can reset. Reseat the card, or change the adapter or
  the slot.

## HaLow firmware and BCF

A Wio-WM6108 HaLow module needs two files in `/lib/firmware/morse`:

- the Morse Micro firmware, `mm6108.bin`;
- the board configuration file (BCF) of the module,
  `bcf_fgh100mhaamd.bin`.

Images include the firmware. A node obtains the BCF from one of these
sources. No manual step is required.

- the card, written by `trellis-deploy --card`. This is the default for
  the card of a HaLow board;
- another node of the mesh that holds both files. Nodes serve the files
  on the mesh only, on port 7373;
- the Morse Micro repository, over the uplink of the node.

Each file must match the SHA-256 checksum pinned in
`/usr/share/trellis/packaging/dkms-morse/firmware.pins`, whatever its
source. While a file is missing, the alert `halow-files-missing` names
it. A node with both pinned files serves them to other nodes.

Only a missing file is fetched. A file that is already in
`/lib/firmware/morse` under that name is never replaced, whatever its
content. Such a file can be another BCF, or the file of a
[trial](trials.md). A node with such a file does not serve the files.

## Capturing traffic on a link

A monitor interface on the channel of a link captures the traffic of
that link.

1. Run `meshctl radios`. The `PHY` column gives the radio of each link
   in the `ROLE` column.
2. Add a monitor interface on that radio, and bring it up. Replace `PHY`
   with the name from step 1:

   ```sh
   sudo iw phy PHY interface add mon0 type monitor
   sudo ip link set mon0 up
   ```

3. Capture the traffic:

   ```sh
   sudo tcpdump -i mon0
   ```
