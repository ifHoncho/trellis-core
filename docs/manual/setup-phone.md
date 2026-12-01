# Setting a node up from a phone

A node with no mesh profile starts in setup mode. In setup mode, the node
runs a setup AP named `trellis-setup-XXXX`, where `XXXX` is the last four
digits of the MAC address of the node. The passphrase of the setup AP is
`trellis-setup`. The node also serves the setup page on its Ethernet
ports.

The setup wizard sets the admin password of the web UI, the mesh profile,
the callsign and the operator account of the node.

## Requirements

- A node in setup mode.
- A phone or laptop with Wi-Fi and a web browser.
- To join an existing mesh, one of these:
  - access to the web UI of a node of that mesh;
  - the mesh profile file of that mesh.

## Procedure

1. Connect the phone or laptop to the Wi-Fi network `trellis-setup-XXXX`
   with the passphrase `trellis-setup`.
2. Open `https://10.73.0.1` in the browser, and accept the self-signed
   certificate of the node.

   The **Node setup** page opens.
3. Enter the web UI admin password in **Admin password** and **Again**.
   The password has at least 8 characters.
4. Select **Continue**.

   The **Mesh** page opens.
5. To join an existing mesh, select **Join a mesh**. Then import the mesh
   profile in one of these ways:
   - On a node of the mesh, open Settings → Mesh profile →
     **Share profile**. On the new node, select **Scan QR code** and scan
     the QR code. Alternatively, enter the profile code in
     **Profile code**.
   - Select **Profile file**, and choose the mesh profile file.
6. To start a new mesh instead, select **Start a new mesh**, and complete
   these fields:
   1. Enter the **Mesh name**. The node generates the mesh secret.
   2. Check the **Band**, **Channel** and **Width** of each link. The page
      proposes one link for each mesh radio of the node. **Add a mesh
      link** adds a link, and **Remove link** removes one.
   3. Select the **Regulatory** mode, and enter the **Country** code. See
      [Regulatory modes](regulatory.md).
7. Select **Continue**.

   The **Callsign** page opens.
8. Enter the **Callsign** of the node. A callsign has lowercase letters,
   digits and hyphens. The callsign is the network name of the client AP,
   and the DNS name of the node, `CALLSIGN.mesh`.
9. Optional: to set the node ID by hand, open **Set node ID** and enter
   the ID. By default, the node chooses its ID.
10. Select **Continue**.

    The **Access** page opens.
11. Set up the [operator account](access.md#the-operator-account)
    `trellis`:
    1. **Password: same as admin** is on by default. To give the operator
       account its own password, turn it off, and enter the password in
       **Password** and **Confirm**.
    2. Optional: add an SSH key. Paste a public key in **Public key** and
       select **Add key**. Alternatively, enter a GitHub user name in
       **GitHub user** and select **Import**. An import requires an
       uplink.
    3. Optional: turn off **Password authentication**. This requires at
       least one SSH key.
12. Under **Uplink access**, set **Web UI from uplink** and **SSH from
    uplink**. Both are on by default. See
    [Access from outside the mesh](access.md#access-from-outside-the-mesh).
13. Select **Continue**.

    The **Ready** page opens. It shows the radio of each mesh link and of
    the client AP, the access settings, and the alerts that need action.
14. Set **OS updates after setup**. It is on by default when the uplink of
    the node is up. See [OS updates](os-updates.md).
15. Record the **Network** and **Passphrase** of the client AP, or keep the
    QR code on the screen.
16. Select **Node setup**.

    The page shows `CALLSIGN provisioned`. The setup AP shuts down, and
    the node joins the mesh.
17. Connect the phone or laptop to the client AP of the node.
18. Open `https://10.73.0.1`, and sign in with the admin password.

The web UI opens on the **Overview** page. To connect other clients, see
[Connecting clients](clients.md).

## A node without an admin password

A node installed by `trellis-deploy` without an admin password shows
**No admin password set** instead of the sign-in page. To set the
password, run `sudo meshctl web password` on the node.
