# Installing one node by hand

This chapter describes how to install the Trellis packages on one node
that runs Debian, Ubuntu or Raspberry Pi OS. To install several nodes from
one computer, see [Installing with trellis-deploy](install-deploy.md).

## Requirements

- A computer and radios as [Supported hardware](hardware.md) describes,
  with Debian, Ubuntu or Raspberry Pi OS.
- Two packages from a
  [release](https://github.com/ifHoncho/trellis-core/releases):
  - `trellis`, for the architecture of the node: `arm64` for most current
    boards with a 64-bit OS, `armhf` for a 32-bit OS, or `amd64` for a PC;
  - `trellis-batman-adv-dkms`.

## Procedure

1. Copy the two packages to the node.
2. Install the packages:

   ```sh
   sudo apt install ./trellis_*_arm64.deb ./trellis-batman-adv-dkms_*_all.deb
   ```

   `apt` also installs the dependencies: wpa_supplicant, hostapd,
   dnsmasq, nftables and chrony.
3. Complete the installation:

   ```sh
   sudo meshctl prepare
   ```

   `meshctl prepare` does these steps, and skips each step that is
   already done:
   - It builds and loads the pinned batman-adv release. DKMS rebuilds the
     module after each kernel update. The build requires the kernel
     headers. `meshctl prepare` fetches them where they are available.
   - It builds the MediaTek MT7915/MT7916 driver on kernels that lack it,
     such as the Raspberry Pi OS kernel. It also builds the driver on
     kernels older than Linux 6.14, whose driver does not support the
     5/6 GHz radio of the MT7916.
   - It sets the driver options that some radios require for an
     encrypted mesh.
   - It hands the regulatory rules of the kernel to Trellis.

   The command ends with the checks of `meshctl doctor`, and reports
   whether a reboot is required.
4. Reboot the node:

   ```sh
   sudo reboot
   ```

   A node without a mesh profile starts in setup mode.
5. Set up the node from a phone. See
   [Setting a node up from a phone](setup-phone.md).

## Configuration and removal

Installation, upgrade and removal never change the configuration, the
mesh profile or the identity of the node, in `/etc/trellis` and
`/var/lib/trellis`. Only `sudo apt purge trellis` deletes them.

## Building the packages

To build the packages from source, run `make deb` in the source tree. The
packages are written to `dist/deb/`. See
[building.md](../dev/building.md).
