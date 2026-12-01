# Access and the operator account

A node has two credentials:

- the **admin password** of the web UI. See
  [Changing the admin password](web-ui.md#changing-the-admin-password).
- the **operator account**, for SSH login to the node.

The firewall of the node controls access from outside the mesh, such as
the uplink network.

## The operator account

The operator account is the Linux account `trellis`. It is used for SSH
login to the node.

- The account can run `sudo`. `sudo` asks for the password of the
  account.
- The primary group of the account is `trellis`. The account runs
  `meshctl` without `sudo`.
- SSH is always on for the account.

The setup wizard creates the operator account in its **Access** step. A
node set up from a card written with `trellis-deploy --card` creates the
account at first boot. See
[Setting up a card](install-image.md#setting-up-a-card). A node installed
by `trellis-deploy` has no operator account until one is set up in
Settings → Access → **Operator account**.

| Setting | Description |
|---|---|
| **Password** | 8 to 128 characters. In the setup wizard, the default is the web UI admin password. |
| **SSH keys** | The keys in `/home/trellis/.ssh/authorized_keys`. A key is added by pasting the public key, or by importing the keys of a GitHub user from `github.com/USER.keys`. The node fetches GitHub keys over its uplink. The SHA256 fingerprint of each key is shown before the key is saved. Keys added to the file by hand are kept and shown. Other lines in the file, such as comments and certificates, are kept unchanged. |
| **Password authentication** | On by default. When it is off, the `trellis` account can log in over SSH with a key only. Other accounts are not affected. It can be turned off only when the account has at least one key. Removing the last key turns it on again. |

### Changing the operator account

1. Open Settings → Access → **Operator account**.
2. To set the password, enter it in **Password** and **Confirm**. When
   the account already has a password, the first field is
   **New password**. An empty field leaves the password unchanged.
3. To add an SSH key, paste the public key in **Public key**, and select
   **Add key**. To import the keys of a GitHub user, enter the user name
   in **GitHub user**, and select **Import**.
4. To remove a key, select **Remove** beside it.
5. Set **Password authentication**.
6. Select **Save account**.

On a node without `openssh-server`, the panel shows **SSH server** as
`Not installed`. Install it with `sudo apt install openssh-server`.

### Logging in

Log in with SSH as `trellis`, at one of these addresses:

- `ssh trellis@10.73.0.1` from a client of the node;
- `ssh trellis@CALLSIGN.mesh` from anywhere on the mesh;
- the uplink address of the node, while **SSH from uplink** is on.

## Access from outside the mesh

The firewall of the node is the nftables table `inet trellis_fw`. It is
set in Settings → Access → **Firewall**, or with `firewall.*` in
[node.yaml](config-files.md#node-configuration).

The loopback interface `lo`, the bridge `br-mesh` and the gateway
interface `anycast0` are trusted and not filtered. The bridge carries the
mesh, the client AP and the client ports. The
rules apply to all other interfaces: the uplink, VPNs and container
links. The **Firewall** panel lists the interfaces as **Trusted** or
**Filtered**.

When **Drop new connections from filtered interfaces** is on
(`firewall.wan: closed`), the firewall applies these rules:

- **Input.** The node accepts these connections, and drops all other
  input:
  - established and related traffic;
  - ICMP and ICMPv6;
  - DHCP replies (udp/68, udp/546);
  - SSH (tcp/22), while **SSH from uplink** is on (`firewall.ssh`). New
    SSH connections are limited to 10 per minute from each address,
    with a burst of 10;
  - the web UI (tcp/80, tcp/443), while **Web UI from uplink** is on
    (`web.wan_access`);
  - the ports in **Also accept** (`firewall.allow`).
- **Forward.** New connections from filtered interfaces into the mesh are
  dropped. DNAT port forwards pass. Outbound traffic, including shared
  internet, is not affected.

This setting is on by default for nodes set up by Trellis. The setup
wizard and `trellis-deploy --card` turn on web UI and SSH access from the
uplink by default. A node in setup mode has no admin password yet, and
does not serve its web UI on the uplink.

### Opening a port

1. Open Settings → **Access**.
2. In the **Firewall** panel, enter the port in **Also accept**, as
   `tcp/PORT` or `udp/PORT`. Separate several ports with spaces.
3. Select **Review and save**. If the review opens, select **Apply**.

   **Effective** lists the ports that the firewall accepts.

### The firewall off

When **Drop new connections from filtered interfaces** is off
(`firewall.wan: open`), Trellis installs no rules, and the host firewall
applies. A node upgraded from a release without this firewall stays open
until the firewall is turned on, and the node raises an alert.

### Web UI access from the uplink

`meshctl web wan-access on` and `meshctl web wan-access off` turn
**Web UI from uplink** on and off from the command line. `meshctl web`
shows the current setting.
