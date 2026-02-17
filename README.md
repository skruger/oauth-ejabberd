# oauth-ejabberd

This repository contains `oauth-login-ejabberd` which is an ejabberd
external authentication helper (the pipe-based external auth program
that communicates on stdin/stdout using a 2-byte length prefix).

The docker container produces an image based on the ejabberd/ecr image
with the `oauth-login-ejabberd` binary installed in `/opt/ejabberd/bin/`.
