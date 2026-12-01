# OS updates

Settings → System → **OS updates** installs updates to the packages of
the operating system with apt. Updates need internet access, through the
uplink of the node or a gateway of the mesh.

## Installing updates

1. Open Settings → **System**.
2. In the **OS updates** panel, select **Check**.

   The node fetches the package lists, and shows the number of pending
   updates.
3. Select **Update now**.

   The node installs the updates.
4. When the panel shows **Reboot: Required**, reboot the node at a
   convenient time.

The setup wizard can start the first OS update 30 seconds after setup.
See **OS updates after setup** in
[Setting a node up from a phone](setup-phone.md).

## What is updated

- Packages are upgraded, and never removed or added.
- Changed configuration files keep the version of the node.
- Held packages are not updated. Images hold the kernel and its headers,
  because the drivers are built for that kernel. `apt-mark showhold`
  lists the held packages.
- The packages of Trellis itself are not updated here. See
  [Upgrading nodes](upgrades.md).
