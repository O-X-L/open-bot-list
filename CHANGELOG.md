# Changelog

## 1.6

### Features
- Matches: expanded rule coverage with additional IP lists, ASNs and user-agent substrings (new categories: AI crawlers, education/hosting/ISP/VPN ASN lists, crawler/monitoring/scanner/script user-agent substrings, plus new PTR and IP-net matches)
- Matches: added the Avastel proxy-collection list
- Downloader: retry handling for transient failures (network errors, HTTP 429/5xx) with backoff, plus a 60s client timeout and clearer non-OK status errors
- Scripts: added `scripts/docker_build.sh` for building the downloader image
- Matches: Updated IP lists

### Fixes
- Downloader: treat semicolons as inline comments when parsing IP lists

### Changed
- Bumped Go toolchain to 1.27.5
- Bumped golangci-lint to v2.16.0

----

## 0.5

*Apps version 1.5*

### Features

- Flagger: implemented asn-lists & amazon-ips

----

## 0.4

### Features

- Matches: Renamed Bot-Category 'random' to 'unknown'
- Matches: Extended matches
- Applications: Performance optimizations for the Log-Flagger

----

## 0.3

### Features

- Matches: Added basic ASN-categories
- Matches: Added basic PTR-categories
- Applications: Added PTR & GeoIP-ASN handling to Downloader & Log-Flagger

----

## 0.2

### Features

- Added Log-Flagger application

### Fixes

- Multiple match-config fixes while testing Log-Flagger

----

## 0.1

### Features
- Designed basic Open-Bot-List structure & logic
- Gathered official IP/Network-lists to help identify bots
- Summarized our existing bot-related information (user-agents, fingerprints)
- Implemented basic downloader-application => see: README.md
