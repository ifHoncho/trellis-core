# Installing from an image

A release includes disk images for some boards. An image is the board's
operating system with Trellis installed and the radio drivers built for
its kernel. A node written from an image needs no further installation.

## Image files

A release publishes each image as three files:

| File | Content |
|---|---|
| `trellis-X.Y.Z-BOARD.img.xz` | The image, compressed with xz |
| `trellis-X.Y.Z-BOARD.img.xz.sha256` | The SHA-256 checksum of the image |
| `trellis-X.Y.Z-BOARD.manifest.txt` | The board the image is built for (first line), and its packages with their versions |

## Images

| Image (`BOARD`) | Board | Storage | Radios and GPS |
|---|---|---|---|
| `cm4-reference` | Raspberry Pi Compute Module 4 (CM4) | microSD card (CM4 Lite) or eMMC, 4 GB or more | MediaTek MT7915 or MT7916 (PCIe, M.2)<br>Seeed Wio-WM6108 HaLow in a WM1302 Pi HAT (SPI)<br>GPS receiver on the primary UART |

The `cm4-reference` image turns Bluetooth and the serial console off. Its
GPS receiver uses the primary UART.

Every image differs from a standard installation of its operating system:

- SSH is on. Each node generates its own SSH host keys at first boot.
- The kernel packages are held. The command `apt-mark showhold` lists
  them.
- The image has no login account. The setup wizard creates the
  [operator account](access.md#the-operator-account).

## Writing an image

**Requirements:**

- A board from the table above.
- Storage of the type and size that the table gives.
- A computer with an image writer, and a card reader for a microSD card.
- A phone or laptop with Wi-Fi, for setup.

**Procedure:**

1. From the newest
   [release](https://github.com/ifHoncho/trellis-core/releases), download
   the board's `trellis-X.Y.Z-BOARD.img.xz` and
   `trellis-X.Y.Z-BOARD.img.xz.sha256` into one directory.
2. In that directory, verify the image:

   ```sh
   sha256sum -c trellis-X.Y.Z-BOARD.img.xz.sha256        # Linux
   shasum -a 256 -c trellis-X.Y.Z-BOARD.img.xz.sha256    # macOS
   ```

   The command prints `trellis-X.Y.Z-BOARD.img.xz: OK`. On Windows, run
   `Get-FileHash trellis-X.Y.Z-BOARD.img.xz` in PowerShell and compare the
   hash with the first field of the `.sha256` file. Letter case does not
   matter. If the check fails, download the image again.
3. For a board that boots from eMMC, connect the eMMC to the computer as a
   USB mass storage device, as the board's maker documents. For a
   Raspberry Pi Compute Module, the procedure uses `rpiboot`:
   [Flash an image to a Compute Module](https://www.raspberrypi.com/documentation/computers/compute-module.html#flash-compute-module-emmc).
4. Write the image to the microSD card or the eMMC with an image writer,
   for example Raspberry Pi Imager (**Use custom**) or, on Linux,
   Impression. If the image writer does not read `.xz` files, decompress
   the image first with `xz -dk trellis-X.Y.Z-BOARD.img.xz`.
5. Do not apply the image writer's OS customisation (hostname, user
   account, Wi-Fi, SSH keys). The setup wizard sets the node's callsign,
   operator account and SSH keys.
6. Install the storage in the node:
   - For a microSD card, insert the card in the board.
   - For eMMC, disconnect the USB cable from the board, and set the board
     to boot from eMMC.
7. Power the node on.

   The node has no mesh profile and starts in setup mode. Its setup AP,
   `trellis-setup-XXXX`, appears. `XXXX` is the last four digits of the
   MAC address of the node.
8. Set up the node from a phone or laptop. The procedure is in
   [Setting a node up from a phone](setup-phone.md).

To set a node up from files on the card instead of from a phone, see
[Setting up a card](#setting-up-a-card).

## Setting up a card

A card written with a Trellis image can also hold the configuration of
its node. The command `trellis-deploy --card` writes the configuration
files to the card. Run it on the computer that wrote the card, while the
boot partition of the card is mounted.

```sh
trellis-deploy --card /media/$USER/bootfs --profile mesh.yaml --callsign kit-07 \
  --ssh-key ~/.ssh/id_ed25519.pub --halow
```

| Option | Function |
|---|---|
| `--card DIR` | The mounted boot partition of the card. It holds `config.txt`. |
| `--profile FILE` | The mesh profile. Without it, the node starts in setup mode. |
| `--callsign NAME` | The callsign of the node. Required. |
| `--ssh-key FILE` | A file of public keys for the operator account. |
| `--github USER` | Adds the public keys of a GitHub user to the operator account. |
| `--no-web-uplink` | Turns off web UI access from the uplink network. |
| `--no-ssh-uplink` | Turns off SSH access from the uplink network. |
| `--halow` | Adds Morse Micro's firmware and BCF for a Wio-WM6108 HaLow module. The files are fetched at the pinned commit and checked. This is the default when the `config.txt` of the card enables the WM6108 overlay. |
| `--no-halow` | Adds no Morse Micro files, even for a HaLow board. |

The command asks for one password. It becomes the web UI admin password
and the password of the operator account.

The files go in the `trellis/` directory of the card. At first boot, the
node installs the files. It then overwrites them with zeros and deletes
them from the card. The node records the result in
`trellis/firstboot.txt`. A file that fails its check stays on the card,
and `trellis/firstboot.txt` gives the reason.

Until first boot, the card holds the mesh secret. Keep the card under
the same control as the mesh profile file.
