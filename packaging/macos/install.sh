#!/bin/bash
set -euo pipefail
export PATH=/usr/bin:/bin:/usr/sbin:/sbin
cd "$(dirname "$0")"
[[ $(uname -s) == Darwin && $EUID -ne 0 ]] || { echo "Run as your macOS login user." >&2; exit 1; }
uid=$(id -u)
state=/private/var/db/endlessnet-client
run=/private/var/run/endlessnet-client
bin=/Library/EndlessNet
plist=ru.endlessnet.client.plist
label=system/ru.endlessnet.client
plutil -lint "$plist"
test "$(./client print-contract)" = "$(./endlessnet --print-contract)"
tmp=$(mktemp -d)
trap 'rm -f "$tmp/keychain" "$tmp/resolver"; rmdir "$tmp"' EXIT
if [[ -x keychain && -x resolver ]]; then
  cp keychain resolver "$tmp/"
else
  xcrun clang -O2 -Wno-deprecated-declarations keychain.c -framework Security -framework CoreFoundation -o "$tmp/keychain"
  xcrun clang -O2 resolver.c -framework SystemConfiguration -framework CoreFoundation -o "$tmp/resolver"
fi
sudo -v
for dir in "$state" "$run" "$bin"; do
  if sudo test -e "$dir"; then
    sudo test ! -L "$dir"
    [[ $(sudo stat -f '%u:%Lp' "$dir") =~ ^0:(700|755)$ ]]
  fi
done
sudo install -d -o root -g wheel -m 700 "$state"
sudo install -d -o root -g wheel -m 755 "$run" "$bin"
if sudo test -f "$state/owner"; then
  [[ $(sudo cat "$state/owner") == "$uid" ]] || { echo "Another user owns this installation." >&2; exit 1; }
else
  printf '%s' "$uid" | sudo tee "$state/owner" >/dev/null
fi
if sudo launchctl print "$label" >/dev/null 2>&1; then
  sudo launchctl bootout "$label"
fi
sudo install -o root -g wheel -m 755 client endlessnet "$bin/"
# Retain the identity of the executable trusted by System Keychain on updates.
if ! sudo test -x "$state/keychain"; then
  sudo install -o root -g wheel -m 700 "$tmp/keychain" "$state/"
fi
sudo install -o root -g wheel -m 700 "$tmp/resolver" "$state/"
sudo install -o root -g wheel -m 644 "$plist" /Library/LaunchDaemons/
sudo "$bin/client" init-state
sudo "$bin/client" validate-config
sudo launchctl bootstrap system "/Library/LaunchDaemons/$plist"
for _ in {1..30}; do
  if "$bin/endlessnet" status 2>/dev/null; then exit 0; fi
  sleep 1
done
echo "Client did not become ready. See $state/service.log." >&2
exit 1
