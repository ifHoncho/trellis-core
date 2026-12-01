# The web UI

Each node serves a web UI over HTTPS. The web UI shows the state of the
node and the mesh, and changes the settings of the node and the mesh
profile. It runs in the browser of a phone or a computer.

## Addresses

| From | Address |
|---|---|
| A client of the node | `https://10.73.0.1` or `https://node.mesh` |
| Anywhere on the mesh | `https://10.73.N.1` or `https://CALLSIGN.mesh`, where `N` is the node ID |
| The uplink network | The uplink address of the node, while **Web UI from uplink** is on. See [Access from outside the mesh](access.md#access-from-outside-the-mesh). |

Settings → Access → **Web UI access** lists the addresses of the node.
On the node, `meshctl web` lists the same addresses.

The addresses work without the DNS server of the node. The `.mesh`
names require it. If a name does not resolve, turn off Private DNS on the phone and
secure DNS in the browser, or use the address.

The certificate of the node is self-signed. On the first connection, the
browser warns about the certificate. Accept it to continue.

## Signing in

**Requirements:**

- A client connected to the node or to another node of the mesh. See
  [Connecting clients](clients.md).
- The admin password of the node.

**Procedure:**

1. Open the address of the node in the browser. On the first
   connection, accept the self-signed certificate.
2. Enter the admin password of the node.
3. Select **Sign in**.

   The **Overview** page opens.

After five wrong passwords from one address, that address must wait
before the next attempt. The wait doubles with each further wrong
password, up to one minute.

A session ends after 12 hours without use, and after 14 days in any
case. A restart of the web UI service also ends all sessions. To end a
session, select **Sign out** in the menu.

A node installed by `trellis-deploy` without an admin password shows
**No admin password set** instead of the sign-in page. To set the
password, run `sudo meshctl web password` on the node.

## Pages

| Page | Content |
|---|---|
| **Overview** | Node state and clock, mesh links, nodes, internet, site link and alerts. |
| **Mesh** | The live topology with link rates. **View** selects all links, one band, the site link or wired links. Select a node to show its path from this node. The page also lists direct links and routes. |
| **Internet** | The local uplink, the gateway in use and all gateways. The site link and its members. |
| **Devices** | The clients on the client AP and the Ethernet ports, and the QR code of the client AP. |
| **Radios** | The radios, their capabilities and the role assignment. |
| **Multicast** | The state of the multicast path, and the causes of any fault. |
| **Voice** | The talk groups on the air, the channels, audio device, PTT and headset of this node, the talk groups of the mesh, and the console. |
| **Alerts** | Faults, warnings and notes, most severe first. |
| **Settings** | Node, Wi-Fi, Internet, Ports, Mesh profile, Channels, Access, System and Appearance. |

On a phone, the pages that are not in the bottom bar are under **More**.

## Making a change

The node validates each change before it applies it.

1. Make the change on the page.
2. Select **Review and save**.

   A change with no effect on service is saved at once. For any other
   change, the review shows the impact on service, for example on a mesh
   link, the client AP or the current session.
3. If the review opens, select **Apply**.

A change of the mesh profile for all nodes uses **Review and send** and
**Send to all nodes** instead. See
[Changing the whole mesh](mesh-changes.md).

The menu marks pages with edits that are not saved or not sent. The
browser warns before such a page is closed.

The web UI refuses a change when the settings changed on the node after
the page loaded them. Such a change can come from another session,
another node or `meshctl`. The page shows the reason, and loads the
current settings.

- Edits to the node settings stay on the page, but cannot be saved.
  Select **Discard and reload**, and make the edits again.
- An edited mesh profile is replaced by the current profile. Make the
  edits again.

Everything in the web UI is also available through the
[HTTP API](api.md). The commands of `meshctl` are in
[Command line (meshctl)](meshctl.md).

## Changing the admin password

1. Open Settings → **Access**.
2. In the **Admin password** panel, enter the **Current password**.
3. Enter the **New password** and **Confirm new password**. The password
   has at least 8 characters.
4. Select **Change password**.

   The node signs out all other sessions.

To set the password without the current password, run
`sudo meshctl web password` on the node.

## Time

Times are shown in the time zone that the browser reports. Settings →
Appearance → **Time zone** selects another zone, or Zulu (UTC). Zulu is
also used when the browser reports no zone. The **Overview** page shows
the node clock in the selected zone, with Zulu and the time source. A
clock that is not synchronized is marked.

## Themes

The theme button in the menu switches between three themes: the dark
theme, the light theme and **Night (red)**. **Night (red)** is dim red on
black, and preserves night vision.

Settings → **Appearance** selects the dark theme and the light theme. The
defaults are **Dusk** and **Day**. Other themes include Nord, Gruvbox,
Dracula, Catppuccin and Solarized.
