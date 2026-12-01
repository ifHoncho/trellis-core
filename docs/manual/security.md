# Security

This chapter describes what Trellis protects, what the operator must
protect, and what remains open. The full threat model and its review
against the code are in [security.md](../security.md).

## What Trellis protects

| Threat | Protection |
|---|---|
| A radio in range without the mesh secret | Mesh links use 802.11s with SAE. A node without the mesh secret cannot peer. Every link is encrypted for each hop, with management frame protection. |
| A client of the client AP | The client AP uses WPA2 with a passphrase of its own for each node. The passphrase gives access to the client network, not membership of the mesh. Client ports drop the control traffic of the nodes, and rogue DHCP servers, router advertisements and IGMP queries from clients. |
| A host on the uplink network | The firewall of the node drops new connections from the uplink, except SSH, the web UI where it is allowed, and the ports that the operator opens. The node forwards no new connections from the uplink into the mesh. See [Access from outside the mesh](access.md#access-from-outside-the-mesh). |
| The web UI | Sign-in with the admin password is required. Five wrong passwords from one address lock that address out for a time. The password is stored as a salted hash. |
| A tampered release | Each package carries an Ed25519 signature. A node installs only packages signed by a key that it trusts. `trellis-deploy` checks the checksums and signatures of a release before it changes a node. |
| A faulty release | An upgrade tests the node afterwards, and goes back to the previous release when the node is not healthy. |
| Positions | Positions stay inside the mesh, and never pass through a gateway. One switch in the mesh profile stops every node from reporting its position. |
| The site link | WireGuard encrypts and authenticates the tunnels between sites, with a key for each member node. An unknown key gets no answer. |

## What the operator protects

- **The mesh secret.** Whoever has the mesh secret can join a node to the
  mesh, route traffic, read the traffic that crosses that node, and send
  mesh-wide changes. The mesh secret is in these places:
  - the mesh profile file, such as `mesh.yaml`;
  - the profile code and the QR code of **Share profile**;
  - a card written with `trellis-deploy --card`, until the first boot of
    the node;
  - the storage of every node.
- **The nodes.** The storage of a node is not encrypted. Whoever holds a
  node can read its mesh secret and the hash of its admin password.
  Treat the mesh secret of a lost node as known.
- **The admin password and the operator account.** A signed-in admin can
  set the password and keys of the operator account, and so obtain a
  shell with `sudo`.
- **The SSH key of the computer that runs `trellis-deploy`.** With
  `--setup --sudo-nopasswd`, the SSH key alone gives root access to every
  node. See [Passwords and sudo](install-deploy.md#passwords-and-sudo).

## What remains open

- **A captured node cannot be shut out of the mesh.** Re-keying the mesh
  from one node is planned. Until then, a captured node requires a new
  mesh profile, set up on every node.
- **The client network is flat.** A client reaches every other client on
  the mesh. A compromised phone can attack the other clients.
  **Client isolation** stops the clients of one client AP from reaching
  each other. See [Changing the client AP](clients.md#changing-the-client-ap).
- **The web UI certificate is self-signed.** The browser trusts it on the
  first connection. A client on the client AP can present another
  certificate at that first connection.
- **Setup mode is open.** The setup AP has a published passphrase, and
  the first visitor sets the admin password. Set nodes up under physical
  control. Alternatively, write the card with `trellis-deploy --card` and
  a mesh profile. Such a node skips setup mode.
- **Talk groups are not authenticated.** Any client can join or talk on a
  talk group, as with the ATAK groups.
- **Jamming** of the radio or of the GNSS signal cannot be stopped by
  software. A node reports the position that its receiver gives.
