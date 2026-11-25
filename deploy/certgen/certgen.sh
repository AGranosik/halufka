#!/bin/sh
# certgen: makes the self-signed certificate for the HTTPS listener of web (nginx), REQ-065.
# Run once by compose.yaml (service certgen) in postgres:17-bookworm, which ships the openssl CLI.
# Output: /certs/tls.crt and /certs/tls.key, which are ./certs on the host.
#
# Never overwrites. If both files exist, they are kept and the script exits 0.
# To regenerate (renewal, or a new LAN_IP): stop the stack, delete ./certs, start the stack again.
#
# Environment:
#   LAN_IP  optional IPv4 address of this PC on the LAN; it is added to the certificate.
#           Without it, the certificate covers localhost and 127.0.0.1 only.
set -eu

CERT_DIR=/certs
CRT="$CERT_DIR/tls.crt"
KEY="$CERT_DIR/tls.key"
DAYS=825

mkdir -p "$CERT_DIR"

if [ -e "$CRT" ] && [ -e "$KEY" ]; then
  echo "certgen: keeping existing $CRT and $KEY (delete the certs folder to regenerate)"
  exit 0
fi
if [ -e "$CRT" ] || [ -e "$KEY" ]; then
  echo "certgen: only one of tls.crt and tls.key exists; delete the certs folder and start again" >&2
  exit 1
fi

san="DNS:localhost,IP:127.0.0.1"
if [ -n "${LAN_IP:-}" ]; then
  if ! printf '%s\n' "$LAN_IP" | grep -Eq '^[0-9]{1,3}(\.[0-9]{1,3}){3}$'; then
    echo "certgen: LAN_IP='$LAN_IP' is not an IPv4 address" >&2
    exit 1
  fi
  san="$san,IP:$LAN_IP"
else
  echo "certgen: LAN_IP is not set; the certificate covers localhost and 127.0.0.1 only"
fi

# Write both files under temporary names, then move the key before the certificate.
# An interrupted run leaves tls.key alone, and the next run then stops with a clear message.
tmp_key="$CERT_DIR/tls.key.tmp"
tmp_crt="$CERT_DIR/tls.crt.tmp"
rm -f "$tmp_key" "$tmp_crt"

openssl req -x509 -newkey rsa:2048 -sha256 -nodes \
  -days "$DAYS" \
  -subj "/CN=localhost" \
  -addext "subjectAltName=$san" \
  -keyout "$tmp_key" -out "$tmp_crt"

# 0644 on purpose: nginx-unprivileged runs as uid 101 (not root), so nginx must be able to read the key.
chmod 0644 "$tmp_key"
mv "$tmp_key" "$KEY"
mv "$tmp_crt" "$CRT"
echo "certgen: wrote $CRT and $KEY (SAN: $san; valid $DAYS days)"
