# Regulatory modes

Each mesh profile sets one regulatory mode for all nodes of the mesh. The
mode applies to the mesh links and to the client AP of every node. The
operator is responsible for compliance with the regulations of the
country of operation.

## Modes

| Mode | Function |
|---|---|
| **Country: national channel and power limits** | The licence-exempt channels and power limits of one country. The **Country** field gives the two-letter country code. |
| **Unrestricted: hardware limits only** | All channels, widths and power that the hardware supports. This mode requires a frequency authorization. Without one, transmission outside the licence-exempt rules is unlawful in most countries. |

In unrestricted mode, the **Country** code still selects the HaLow
channel plan.

## Where the mode is shown

The active mode is shown in Settings → **System** and in `meshctl status`.

While the mesh is in unrestricted mode, a banner shows it on every page.
**Dismiss** reduces the banner to a "U" marker in the corner, in that
browser. The marker shows the warning on hover or tap. The full banner
returns the next time the mesh enters unrestricted mode.

## Changing the mode

1. Open Settings → **Mesh profile**.
2. In the **Channel and regulatory** panel, set **Regulatory mode** and
   **Country**.
3. Send the change to all nodes. See
   [Changing the whole mesh](mesh-changes.md).

   The review lists the nodes whose regulatory mode changes.
