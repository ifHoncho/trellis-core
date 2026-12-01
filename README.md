# Meridian Trellis

**An open-source tactical mesh radio system.** Each body-worn node gives
its user and team a self-forming, encrypted IP network, with ATAK support,
shared internet and a web UI that runs on a phone.

![The node's overview page: the mesh map, nodes, internet, devices and radios](docs/images/overview.png)

## What it does

- **Forms by itself.** Power nodes on and they find each other, encrypt
  every link, and route across as many hops as it takes. No base station,
  no planning, no single point of failure.
- **Uses every radio a node has.** 2.4 GHz, 5 GHz, 6 GHz and Wi-Fi HaLow
  links run at the same time; traffic takes the fastest path to each node,
  and nodes with different radios still mesh with each other.
- **One network for everyone.** Phones and laptops join their own node's
  Wi-Fi (or plug in) and reach every other client on the mesh by address or
  by name. A client keeps its address when it moves to another node.
- **Built for ATAK.** Multicast situational awareness works across the mesh
  out of the box, and goes only to the nodes that have listeners, so it
  keeps airtime free as the team grows.
- **Shares the internet.** Any node with an uplink (a wired line, an LTE or
  satellite router) shares it with the whole mesh, automatically. When it fails, traffic
  moves to the next-best uplink within seconds.
- **Run from a browser.** Set a node up by scanning a QR code with a
  phone, then watch the mesh live, see link speeds and routes, share the
  Wi-Fi code and change settings. Every change says what it will interrupt
  before it is applied.
- **Your spectrum, your call.** Country rules by default, or unrestricted
  operation for operators who hold their own frequency authorization.

| | |
|---|---|
| ![A live map of the mesh with link speeds](docs/images/mesh.png) | ![The Wi-Fi join code on a phone](docs/images/phone-devices.png) |

## How it works

Nodes link with 802.11s and SAE, and route with batman-adv, so the whole
mesh is one flat IPv4 network: multicast, name lookup and client-to-client
traffic work across it with no gateway in the way. Every node answers as
the same gateway address for its own clients and forwards internet traffic
to whichever node has the best healthy uplink. A single Go daemon owns the
node's whole network state and keeps it in line with one declarative
configuration. More in [docs/architecture.md](docs/architecture.md).

Trellis targets meshes of 1 to 50 nodes on Debian-family Linux and runs on
common single-board computers with standard Wi-Fi adapters
([Supported hardware](docs/manual/hardware.md)).

## Get started

- [What Trellis is](docs/manual/overview.md): the nodes, the clients, the
  mesh and the client network.
- [Installing from an image](docs/manual/install-image.md): a release's
  disk image for a supported board, written to a microSD card or eMMC.
- [Installing with trellis-deploy](docs/manual/install-deploy.md): install
  Trellis on a set of nodes from one computer, and join the mesh with a
  phone.
- [Supported hardware](docs/manual/hardware.md): boards, radios, and how
  to test an adapter.
- [ATAK on a Trellis mesh](docs/manual/atak.md): settings for phones on
  the mesh.

The other chapters of the manual are listed under
[Documentation](#documentation).

For developers:

```sh
make            # bin/trellis (meshd, meshctl and webd in one binary)
make test       # unit tests
make ui-dev     # the web UI on http://127.0.0.1:8480 against demo data
make lab        # a 3-node mesh in network namespaces (needs batman-adv loaded)
make cross      # dist/ binaries for arm64, armv7 and amd64
make deb        # dist/deb/ packages for Debian, Ubuntu and Raspberry Pi OS
```

## Documentation

The manual is published as a site at
<https://ifhoncho.github.io/trellis-core/>. The same chapters are in
`docs/manual/`.

| Document | Content |
|---|---|
| Manual: introduction | [What Trellis is](docs/manual/overview.md), [Supported hardware](docs/manual/hardware.md) |
| Manual: installation | [Installing from an image](docs/manual/install-image.md), [Setting a node up from a phone](docs/manual/setup-phone.md), [Installing with trellis-deploy](docs/manual/install-deploy.md), [Installing one node by hand](docs/manual/install-manual.md) |
| Manual: operation | [Connecting clients](docs/manual/clients.md), [The web UI](docs/manual/web-ui.md), [Radios and mesh links](docs/manual/radios.md), [Sharing an uplink](docs/manual/uplink.md), [Push-to-talk voice](docs/manual/voice.md), [ATAK on a Trellis mesh](docs/manual/atak.md), [Linking sites over the internet](docs/manual/site-link.md) |
| Manual: configuration | [Changing the whole mesh](docs/manual/mesh-changes.md), [Access and the operator account](docs/manual/access.md), [Regulatory modes](docs/manual/regulatory.md) |
| Manual: maintenance | [Upgrading nodes](docs/manual/upgrades.md), [OS updates](docs/manual/os-updates.md), [Trying a new driver, firmware or board file](docs/manual/trials.md), [When something is wrong](docs/manual/troubleshooting.md) |
| Manual: reference | [Command line (meshctl)](docs/manual/meshctl.md), [Configuration files](docs/manual/config-files.md), [trellis-deploy](docs/manual/trellis-deploy.md), [HTTP API](docs/manual/api.md), [Security](docs/manual/security.md) |
| [docs/architecture.md](docs/architecture.md) | Requirements, design, and the reasoning behind each decision |
| [docs/api.md](docs/api.md) | The HTTP/JSON API behind the web UI and `meshctl` |
| [docs/security.md](docs/security.md) | What Trellis protects, from whom, and what it does not protect yet |
| [docs/roadmap.md](docs/roadmap.md) | What is done and what comes next |
| [CHANGELOG.md](CHANGELOG.md) | What changed in each release |
| [docs/dev/](docs/dev/layout.md) | Code layout, building, testing |

## Status

Working on real hardware and in a 50-node lab: the mesh, the client
network, gateways and failover, multicast, the web UI, multiple links per
node, both regulatory modes, packages with upgrades that go back by
themselves when a node is not healthy afterwards, deploying to a set
of nodes from one machine, upgrading a whole mesh from one node, and
disk images for supported boards (the first is for the Raspberry Pi
CM4). Push-to-talk voice and linking sites over the internet are
previews in 0.3.0, tested in the lab. Wi-Fi HaLow is in progress; field
testing is next.
The current release is **0.3.0, an alpha**
([changes](CHANGELOG.md)). See the
[roadmap](docs/roadmap.md).

## Licence

Copyright (C) 2026 Eunoia IT Solutions LLC.

Trellis is free software under the [GNU GPL v3.0 only](LICENSE). A commercial
licence is also available for products that cannot meet the GPL's terms; see
[LICENSING.md](LICENSING.md). "Meridian" and "Trellis" are trademarks and
are not covered by either licence.

Outside code contributions are not being accepted yet; bug reports and
hardware results are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).
