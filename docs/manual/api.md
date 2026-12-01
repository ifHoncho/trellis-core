# HTTP API

The web UI and `meshctl` use one HTTP API with JSON requests and
responses. Scripts and integrations can use the same API. Everything that
the web UI shows or changes is available through it. The full list of
requests is in [api.md](../api.md).

## Where the API is served

| From | Base address | Access |
|---|---|---|
| The node itself | `http://meshd/v1` on the socket `/run/trellis/meshd.sock` | root, and members of the group `trellis`, such as the operator account. No sign-in. |
| The network | `https://ADDRESS/api/v1` | A signed-in admin. The addresses are those of the web UI. See [The web UI](web-ui.md#addresses). |

## Reading the status on the node

```sh
sudo curl --unix-socket /run/trellis/meshd.sock http://meshd/v1/status
```

## Signing in over the network

Every request other than `GET` must carry the header
`X-Trellis-Request: 1`.

1. Sign in with the admin password, and keep the session cookie:

   ```sh
   curl -k -c jar -H 'X-Trellis-Request: 1' -d '{"password":"…"}' https://node.mesh/api/v1/login
   ```

2. Send requests with the cookie:

   ```sh
   curl -k -b jar https://node.mesh/api/v1/status
   ```

The session follows the rules of the web UI. See
[Signing in](web-ui.md#signing-in). After five wrong passwords in a row,
the node responds with `429` and `retry_after_s`, the number of seconds
to wait.

## Conventions

- A request with an unknown field is refused.
- An error is `{"error": "message"}` with a 4xx or 5xx status. A rejected
  configuration is `422`, and names every field at fault.
- Secrets, such as the mesh secret and a set AP passphrase, read as
  `"<redacted>"`. The same value, sent back in an update, keeps the
  current secret.
- `503` from the web UI service means that the Trellis service
  (`trellis-meshd`) is not running.
