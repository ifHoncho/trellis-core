# Upgrading nodes

A node upgrades to a new release of Trellis in one of three ways.

| Situation | Method | Section |
|---|---|---|
| A computer with SSH access to the nodes, and the nodes file of the installation | `trellis-deploy` upgrades every node in its nodes file. | [Upgrading with trellis-deploy](#upgrading-with-trellis-deploy) |
| The web UI of one node, for example in the field | One node sends the release through the mesh, and every node upgrades in turn. | [Upgrading the whole mesh from one node](#upgrading-the-whole-mesh-from-one-node) |
| One node only | The node upgrades from its web UI or with `meshctl upgrade`. | [Upgrading one node](#upgrading-one-node) |

In each case, the node tests itself after the upgrade, and goes back to
its previous release if it is not healthy.

Run the same release on all nodes. Different releases on one mesh raise
an alert. The alert is a warning when nodes are a release series apart:
a different first number, or, below 1.0, different first two numbers.
Such nodes can fail to follow each other's mesh changes.

## Upgrading with trellis-deploy

1. Download the newest `trellis-deploy`. See
   [Installing with trellis-deploy](install-deploy.md).
2. Run `trellis-deploy` with the nodes file:

   ```sh
   ./trellis-deploy --profile mesh.yaml nodes.txt
   ```

   The run upgrades the nodes one at a time. Nodes reached over the mesh
   are upgraded first. The first node that goes back to its previous
   release stops the run, unless `--keep-going` is given.

The stages of a run are in [trellis-deploy](trellis-deploy.md).

## Upgrading the whole mesh from one node

A node can distribute a release through the mesh. Every eligible node
upgrades in turn, one at a time. The farthest nodes go first, and the
sending node goes last.

**Requirements:**

- The `trellis` package for each architecture in the mesh.
- The web UI of one node of the mesh, or a shell on it.

**Procedure:**

1. Open Settings → **System**.
2. In the **Mesh upgrade** panel, select **Choose release files**, and
   choose the package for each architecture.

   The panel shows the plan: the order of the nodes, and the nodes that
   are skipped with the reason. A node is skipped when there is no
   package for its architecture, when Trellis was not installed from the
   package, or when its release is too old.
3. Select **Upgrade N nodes to X.Y.Z**.

   The panel shows the progress of each node. The **Overview** page also
   shows the upgrade while it runs.

From the command line, on the sending node:

```sh
meshctl upgrade --mesh trellis_0.4.0_arm64.deb trellis_0.4.0_armhf.deb
meshctl upgrade --mesh --yes --follow trellis_0.4.0_arm64.deb trellis_0.4.0_armhf.deb
```

The first command shows the plan only. The second command starts the
upgrade and follows its progress. `meshctl upgrade --mesh` without files
shows the progress, and `meshctl status` shows a summary line.

### How a mesh upgrade runs

- Each node fetches its package from the sending node over the mesh, and
  verifies the signature with its own release keys. It then waits for its
  turn.
- On its turn, each node upgrades as `meshctl upgrade` does, with the
  health check, and goes back to the previous release on failure.
- The first node that goes back halts the upgrade. A node that makes no
  progress on its turn for 15 minutes also halts it. The remaining nodes
  keep their release.
- A halted upgrade ends when the outstanding nodes have been silent for
  15 minutes. A node that returns later halts instead of upgrading.
- The sending node can go offline or restart, and the other nodes
  continue. A node that was out of range when the release was sent
  fetches it from another node.

### Cancelling a mesh upgrade

On the sending node, select **Cancel the upgrade**, or run
`meshctl upgrade --mesh --cancel`. Nodes that have not started stop.

## Upgrading one node

**Requirements:**

- The `trellis` package for the architecture of the node, from a
  [release](https://github.com/ifHoncho/trellis-core/releases).
- The web UI of the node, or a shell on it.

**Procedure:**

1. Open Settings → **System**.
2. In the **Software** panel, select **Choose a release file**, and
   choose the package.

   The panel shows the current and the new version, the architecture and
   the key that signed the package.
3. Select **Upgrade to X.Y.Z**.

   The web UI is unavailable for about one minute.

From the command line, run on the node:

```sh
sudo meshctl upgrade trellis_0.4.0_arm64.deb
```

`meshctl upgrade --check FILE.deb` verifies a package and installs
nothing.

### How an upgrade runs

- The package must be signed with a trusted release key. The trusted
  keys are the keys built into the running version, and the keys in
  `/etc/trellis/release-keys/NAME.pub`.
- Before it installs the package, the node records its health baseline.
  It keeps the running version, the configuration, the mesh profile and
  the identity of the node.
- After the installation, the node tests itself for up to 3 minutes:
  - the Trellis service (`trellis-meshd`) runs the new version;
  - there are no new failures;
  - a mesh peer is restored, if the node had one;
  - the web UI responds.

  If the test fails, the node goes back to the previous version and
  configuration, and reports the reason.
- The upgrade does not depend on the session that started it, and
  continues if the session drops. After a power loss during an upgrade,
  the node completes the upgrade or goes back at its next start.
- `sudo meshctl upgrade --status` and `meshctl doctor` report an
  unfinished upgrade. To complete it, run
  `sudo systemctl start trellis-upgrade-resume`.

## Going back to the previous release

The **Software** panel and `sudo meshctl upgrade --status` show the
result of the last upgrade. To return to the previous version, use one
of these methods:

- In the **Software** panel, select **Go back to X.Y.Z**.
- Run `sudo meshctl upgrade --rollback`. With `--restore-config`, the
  command also restores the configuration from before the upgrade.
