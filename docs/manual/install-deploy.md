# Installing with trellis-deploy

`trellis-deploy` installs Trellis on a list of nodes from one computer,
over SSH. It also creates the mesh profile and sets up each node. For a
board with a Trellis image, install from the image instead. See
[Installing from an image](install-image.md).

## Requirements

- Two or more nodes with Debian, Ubuntu or Raspberry Pi OS. Each node
  needs a Wi-Fi radio that supports mesh mode. See
  [Supported hardware](hardware.md).
- A wired LAN connection for each node. Trellis takes over the Wi-Fi
  radios of the node.
- SSH access to each node, as a user with `sudo`.
- A Linux, macOS or Windows computer on the same LAN. On Windows,
  `trellis-deploy` uses the OpenSSH client of Windows 10 and 11.

## Procedure

1. From the newest
   [release](https://github.com/ifHoncho/trellis-core/releases), download
   the `trellis-deploy` build for the computer:

   | Computer | Build |
   |---|---|
   | Linux on x86-64 | `linux_amd64` |
   | Linux on ARM | `linux_arm64` |
   | Mac with Apple silicon | `darwin_arm64` |
   | Mac with an Intel processor | `darwin_amd64` |
   | Windows on x86-64 | `windows_amd64.exe` |
   | Windows on ARM | `windows_arm64.exe` |

2. Rename the file, and make it executable:

   ```sh
   mv trellis-deploy_* trellis-deploy && chmod +x trellis-deploy
   ```

   On macOS, if the file was downloaded with a browser, also run
   `xattr -d com.apple.quarantine trellis-deploy`. On Windows, rename the
   file `trellis-deploy.exe`, and run the next steps in PowerShell or a
   command prompt.
3. Create the nodes file `nodes.txt`, with one node per line as
   `user@address`:

   ```
   pi@192.0.2.11  callsign=alpha-1
   pi@192.0.2.12  callsign=alpha-2
   pi@192.0.2.13
   ```

   `callsign` is optional. The default is the hostname of the node. The
   other settings of the nodes file are in
   [The nodes file](trellis-deploy.md#the-nodes-file).
4. Install the SSH key of the computer on the nodes:

   ```sh
   ./trellis-deploy --setup nodes.txt
   ```

   The command installs the key on each node that it cannot log in to
   yet. Where `ssh-copy-id` is available, the command uses it, and asks
   for the password of each node. To create a key first, run
   `ssh-keygen -t ed25519`.

   `sudo` is not changed. Each run asks for the sudo password where a node
   needs one. To make `sudo` work without a password, read
   [Passwords and sudo](#passwords-and-sudo) first.
5. Create the mesh profile:

   ```sh
   ./trellis-deploy --new-mesh mesh-alpha --country US
   ```

   The command writes `mesh.yaml`, readable by its owner only. The file
   holds the name of the mesh, a new mesh secret, the regulatory mode
   `country` and the country code. The mesh link is on 2.4 GHz. For
   5 GHz, add `--band 5g`. More links and bands can be added from the web
   UI after the installation.

   `mesh.yaml` holds the mesh secret. Keep the file private, and keep it to
   add nodes later.
6. Optional: show the plan without changing anything:

   ```sh
   ./trellis-deploy --dry-run --profile mesh.yaml nodes.txt
   ```

7. Deploy:

   ```sh
   ./trellis-deploy --profile mesh.yaml nodes.txt
   ```

   The run verifies the release, with its checksums and package
   signatures. It then checks each node, shows the plan, and asks for
   confirmation. It asks for the sudo password, if a node needs one. It
   also asks for a web UI admin password for the new nodes.

   The run installs the new nodes a few at a time, and reboots them. It
   waits for each node to start. The summary lists the result for each
   node, the findings of `meshctl doctor`, and the client AP network name
   and passphrase of each new node.
8. Connect a phone or laptop to the client AP of any node, with the
   network name and passphrase from the summary.
9. Open `https://10.73.0.1`, and accept the self-signed certificate of the
   node.
10. Sign in with the admin password.

    The **Mesh** page shows every node and link.

The firewall of a new node is on. From the LAN, the node accepts only SSH
and ping, and the web UI does not answer there. To open ports or to serve
the web UI on the LAN, see
[Access from outside the mesh](access.md#access-from-outside-the-mesh).

Runs take longer on Windows than on Linux and macOS, because the OpenSSH
client of Windows cannot share one connection between commands.

## Adding nodes

1. Add the new nodes to `nodes.txt`.
2. Run step 7 again.

Nodes that already run the release are not changed. A node that already
has a mesh profile keeps it.

## Passwords and sudo

`trellis-deploy` logs in with an SSH key, and runs commands as root
through `sudo`. Where `sudo` needs a password, the run asks for it once,
and tries it on every node that needs one. Where the password fails, the
run asks again for that node by name. Enter on an empty prompt skips the
node. Passwords are kept in memory for the run only.

`trellis-deploy --setup --sudo-nopasswd` installs
`/etc/sudoers.d/trellis-deploy` on each node. This file lets the login
user run `sudo` without a password.

**Security impact:** any login as that user then has root access without
further authentication. The SSH key, and the computer that holds it, are
the only protection.

The options, in order of preference:

1. Keep the password prompt. This is the default. It adds a few seconds to
   each run.
2. Use the rule, and protect the SSH key with a passphrase. Unlock the key
   in `ssh-agent` for the session.
3. Use the rule only on nodes under physical control. Remove it afterwards
   with `sudo rm /etc/sudoers.d/trellis-deploy`.

A rule limited to fewer commands gives no more protection, because
package installation runs as root whatever command the rule names.

## When a run fails

| Message | Action |
|---|---|
| `Permission denied` | The key is not on that node. Run step 4 again. |
| `unreachable`, timeout | Check the address. `ssh user@address` must work. |
| `the sudo password did not work` | The password is wrong, or the user is not in the `sudo` group. |
| `no ... package in this release` | The architecture of the node is not supported. Packages are built for arm64, armhf and amd64. |
| `doctor:` in the summary | Run `sudo meshctl doctor` on that node for the details and the corrective actions. |
| Any other message | Read the log of the node in `trellis-deploy-logs/`. |

The stages of a run and all options are in
[trellis-deploy](trellis-deploy.md). To upgrade the nodes later, see
[Upgrading nodes](upgrades.md).
