#!/bin/sh
# Kadran'ın Linux sürümünü derler. Gerekenler: Go 1.25+, paketler için nfpm (yoksa yalnızca program ve tar.gz üretilir).
# Kullanım: ./derle.sh [amd64|arm64]
set -eu
cd "$(dirname "$0")"
export MIMARI="${1:-amd64}" SURUM=1.0.0
AD="Kadran-$SURUM$([ "$MIMARI" = amd64 ] || echo "-$MIMARI")-Linux"
UYG=../uygulama
go run ./araclar/panelyap "$UYG/panel.html" panel.html
cp "$UYG/diller.txt" diller.txt
# Programın içindeki kütüphanelerin lisansları
{
  printf 'Kadran\n\n'; cat ../LICENSE
  printf '\n\n---- Barlow ----\n\n'; cat ../lisanslar/Barlow-OFL.txt
  for m in fyne.io/systray github.com/godbus/dbus/v5 golang.org/x/sys; do
    printf '\n\n---- %s ----\n\n' "$m"; cat "$(go list -m -f '{{.Dir}}' "$m")/LICENSE"
  done
  printf '\n\n---- Go ----\n\n'; cat "$(go env GOROOT)/LICENSE"
} > lisanslar.txt
go vet . && go test .
rm -rf cikti && mkdir -p "cikti/$AD"
CGO_ENABLED=0 GOOS=linux GOARCH="$MIMARI" go build -trimpath -ldflags "-s -w -X main.Surum=$SURUM" -o cikti/kadran .
cp cikti/kadran lisanslar.txt README.md README.en.md "cikti/$AD/"
tar -C cikti --owner=0 --group=0 --numeric-owner -czf "cikti/$AD.tar.gz" "$AD"
if command -v nfpm >/dev/null; then
  nfpm package -f paket/nfpm.yaml -p deb -t "cikti/$AD.deb"
  nfpm package -f paket/nfpm.yaml -p rpm -t "cikti/$AD.rpm"
fi
rm -rf "cikti/$AD"
ls -lh cikti
