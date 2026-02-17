# Building and Using oauth-login-ejabberd with ejabberd (external auth)

This repository contains `oauth-login-ejabberd`, a program intended to be used
as an ejabberd external authentication helper (the pipe-based external auth
program that communicates on stdin/stdout using a 2-byte length prefix).

This Dockerfile builds the Go binary and installs it into an ejabberd image.

Build the image:

```bash
# From the project root (where this Dockerfile lives)
docker build -t my-ejabberd-with-oauth-login .
```

Run ejabberd with the external auth binary available at
`/opt/ejabberd/bin/oauth-login-ejabberd` inside the container. The Dockerfile
copies `oauth-login-ejabberd.yaml` (if present) into `/opt/ejabberd/conf/`.

Example `ejabberd.yml` snippet to enable external auth (adjust as needed):

```yaml
auth_method: external
extauth_program: "/opt/ejabberd/bin/oauth-login-ejabberd"
extauth_password: ""
```

- `extauth_program` should point to the installed binary.
- No password is needed for the external auth pipe protocol; ejabberd will
  handle starting the program and communicating with it.

If you prefer to keep ejabberd and the auth helper as separate containers, run
a dedicated auth-helper container and configure ejabberd to use a socket or
other mechanism (not covered here). The Dockerfile approach above installs the
binary into the ejabberd image so it can be invoked directly by the ejabberd
process.

Notes
- The Dockerfile uses a processone/ejabberd base image. If you use a different
  ejabberd image or version, adapt the Dockerfile accordingly.
- The built binary is static (CGO disabled) for portability.


