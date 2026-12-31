#!/bin/sh
# vm.sh <folder>: Home Assistant OS as it is downloaded, in a virtual machine;
# 8123 is Home Assistant, 8650 Homes' door for the displays.
set -eu
V=${HAOS:-19.0}
D=$1; mkdir -p "$D"; cd "$D"
[ -f haos.qcow2 ] || { curl -fsSL --retry 3 -o haos.qcow2.xz "https://github.com/home-assistant/operating-system/releases/download/$V/haos_ova-$V.qcow2.xz"; xz -d haos.qcow2.xz; }
qemu-img resize haos.qcow2 40G
cp /usr/share/OVMF/OVMF_VARS_4M.fd vars.fd
nohup qemu-system-x86_64 -name haos -machine q35,accel=kvm -cpu host -smp "$(nproc)" -m 6G \
  -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd -drive if=pflash,format=raw,file=vars.fd \
  -drive file=haos.qcow2,if=virtio,cache=unsafe -device virtio-net-pci,netdev=n \
  -netdev user,id=n,hostfwd=tcp:127.0.0.1:8123-:8123,hostfwd=tcp:127.0.0.1:8650-:8650 \
  -display none -serial file:konsole.log -monitor none > qemu.log 2>&1 &
sleep 5; pgrep -f "name haos" > /dev/null || { cat qemu.log; exit 1; }
