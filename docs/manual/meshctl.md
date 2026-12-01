# Command line (meshctl)

`meshctl` runs on the node. The operator account and root can use it.
Commands marked **Root** require `sudo`. Options shown as `--json` print
the same information as JSON.

## Status and diagnostics

| Command | Function | Root |
|---|---|---|
| `meshctl status [--json] [--watch]` | Shows the state of the node: mesh links and neighbours, routes, client network, client AP, internet, site link and alerts. `--watch` refreshes every 2 seconds. | |
| `meshctl radios [--json]` | Lists the radios, their capabilities and the role of each. | |
| `meshctl clients [--json]` | Lists the clients on this node: AP clients and DHCP leases. | |
| `meshctl doctor [--json] [--node PATH] [--profile PATH]` | Checks the kernel, batman-adv, radios, helper programs and configuration. Include its output in a bug report. | For the mesh profile check |
| `meshctl survey [--start]` | Shows the last mesh-wide channel survey. `--start` runs a new survey. Each radio leaves its channel briefly. | |
| `meshctl version` | Prints the version. | |

## Mesh profile

| Command | Function | Root |
|---|---|---|
| `meshctl profile new --name NAME [--band 5g] [--channel 149] [--country US] [--mode country\|unrestricted] [-o FILE [--force]]` | Creates a mesh profile with a new mesh secret. Prints it, or writes it to FILE readable by its owner only. | |
| `meshctl profile show [FILE]` | Prints the mesh profile of this node, to copy to other nodes. | For the profile of this node |
| `meshctl profile share` | Shows the mesh profile of this node as a profile code and a QR code, for the setup wizard of a new node. | |
| `meshctl profile band 2g\|5g\|6g [--channel N] [--width MHz] [FILE]` | Changes the band of a profile file (default `mesh-profile.yaml`). | |
| `meshctl profile same FILE1 FILE2` | Compares two profiles. Exits 0 if they are equivalent. Otherwise, names the settings that differ. | |
| `meshctl profile install [FILE\|-]` | Validates a profile, installs it on this node and applies it. Other nodes are not changed. | Yes |
| `meshctl profile push [--in S] [--yes] [--replace] FILE` | Sends a profile to every node. All nodes switch to it in S seconds (default 60). Without `--yes`, shows the plan only. See [Changing the whole mesh](mesh-changes.md). | |
| `meshctl profile edit [--in S] [--yes] [--replace]` | Opens the current mesh profile in `$EDITOR`, then sends it to every node as `profile push` does. | |

## Node

| Command | Function | Root |
|---|---|---|
| `meshctl node new --callsign NAME [--id N] [-o FILE [--force]]` | Creates a node configuration file. | |
| `meshctl config validate [node.yaml] [profile.yaml]` | Validates configuration files without applying them. See [Configuration files](config-files.md). | To read the mesh profile |
| `meshctl reload` | Makes the Trellis service (`trellis-meshd`) read its configuration files again. An invalid file is rejected and the running configuration is kept. | |
| `meshctl reconcile` | Makes the Trellis service apply the configuration of the node again. | |
| `meshctl prepare [--no-doctor]` | Completes an installation by hand. Builds and loads the pinned batman-adv module, and the MT7915/MT7916 driver where the kernel lacks it. Sets the radio driver options and the regulatory rules. Reports whether a reboot is required. See [Installing one node by hand](install-manual.md). | Yes |

## Client AP and web UI

| Command | Function | Root |
|---|---|---|
| `meshctl ap [--json]` | Shows the network name and passphrase of the client AP, and the QR code that a client joins with. | |
| `meshctl web` | Shows the addresses of the web UI, and whether an admin password is set. | |
| `meshctl web password [--stdin\|--clear]` | Sets or removes the admin password of the web UI. | Yes |
| `meshctl web wan-access on\|off` | Serves the web UI on the uplink network of the node, or stops it. | |

## Voice and site link

| Command | Function | Root |
|---|---|---|
| `meshctl voice [--json]` | Shows the talk groups, the current talkers and the channels of this node. See [Push-to-talk voice](voice.md). | |
| `meshctl site [--json]` | Shows the site link key of this node and its tunnels to other sites. See [Linking sites over the internet](site-link.md). | |
| `meshctl site --new-key [--force]` | Gives this node a new site link key. | |

## Upgrades and trials

| Command | Function | Root |
|---|---|---|
| `meshctl upgrade FILE.deb` | Installs a release. The node goes back to the previous release if it is not healthy afterwards. See [Upgrading one node](upgrades.md#upgrading-one-node). | Yes |
| `meshctl upgrade --check FILE.deb` | Checks the signature, architecture and version of a package, and installs nothing. | |
| `meshctl upgrade --status` | Shows the upgrade in progress and the result of the last one. | Yes |
| `meshctl upgrade --rollback [--restore-config]` | Returns to the release before the last upgrade. `--restore-config` also restores the configuration from before the upgrade. | Yes |
| `meshctl upgrade --resume` | Completes or undoes an interrupted upgrade. | Yes |
| `meshctl upgrade --mesh [--yes] [--follow] FILE.deb...` | Upgrades every node of the mesh from this node, one at a time. Without `--yes`, shows the plan only. Without files, shows the mesh-wide upgrade in progress. `meshctl upgrade --mesh --cancel` stops a mesh-wide upgrade started on this node. See [Upgrading the whole mesh from one node](upgrades.md#upgrading-the-whole-mesh-from-one-node). | |
| `meshctl trial` | Lists the driver, firmware and board files on trial, and the last trial of each. | |
| `meshctl trial begin NAME --file PLACE=NEWFILE [--module MOD] [--reboot]` | Installs new files on trial. See [Trying a new driver, firmware or board file](trials.md). | Yes |
| `meshctl trial confirm\|revert\|rearm NAME` | Confirms a trial now, restores the previous files, or allows files that were reverted to be tried again. | Yes |
