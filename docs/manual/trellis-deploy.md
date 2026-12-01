# trellis-deploy

`trellis-deploy` installs Trellis on the nodes listed in a nodes file, or
upgrades them, from a computer over SSH. The procedure for a first
installation is in [Installing with trellis-deploy](install-deploy.md).

## The nodes file

The nodes file lists one node per line. Each line starts with the login
user and the address of the node, in the form that `ssh` takes. Settings
for the node can follow on the same line. A `#` starts a comment.

```
pi@192.0.2.11
pi@192.0.2.12  callsign=alpha-2 id=12
pi@192.0.2.13  port=2222
pi@192.0.2.14  mesh=10.73.14.1
```

| Setting | Function |
|---|---|
| `callsign=NAME` | The callsign of the node. The default is the hostname of the node. |
| `id=N` | The node ID, from 1 to 254. By default, the node chooses its own ID. |
| `port=N` | The SSH port of the node, when it is not 22. The same port is used on the mesh address of the node. |
| `mesh=ADDRESS` | The mesh address of the node, as `meshctl status` lists it. |

`callsign` and `id` apply only to nodes that the run installs. Each
callsign and each node ID must be unique in the file.

When a node does not answer on its LAN address, `trellis-deploy` reaches
it on its mesh address, through the first listed node that answers. Give
`mesh=` for each node that is not wired to the LAN.

## What a run does

A run has five stages.

1. **Release check.** `trellis-deploy` downloads the newest release, or
   the release that `--release` names. With `--from`, it uses the release
   files in a directory instead. It verifies the checksums, and verifies
   the signature of each package against the release keys built into
   `trellis-deploy`. Any failure stops the run.
2. **Plan.** `trellis-deploy` connects to each node and plans one action
   for it: install, upgrade, no change (`up to date`), or skip. A skipped
   node is listed with the reason: no response, not a Debian-family
   system, no package for its architecture, or a newer version installed.
   The plan also lists the nodes where `sudo` needs a password. The run
   then asks once for confirmation. With `--yes`, the run does not ask.
   With `--dry-run`, the run stops after the plan.
3. **New nodes.** New nodes are installed in parallel, four at a time by
   default (`--jobs`). On each new node, the run installs the packages,
   runs `meshctl prepare`, installs the mesh profile from `--profile`, and
   sets the callsign and node ID. A node that already has a mesh profile
   keeps it. The run then reboots the node, waits for Trellis to start,
   and sets the web UI admin password. The run asks for that password once
   for all new nodes.
4. **Upgrades.** Nodes that run an older release are upgraded one at a
   time with `meshctl upgrade`. Nodes reached over the mesh are upgraded
   first. Each node tests itself after the upgrade, and goes back to its
   previous release if it is not healthy. The first node that goes back
   stops the run, unless `--keep-going` is given. When a connection drops
   during a mesh restart, the run connects again and reads the result.
5. **Summary.** The run prints the result for each node, the findings of
   `meshctl doctor`, and the client AP network name and passphrase of
   each new node. The full output for each node is in
   `trellis-deploy-logs/TIME/`. Passwords and the mesh secret are never
   written to the logs.

## Options

| Option | Function |
|---|---|
| `--setup` | Installs an SSH public key on each node that `trellis-deploy` cannot log in to yet, and stops. `ssh-copy-id` asks for the login password of each node. Where `ssh-copy-id` is not available, as on Windows, `trellis-deploy` sends the key over `ssh`. |
| `--ssh-key FILE.pub` | With `--setup`: the public key to install. The default is the key that `ssh-copy-id` chooses. Without `ssh-copy-id`, the default is `id_ed25519.pub`, `id_ecdsa.pub` or `id_rsa.pub`. With `--card`: a file of public keys for the operator account. |
| `--sudo-nopasswd` | With `--setup`: also lets the login user run `sudo` without a password. See [Passwords and sudo](install-deploy.md#passwords-and-sudo). |
| `--new-mesh NAME` | Creates the mesh profile of a new mesh, with a new secret, and stops. |
| `--country CC` | With `--new-mesh`: the two-letter country code whose regulatory rules the mesh follows. Required. |
| `--band 2g\|5g` | With `--new-mesh`: the band of the mesh link. The default is `2g`. |
| `--out FILE` | With `--new-mesh`: the profile file to write. The default is `mesh.yaml`. An existing file is never overwritten. |
| `--profile FILE` | The mesh profile for nodes that have none. |
| `--release X.Y.Z` | The release to deploy. The default is the newest published release. |
| `--from DIR` | Deploys the release files in DIR instead of downloading them. |
| `--repo OWNER/NAME` | The GitHub repository that releases are downloaded from. The default is `ifHoncho/trellis-core`. |
| `--dry-run` | Verifies the release and shows the plan. Nothing is changed. |
| `--yes` | Goes ahead without asking for confirmation. |
| `--web-password` | Asks for the web UI admin password even with `--yes`. |
| `--no-web-password` | Does not ask for a web UI admin password. |
| `--jobs N` | The number of new nodes installed at once. The default is 4. |
| `--no-reboot` | Does not reboot new nodes. Trellis starts at their next boot. The admin password is not set: set it on each node with `sudo meshctl web password`. |
| `--keep-going` | Continues with the other upgrades after a node goes back to its previous release. |
| `--force` | Reinstalls nodes that already run the release. |
| `--ssh-option Name=value` | Adds an option to every `ssh` connection, for example `IdentityFile=~/.ssh/other`. The option can be repeated. These options override the defaults of `trellis-deploy`. |
| `--logs DIR` | The directory for the logs. The default is `trellis-deploy-logs/TIME`. |
| `--card DIR` | Writes setup files onto a card written with a Trellis image. The options for a card are in [Setting up a card](install-image.md#setting-up-a-card). |
| `--version` | Prints the version. |
| `--trust`, `--node-key`, `--any-version`, `--no-health-check` | Options for development builds. See [building.md](../dev/building.md). |

On Windows, the command shell replaces `%NAME%` in an `--ssh-option`
value when `NAME` is an environment variable. This applies to nodes that
are reached through another node.

`trellis-deploy` accepts the SSH host key of a node on first contact, and
refuses a host key that has changed (`StrictHostKeyChecking=accept-new`).
To accept only host keys that are already in `known_hosts`, give
`--ssh-option StrictHostKeyChecking=yes`.

A node that already has a mesh profile keeps it. The run warns when that
profile differs from the `--profile` file.
