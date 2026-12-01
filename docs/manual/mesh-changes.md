# Changing the whole mesh

All nodes of a mesh need the same mesh profile: its links, channels,
mesh secret and regulatory mode. A change to the mesh profile is made on
one node and sent to all other nodes. All nodes then switch to the new
profile at the same moment.

## Requirements

- The web UI of any node of the mesh.
- All nodes powered on and in range.
- One location that sends changes. Do not send changes from two locations
  at the same time.

## Procedure

1. Open Settings → **Mesh profile**, and make the change.
2. Select **All nodes**.

   **This node only** changes this node alone, for testing.
3. In **Switchover in**, select when the nodes switch. The default is
   1 minute.
4. Select **Review and send**.

   The review lists the nodes that cannot follow the change, for example
   a node with no radio for a new link, or a node with an older release.
   It also lists the nodes whose regulatory mode changes, and the nodes
   that are off or out of range.
5. Select **Send to all nodes**.

   The **Mesh change** panel shows each node as it receives the change,
   and the time of the switchover. At the switchover, all nodes change to
   the new profile.

## From the command line

- `meshctl profile edit` opens the current mesh profile in `$EDITOR`,
  shows the impact of the change, and sends the change on confirmation.
- `meshctl profile push FILE` shows the impact of a profile file. With
  `--yes`, the command sends the file as it is.

See [Command line (meshctl)](meshctl.md#mesh-profile).

## Nodes that miss a change

- A node that is out of range during the change takes it the next time
  it hears a node that has it. The two nodes must still share a link.
- A node that is off during the change starts on the old channel, and
  finds few peers. After 1 minute, it scans the other channels and bands
  of its radios. When it hears the mesh, the **Alerts** page shows where,
  and the node takes the new profile there.
- A node whose only link is HaLow cannot scan for the mesh. Install the
  mesh profile on it again by hand. See
  [Installing a profile on one node](#installing-a-profile-on-one-node).
- When the mesh is partitioned and both partitions change the mesh
  profile, the two changes are reconciled when the partitions merge. The
  later change applies everywhere. The node that detects the conflict
  saves the other profile to a file and raises an alert, so that the
  other profile can be sent again.

## A pending change

Until the switchover, every page shows the pending change in a banner.
No second mesh-wide change can be sent before the switchover, because it
would replace the first.

- To correct a pending change, select **Replace…** in the banner. The
  editors open on the pending profile. Make the correction and send it.
  The new change replaces the pending one.
- To cancel a pending change, select **Cancel…** in the banner, then
  **Cancel the change**. The node sends the current profile again, and
  nothing changes at the switchover.
- From the command line, `meshctl profile push --replace --yes FILE`
  replaces a pending change. To cancel a pending change, send the current
  profile file of the mesh in the same way.

## Changes made at the same time

No change silently overrides another.

- The web UI refuses a change when the profile or the node settings
  changed on the node after the page loaded them. Such a change can come
  from another session, another node or `meshctl`. The page shows the
  reason, and loads the current settings. Make the edits again. See
  [Making a change](web-ui.md#making-a-change).
- `meshctl profile edit` refuses to send when the profile changed on the
  node during editing. The edits are saved to a file.
- `meshctl profile push FILE` flags a file that is older than the current
  mesh profile. Start from `meshctl profile edit` or `meshctl profile
  show` instead. The command is refused while a change is pending, unless
  `--replace` is given.

## Installing a profile on one node

A profile can be installed on one node without a change to the other
nodes. Use this for a node that missed a change and cannot find the mesh.

1. On a node of the mesh, open Settings → Mesh profile →
   **Share profile**, and select **Download file**.
2. On the node that missed the change, open Settings → Mesh profile →
   **Install another profile**.
3. Paste the contents of the file in **Profile code**.
4. Select **Review and install**.

   The review shows the impact of the change on this node.
5. Select **Change this node**.

From the command line, run `sudo meshctl profile show > mesh.yaml` on a
node of the mesh. Copy `mesh.yaml` to the other node, and run
`sudo meshctl profile install mesh.yaml` there.

## Sharing the profile with a new node

A new node joins the mesh with the mesh profile. The profile holds the
mesh secret. Share it with authorized personnel only.

1. On a node of the mesh, open Settings → Mesh profile →
   **Share profile**.

   The dialog shows a QR code and the profile code.
2. On the new node, in the setup wizard, select **Join a mesh**, and scan
   the QR code or paste the profile code. See
   [Setting a node up from a phone](setup-phone.md).

**Copy profile code** copies the code, and **Download file** saves the
profile as a file.
