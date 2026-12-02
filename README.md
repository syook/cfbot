# cfbot

## Overview [![PkgGoDev](https://pkg.go.dev/badge/github.com/x/syook/cfbot)](https://pkg.go.dev/github.com/x/syook/cfbot) [![Go Report Card](https://goreportcard.com/badge/github.com/syook/cfbot)](https://goreportcard.com/report/github.com/syook/cfbot)

CFbot is a CLI application for Cloudflare that helps you automate getting certificates from Cloudflare.

## Install

```
go get github.com/syook/cfbot
```

## Authentication

cfbot authenticates with a Cloudflare **API token** (sent as `Authorization: Bearer <token>`).
The legacy Origin CA key (`v1.0-...`, sent as `X-Auth-User-Service-Key`) has been deprecated by Cloudflare and is no longer accepted.

Create a token at **My Profile → API Tokens → Create Token** with:

- Permission: **Zone → SSL and Certificates → Edit**
- Zone resources: the zone(s) that contain the hostnames you request certificates for

### Migrating an existing install

The token is stored in `/etc/cfbot/cfbot.json` under the `auth` key. On servers set up with an Origin CA key, replace
the value of `auth` with the new API token. Until then the renewal cron will fail with an error pointing at the deprecated key.

Do not re-run `--init` to migrate: `--init` does not read the existing config, so `postRenew`/`onError` fall back to their
defaults unless passed again, and the currently active certificate is not revoked.

## Example

```
sudo cfbot --init --auth <cloudflare API token> --hostnames "*.example.com,example.com"  --validity 7 -p <postRenewCommand (example: nginx -s reload)> -e <onErrorCommand (example: curl slack) >
```

## A more specific example

```
sudo cfbot --init --auth <cloudflare API token> -p "/home/deploy/reboot-nginx-docker.sh" -e "/home/deploy/cfbot-on-error.sh" --hostnames "<comma separated hostnames>" -v 7
```

### The above command does the following.

- Initializes all the necessary folder paths.
  - /etc/cfbot
- Fetches the first set of certificates from cloudflare and saves them in `/etc/cfbot/live`
- runs the provided post renew command (PS: the command is executed in a `bash` shell)
- Saves the current config for further use in `/etc/cfbot/cfbot.json`
- Adds a cron which runs twice a day and gets new certificates if the existing ones are about to expire in 48 hours.

## PS

The service needs sudo permissions to access the /etc directory and also to add the cron job under /etc/cron.d

## License

Apache 2.0.
