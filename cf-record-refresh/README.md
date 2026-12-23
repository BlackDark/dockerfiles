# Cloudflare Record Refresher

Update cloudflare records in interval with your current IP.
Useful with providers where your IP frequently changes.

## Environment variables

- `CF_DOMAIN`: zone, for example `example.com`
- `CF_RECORDS`: comma-separated record names without the domain, for example `home,vpn`
- `CF_API_TOKEN`, or `CF_API_EMAIL` and `CF_API_KEY`: Cloudflare credentials
- `SCHEDULE_MINUTES`: refresh interval, default `5`
