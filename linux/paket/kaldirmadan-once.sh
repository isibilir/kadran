#!/bin/sh
# Kurulumda eklenen güç yardımcısını, sürücü listesini ve güvenlik duvarı iznini geri alır. Güncellemede dokunmaz.
case "$1" in upgrade|1) exit 0 ;; esac
/usr/bin/kadran yetkili kaldir || true
