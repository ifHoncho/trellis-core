# What Trellis is

Trellis is software for a mesh of radio nodes. Each node is a small Linux
computer with one or more radios. The nodes form an encrypted IP network
without a base station or a central server. Phones, laptops and other
clients connect to a node, and reach every other client on the mesh.

## Nodes

A node is a board that runs Trellis on Debian, Ubuntu or Raspberry Pi OS.
The supported boards and radios are listed in
[Supported hardware](hardware.md).

Each node has these properties:

- **Callsign.** The callsign is the DNS name of the node,
  `CALLSIGN.mesh`. It is also the default network name of the client AP
  of the node.
- **Node ID.** The node ID is a number from 1 to 254. By default, the
  node chooses a free ID. The operator can set the ID instead.
- **Address.** The address of the node is `10.73.N.1`, where `N` is the
  node ID.

Each node has a web UI and the command-line tool `meshctl`.

## The mesh

All nodes of a mesh share one mesh profile. The mesh profile holds the
mesh name, the mesh secret, the regulatory mode and the mesh links.

A mesh link is a band and a channel, for example 5 GHz channel 149. A
mesh profile can define several links, for example one on 5 GHz, one on
2.4 GHz and one on Wi-Fi HaLow. Each node runs every link that it has a
radio for, at the same time. Nodes with different radios mesh over the
links that they share.

The links between nodes are authenticated and encrypted with the mesh
secret. A node without the mesh secret cannot join the mesh.

Traffic crosses the mesh over as many hops as the distance requires. Each
node routes each packet on the fastest path to its destination. When a
node leaves the mesh, traffic takes another path where one exists.

## The client network

The nodes and their clients form one IPv4 network, `10.73.0.0/16` by
default.

- Each node runs a client AP, a Wi-Fi network for its own clients. The
  client AP of each node has its own network name and passphrase.
  Clients can also connect to the Ethernet ports of a node.
- Each node gives addresses to its own clients by DHCP, from `10.73.N.100`
  to `10.73.N.199`.
- Every node answers at `10.73.0.1`. Clients use this address as their
  gateway and DNS server, on every node.
- A client reaches any other client or node on the mesh by its address.
  A node is also reached by its name, `CALLSIGN.mesh`.
- Multicast traffic, such as ATAK position reports, goes only to the nodes
  that have a listening client.

The procedure to connect a client is in
[Connecting clients](clients.md).

## Internet access

The mesh operates without internet access. A node with an uplink, such
as a router with LTE or satellite service, shares the uplink with the
mesh. Such a node is a gateway. Clients on every node use the best
gateway. When a gateway fails, new connections move to another gateway
within seconds. See [Sharing an uplink](uplink.md).

## Management

- **Web UI.** Each node serves a web UI at `https://10.73.0.1` to its
  clients. See [The web UI](web-ui.md).
- **meshctl.** The command `meshctl` runs on the node. See
  [Command line (meshctl)](meshctl.md).
- **trellis-deploy.** The program `trellis-deploy` runs on a computer, and
  installs and upgrades a list of nodes over SSH. See
  [Installing with trellis-deploy](install-deploy.md).
- **HTTP API.** The web UI and `meshctl` use one HTTP API. Scripts can use
  the same API. See [HTTP API](api.md).

## Installation

There are three ways to install Trellis:

- For a board with a Trellis image, write the image to the storage of the
  board. See [Installing from an image](install-image.md).
- For several nodes that run Debian, Ubuntu or Raspberry Pi OS, use
  `trellis-deploy` from a computer. See
  [Installing with trellis-deploy](install-deploy.md).
- For one node, install the packages on the node. See
  [Installing one node by hand](install-manual.md).
